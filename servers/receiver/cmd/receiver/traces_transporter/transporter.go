package traces_transporter

import (
	"context"
	"log/slog"
	"slogger/internal/modules/buffer"
	bufferEntities "slogger/internal/modules/buffer/entities"
	"slogger/internal/modules/trace"
	traceEntities "slogger/internal/modules/trace/entities"
	"slogger/internal/modules/trace_metric"
	"slogger/internal/modules/watcher"
	"slogger/pkg/foundation/errs"
	"sync"
	"sync/atomic"
	"time"
)

const maxSaveAttempts = 5

// batchStopGrace is how long a stop lets the batch being saved run on, short of the 10
// seconds App.Run waits for the transporter.
const (
	batchStopGrace       = 7 * time.Second
	deleteAfterSaveGrace = time.Second
	flushCountersTimeout = 1500 * time.Millisecond
)

// Backoff gives a transient failure time to clear before the batch exhausts its attempts.
const (
	minFailedPause = time.Second
	maxFailedPause = 30 * time.Second
)

// nextPause doubles the pause of the previous failure in a row, within its bounds; the
// first failure waits the lower bound.
func nextPause(previous time.Duration, lower time.Duration, upper time.Duration) time.Duration {
	return min(max(previous*2, lower), upper)
}

type traceBuffer interface {
	FindForTransporter(ctx context.Context) (*bufferEntities.Batch, error)
	DeleteByIds(ctx context.Context, ids []string) (int64, error)
	MarkFailed(ctx context.Context, ids []string, maxAttempts int) error
}

type traceStore interface {
	Save(ctx context.Context, batch map[int]*traceEntities.ServiceTraces) (traceEntities.Result, error)
}

type watcherFlusher interface {
	Flush(ctx context.Context, all bool) error
}

type traceMetricFlusher interface {
	Flush(ctx context.Context) error
}

type Transporter struct {
	buffer                  traceBuffer
	trace                   traceStore
	watcher                 watcherFlusher
	traceMetric             traceMetricFlusher
	batchGrace              time.Duration
	totalHandledBufferCount atomic.Uint64
	totalDeletedBufferCount atomic.Uint64
	closing                 atomic.Bool
}

type Stats struct {
	Handled uint64
	Deleted uint64
}

func New() *Transporter {
	return newTransporter(
		buffer.Get(),
		trace.Get(),
		watcher.Get(),
		trace_metric.Get(),
		batchStopGrace,
	)
}

func newTransporter(
	buf traceBuffer,
	store traceStore,
	w watcherFlusher,
	tm traceMetricFlusher,
	batchGrace time.Duration,
) *Transporter {
	return &Transporter{
		buffer:      buf,
		trace:       store,
		watcher:     w,
		traceMetric: tm,
		batchGrace:  batchGrace,
	}
}

