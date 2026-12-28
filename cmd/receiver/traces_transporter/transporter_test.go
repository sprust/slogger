package traces_transporter

import (
	"context"
	"errors"
	"slices"
	bufferEntities "slogger/internal/modules/buffer/entities"
	traceEntities "slogger/internal/modules/trace/entities"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeBuffer struct {
	findFunc   func(ctx context.Context) (*bufferEntities.Batch, error)
	deleteFunc func(ctx context.Context, ids []string) (int64, error)
	markFunc   func(ctx context.Context, ids []string, maxAttempts int) error
}

func (f *fakeBuffer) FindForTransporter(ctx context.Context) (*bufferEntities.Batch, error) {
	if f.findFunc != nil {
		return f.findFunc(ctx)
	}

	return &bufferEntities.Batch{Traces: map[int]*traceEntities.ServiceTraces{}}, nil
}

func (f *fakeBuffer) DeleteByIds(ctx context.Context, ids []string) (int64, error) {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, ids)
	}

	return int64(len(ids)), nil
}

func (f *fakeBuffer) MarkFailed(ctx context.Context, ids []string, maxAttempts int) error {
	if f.markFunc != nil {
		return f.markFunc(ctx, ids, maxAttempts)
	}

	return nil
}

type fakeStore struct {
	saveFunc func(ctx context.Context, batch map[int]*traceEntities.ServiceTraces) (traceEntities.Result, error)
}

func (f *fakeStore) Save(ctx context.Context, batch map[int]*traceEntities.ServiceTraces) (traceEntities.Result, error) {
	if f.saveFunc != nil {
		return f.saveFunc(ctx, batch)
	}

	return traceEntities.Result{}, nil
}

type fakeWatcherFlusher struct {
	flushFunc func(ctx context.Context, all bool) error
}

func (f *fakeWatcherFlusher) Flush(ctx context.Context, all bool) error {
	if f.flushFunc != nil {
		return f.flushFunc(ctx, all)
	}

	return nil
}

type fakeMetricFlusher struct {
	flushFunc func(ctx context.Context) error
}

func (f *fakeMetricFlusher) Flush(ctx context.Context) error {
	if f.flushFunc != nil {
		return f.flushFunc(ctx)
	}

	return nil
}

func sampleBatch() *bufferEntities.Batch {
	serviceTraces := &traceEntities.ServiceTraces{}
	serviceTraces.AddCreating(&traceEntities.TraceCreating{
		TraceId:  "trace-1",
		Type:     "http",
		Status:   "success",
		LoggedAt: "2026-09-07 10:00:00.000000",
	})

	batch := &bufferEntities.Batch{
		Traces: map[int]*traceEntities.ServiceTraces{
			1: serviceTraces,
		},
	}
	batch.AddId(1, "trace-1", "record-1")

	return batch
}

func TestStopLeavesTheClosingFlagRaised(t *testing.T) {
	transporter := &Transporter{}

	transporter.stop()

	if !transporter.closing.Load() {
		t.Fatal("stop() left the transporter looking like it was still running")
	}
}

func TestSplitIdsSendsFailedTracesBack(t *testing.T) {
	batch := &bufferEntities.Batch{}
	batch.AddId(1, "saved", "record-1")
	batch.AddId(1, "failed", "record-2")
	batch.AddId(1, "failed", "record-3")

	saved, failed := splitIds(batch, map[int]map[string]bool{1: {"failed": true}}, false)

	if len(saved) != 1 || saved[0] != ("record-1") || len(failed) != 2 {
		t.Fatalf("unexpected split %v / %v", saved, failed)
	}
}

func TestSplitIdsSendsTheWholeBatchBackWhenItFailed(t *testing.T) {
	batch := &bufferEntities.Batch{}
	batch.AddId(1, "a", "record-1")
	batch.AddId(1, "b", "record-2")

	saved, failed := splitIds(batch, nil, true)

	if len(saved) != 0 || len(failed) != 2 {
		t.Fatalf("unexpected split %v / %v", saved, failed)
	}
}

