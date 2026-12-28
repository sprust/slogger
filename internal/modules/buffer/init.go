package buffer

import (
	"context"
	"slogger/internal/modules/buffer/entities"
	"slogger/internal/modules/buffer/internal/domain/actions/mutations/deleteBufferByIdsAction"
	"slogger/internal/modules/buffer/internal/domain/actions/mutations/markBufferFailedAction"
	"slogger/internal/modules/buffer/internal/domain/actions/mutations/saveBufferAction"
	"slogger/internal/modules/buffer/internal/domain/actions/queries/findBufferForTransporterAction"
	traceEntities "slogger/internal/modules/trace/entities"
	"sync"
)

var once sync.Once
var instance *Buffer

type Buffer struct {
	saveAction               *saveBufferAction.Action
	findForTransporterAction *findBufferForTransporterAction.Action
	deleteByIdsAction        *deleteBufferByIdsAction.Action
	markFailedAction         *markBufferFailedAction.Action
}

func Get() *Buffer {
	once.Do(func() {
		instance = &Buffer{
			saveAction:               saveBufferAction.Get(),
			findForTransporterAction: findBufferForTransporterAction.Get(),
			deleteByIdsAction:        deleteBufferByIdsAction.Get(),
			markFailedAction:         markBufferFailedAction.Get(),
		}
	})

	return instance
}

func (b *Buffer) Save(
	ctx context.Context,
	serviceId int,
	creating []traceEntities.TraceCreating,
	updating []traceEntities.TraceUpdating,
) error {
	if err := b.saveAction.Handle(ctx, serviceId, creating, updating); err != nil {
		return err
	}

	return nil
}

func (b *Buffer) FindForTransporter(ctx context.Context) (*entities.Batch, error) {
	batch, err := b.findForTransporterAction.Handle(ctx)

	if err != nil {
		return nil, err
	}

	return batch, nil
}

func (b *Buffer) DeleteByIds(ctx context.Context, ids []string) (int64, error) {
	count, err := b.deleteByIdsAction.Handle(ctx, ids)

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (b *Buffer) MarkFailed(ctx context.Context, ids []string, maxAttempts int) error {
	if err := b.markFailedAction.Handle(ctx, ids, maxAttempts); err != nil {
		return err
	}

	return nil
}
