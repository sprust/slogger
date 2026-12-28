package saveBufferAction

import (
	"context"
	"errors"
	bufferEntities "slogger/internal/modules/buffer/entities"
	bufferErrors "slogger/internal/modules/buffer/internal/errors"
	traceEntities "slogger/internal/modules/trace/entities"
	"slogger/pkg/foundation/errs"
	"testing"
)

type fakeBufferRepo struct {
	creatingErr error
	updatingErr error
}

func (f *fakeBufferRepo) InsertCreatingTraces(context.Context, int, []traceEntities.TraceCreating) error {
	return f.creatingErr
}

func (f *fakeBufferRepo) InsertUpdatingTraces(context.Context, int, []traceEntities.TraceUpdating) error {
	return f.updatingErr
}

func (f *fakeBufferRepo) FindMany(context.Context, int) (*bufferEntities.Batch, error) {
	return nil, nil
}

func (f *fakeBufferRepo) DeleteByIds(context.Context, []string) (int64, error) {
	return 0, nil
}

func (f *fakeBufferRepo) MarkFailed(context.Context, []string, int) error {
	return nil
}

func TestSaveBufferActionPreservesCancellationThroughRepositoryError(t *testing.T) {
	action := New(&fakeBufferRepo{
		creatingErr: errs.Err(context.Canceled),
	})

	err := action.Handle(context.Background(), 1, []traceEntities.TraceCreating{{TraceId: "t1"}}, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err.GetInternalError(), context.Canceled) {
		t.Fatalf("cancellation was lost through errs.Err: %v", err)
	}
}

func TestBufferInternalNilReturnsNil(t *testing.T) {
	if bufferErrors.Internal(nil) != nil {
		t.Fatal("Internal(nil) must return nil")
	}
}