func TestFailedBatchesWaitLongerEachTime(t *testing.T) {
	var pause time.Duration

	got := make([]time.Duration, 0)

	for range 7 {
		pause = nextPause(pause, minFailedPause, maxFailedPause)

		got = append(got, pause)
	}

	want := []time.Duration{
		time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second,
		16 * time.Second, 30 * time.Second, 30 * time.Second,
	}

	if !slices.Equal(got, want) {
		t.Fatalf("pauses %v, want %v", got, want)
	}
}

func TestBatchContextSurvivesShutdownUntilGraceExpires(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	grace := 50 * time.Millisecond
	batchCtx, cancelBatch := newBatchContext(ctx, grace)
	defer cancelBatch()

	started := time.Now()
	cancel()

	select {
	case <-batchCtx.Done():
		if elapsed := time.Since(started); elapsed < grace {
			t.Fatalf("batch cancelled after %s, before the grace period", elapsed)
		}
	case <-time.After(time.Second):
		t.Fatal("batch was not cancelled after shutdown grace expired")
	}
}

func TestCompletedBatchCanBeCancelledWithoutStoppingReceiver(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	batchCtx, cancelBatch := newBatchContext(ctx, time.Hour)
	cancelBatch()

	if batchCtx.Err() != context.Canceled {
		t.Fatal("completed batch context was not released")
	}

	if ctx.Err() != nil {
		t.Fatal("releasing the batch stopped the receiver")
	}
}

func TestRunWithCancelledContextReturnsWithoutReadingBuffer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var reads atomic.Int32
	buf := &fakeBuffer{
		findFunc: func(context.Context) (*bufferEntities.Batch, error) {
			reads.Add(1)
			return &bufferEntities.Batch{}, nil
		},
	}

	transporter := newTransporter(buf, &fakeStore{}, &fakeWatcherFlusher{}, &fakeMetricFlusher{}, 50*time.Millisecond)
	done := make(chan error, 1)

	go func() {
		done <- transporter.Run(ctx)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("cancelled run returned an error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("transporter did not finish after cancellation")
	}

	if reads.Load() != 0 {
		t.Fatalf("expected 0 buffer reads on cancelled context, got %d", reads.Load())
	}
}

func TestAStopLetsTheBatchBeingSavedFinish(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	saveStarted := make(chan struct{})
	releaseSave := make(chan struct{})
	var (
		deletedIds []string
		markedIds  []string
		mu         sync.Mutex
		served     atomic.Bool
	)

	buf := &fakeBuffer{
		findFunc: func(context.Context) (*bufferEntities.Batch, error) {
			if served.CompareAndSwap(false, true) {
				return sampleBatch(), nil
			}
			return &bufferEntities.Batch{}, nil
		},
		deleteFunc: func(ctx context.Context, ids []string) (int64, error) {
			if ctx.Err() != nil {
				return 0, ctx.Err()
			}
			mu.Lock()
			deletedIds = append(deletedIds, ids...)
			mu.Unlock()
			return int64(len(ids)), nil
		},
		markFunc: func(_ context.Context, ids []string, _ int) error {
			mu.Lock()
			markedIds = append(markedIds, ids...)
			mu.Unlock()
			return nil
		},
	}

	store := &fakeStore{
		saveFunc: func(saveCtx context.Context, _ map[int]*traceEntities.ServiceTraces) (traceEntities.Result, error) {
			close(saveStarted)
			<-releaseSave
			if saveCtx.Err() != nil {
				return traceEntities.Result{}, saveCtx.Err()
			}
			return traceEntities.Result{Saved: 1}, nil
		},
	}

	transporter := newTransporter(buf, store, &fakeWatcherFlusher{}, &fakeMetricFlusher{}, 500*time.Millisecond)
	done := make(chan error, 1)

	go func() {
		done <- transporter.Run(ctx)
	}()

	<-saveStarted
	cancel()
	time.Sleep(30 * time.Millisecond)
	close(releaseSave)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("transporter did not finish after save completed")
	}

	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(deletedIds, []string{"record-1"}) {
		t.Fatalf("expected completed batch to be deleted from buffer, got %v", deletedIds)
	}
	if len(markedIds) != 0 {
		t.Fatalf("completed batch should not be marked failed: %v", markedIds)
	}
}

