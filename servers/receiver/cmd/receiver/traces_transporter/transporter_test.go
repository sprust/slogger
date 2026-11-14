package traces_transporter

import (
	"context"
	"slices"
	"slogger/internal/dto"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// The flag is the only thing that gets the loop in Run to come out, and coming out is
// what writes the watchers' last buckets and lets main stop without waiting out its
// deadline.
//
// It used to be lowered again by a `defer` on stop itself, which left it raised for the
// length of one log line — never long enough for a loop whose every turn contains a
// database round trip to see it.
func TestStopLeavesTheClosingFlagRaised(t *testing.T) {
	transporter := &Transporter{}

	transporter.stop()

	if !transporter.closing.Load() {
		t.Fatal("stop() left the transporter looking like it was still running")
	}
}

func TestSplitIdsSendsFailedTracesBack(t *testing.T) {
	batch := map[int]*dto.ServiceTraces{1: {}}
	batch[1].AddId("saved", primitive.ObjectID{1})
	batch[1].AddId("failed", primitive.ObjectID{2})
	batch[1].AddId("failed", primitive.ObjectID{3})

	saved, failed := splitIds(batch, map[int]map[string]bool{1: {"failed": true}}, false)

	if len(saved) != 1 || saved[0] != (primitive.ObjectID{1}) || len(failed) != 2 {
		t.Fatalf("unexpected split %v / %v", saved, failed)
	}
}

func TestSplitIdsSendsTheWholeBatchBackWhenItFailed(t *testing.T) {
	batch := map[int]*dto.ServiceTraces{1: {}}
	batch[1].AddId("a", primitive.ObjectID{1})
	batch[1].AddId("b", primitive.ObjectID{2})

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

	transporter := New()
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
}