func (s *Transporter) Run(ctx context.Context) error {
	slog.Info("Starting traces transporter...")

	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()

	go func() {
		<-runCtx.Done()

		if ctx.Err() != nil {
			slog.Warn("Shutting down [traces transporter] by context")
			s.stop()
		}
	}()

	var failedPause time.Duration

	grace := s.batchGrace
	if grace <= 0 {
		grace = batchStopGrace
	}

	// Allow the current batch to finish saving and leave the buffer before shutdown.
	// The deadline must expire before App.Run stops waiting.
	batchCtx, cancelBatch := newBatchContext(ctx, grace)
	defer cancelBatch()

	// The context as well as the flag: a shutdown cancels it first, and the flush below
	// is the point of getting out of here at all.
	for !s.closing.Load() && ctx.Err() == nil {
		batch, bufferErr := s.buffer.FindForTransporter(ctx)

		if bufferErr != nil {
			if ctx.Err() != nil {
				break
			}

			slog.Error("Failed to find traces for transporter: " + bufferErr.Error())

			s.pause(ctx, time.Second)

			continue
		}

		if batch == nil || len(batch.Traces) == 0 {
			s.pause(ctx, time.Second)

			continue
		}

		result, err := s.trace.Save(batchCtx, batch.Traces)

		if err != nil {
			slog.Error("Failed to save traces: " + err.Error())

			// A save cut off by shutdown does not spend the batch's attempts.
			if ctx.Err() != nil {
				continue
			}
		} else {
			failedPause = 0

			s.totalHandledBufferCount.Add(uint64(result.Saved))
		}

		savedIds, failedIds := splitIds(batch, result.Failed, err != nil)

		if len(savedIds) > 0 {
			deleteCtx := batchCtx
			var cancelDelete context.CancelFunc
			if deleteCtx.Err() != nil {
				deleteCtx, cancelDelete = context.WithTimeout(context.WithoutCancel(batchCtx), deleteAfterSaveGrace)
			}

			deletedCount, deleteErr := s.buffer.DeleteByIds(deleteCtx, savedIds)
			if cancelDelete != nil {
				cancelDelete()
			}

			if deleteErr != nil {
				slog.Error(errs.Err(deleteErr).Error())
			} else {
				s.totalDeletedBufferCount.Add(uint64(deletedCount))
			}
		}

		if len(failedIds) > 0 {
			if markErr := s.buffer.MarkFailed(batchCtx, failedIds, maxSaveAttempts); markErr != nil {
				slog.Error(errs.Err(markErr).Error())
			}
		}

		// Only a batch that failed as a whole: the traces that could not be merged spend
		// their own attempts, and the rest of the buffer need not wait for them.
		if err != nil {
			failedPause = nextPause(failedPause, minFailedPause, maxFailedPause)

			s.pause(ctx, failedPause)
		}
	}

	s.flushCounters()

	slog.Warn("Trace transporter stopped")

	return nil
}

// newBatchContext lets the current batch finish during the shutdown grace period.
func newBatchContext(ctx context.Context, grace time.Duration) (context.Context, context.CancelFunc) {
	batchCtx, cancelBatch := context.WithCancel(context.WithoutCancel(ctx))

	var (
		mu      sync.Mutex
		stopped bool
		timer   *time.Timer
	)

	stopBatchLater := context.AfterFunc(ctx, func() {
		mu.Lock()
		defer mu.Unlock()

		if stopped {
			return
		}

		timer = time.AfterFunc(grace, cancelBatch)
	})

	return batchCtx, func() {
		stopBatchLater()

		mu.Lock()
		stopped = true
		if timer != nil {
			timer.Stop()
		}
		mu.Unlock()

		cancelBatch()
	}
}

// flushCounters writes out what the watchers and the trace metrics have collected but not
// yet been given.
//
// Both flushes run concurrently under one bounded deadline so batchStopGrace plus final
// flushes stay within App.Run's 10-second shutdown timeout.
func (s *Transporter) flushCounters() {
	ctx, cancel := context.WithTimeout(context.Background(), flushCountersTimeout)
	defer cancel()

	var wg sync.WaitGroup

	if s.watcher != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()

			if err := s.watcher.Flush(ctx, true); err != nil {
				slog.Error(errs.Err(err).Error())
			}
		}()
	}

	if s.traceMetric != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()

			if err := s.traceMetric.Flush(ctx); err != nil {
				slog.Error(errs.Err(err).Error())
			}
		}()
	}

	wg.Wait()
}

// splitIds sorts the buffer documents of a batch into those whose trace was written and
// those to be tried again: all of them when the batch as a whole failed, otherwise the
// documents of the traces that could not be merged.
func splitIds(
	batch *bufferEntities.Batch,
	failedTraces map[int]map[string]bool,
	batchFailed bool,
) ([]string, []string) {
	savedIds := make([]string, 0)
	failedIds := make([]string, 0)

	for serviceId, traces := range batch.Ids {
		for traceId, ids := range traces {
			if batchFailed || failedTraces[serviceId][traceId] {
				failedIds = append(failedIds, ids...)
			} else {
				savedIds = append(savedIds, ids...)
			}
		}
	}

	return savedIds, failedIds
}

func (s *Transporter) GetStats() Stats {
	return Stats{
		Handled: s.totalHandledBufferCount.Load(),
		Deleted: s.totalDeletedBufferCount.Load(),
	}
}

// pause waits the time given or until the transporter is being stopped, whichever comes
// first.
func (s *Transporter) pause(ctx context.Context, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// stop asks the loop above to finish the batch it is on and come out.
func (s *Transporter) stop() {
	s.closing.Store(true)
}