func TestAStopCutsOffASaveThatHangs(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	saveStarted := make(chan struct{})
	var (
		deleted atomic.Int32
		marked  atomic.Int32
		served  atomic.Bool
	)

	buf := &fakeBuffer{
		findFunc: func(context.Context) (*bufferEntities.Batch, error) {
			if served.CompareAndSwap(false, true) {
				return sampleBatch(), nil
			}
			return &bufferEntities.Batch{}, nil
		},
		deleteFunc: func(_ context.Context, ids []string) (int64, error) {
			deleted.Add(int32(len(ids)))
			return int64(len(ids)), nil
		},
		markFunc: func(_ context.Context, ids []string, _ int) error {
			marked.Add(int32(len(ids)))
			return nil
		},
	}

	store := &fakeStore{
		saveFunc: func(saveCtx context.Context, _ map[int]*traceEntities.ServiceTraces) (traceEntities.Result, error) {
			close(saveStarted)
			<-saveCtx.Done()
			return traceEntities.Result{}, errors.Join(errors.New("cut off"), saveCtx.Err())
		},
	}

	transporter := newTransporter(buf, store, &fakeWatcherFlusher{}, &fakeMetricFlusher{}, 60*time.Millisecond)
	done := make(chan error, 1)

	go func() {
		done <- transporter.Run(ctx)
	}()

	<-saveStarted
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("transporter did not cut off hanging save")
	}

	if deleted.Load() != 0 {
		t.Fatalf("cut-off batch must not be deleted, deleted=%d", deleted.Load())
	}
	if marked.Load() != 0 {
		t.Fatalf("cut-off batch must not spend attempts, marked=%d", marked.Load())
	}
}

func TestFlushCountersRunsConcurrentlyWithinBudget(t *testing.T) {
	startedBoth := make(chan struct{}, 2)
	release := make(chan struct{})

	w := &fakeWatcherFlusher{
		flushFunc: func(ctx context.Context, all bool) error {
			if !all {
				t.Error("expected final watcher flush with all=true")
			}
			startedBoth <- struct{}{}
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}
	tm := &fakeMetricFlusher{
		flushFunc: func(ctx context.Context) error {
			startedBoth <- struct{}{}
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}

	transporter := newTransporter(&fakeBuffer{}, &fakeStore{}, w, tm, 50*time.Millisecond)
	done := make(chan struct{})
	go func() {
		transporter.flushCounters()
		close(done)
	}()

	for range 2 {
		select {
		case <-startedBoth:
		case <-time.After(500 * time.Millisecond):
			t.Fatal("watcher and trace metric flushes did not run concurrently")
		}
	}

	close(release)

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("flushCounters did not finish")
	}
}

func TestSplitIdsKeepsServicesAndDuplicateRecordsSeparate(t *testing.T) {
	batch := &bufferEntities.Batch{}
	batch.AddId(1, "shared-trace", "first-create")
	batch.AddId(1, "shared-trace", "second-create")
	batch.AddId(1, "shared-trace", "update")
	batch.AddId(2, "shared-trace", "other-service")

	saved, failed := splitIds(batch, map[int]map[string]bool{1: {"shared-trace": true}}, false)

	if !slices.Equal(saved, []string{"other-service"}) ||
		!slices.Equal(failed, []string{"first-create", "second-create", "update"}) {
		t.Fatalf("unexpected record split: %v / %v", saved, failed)
	}
}
