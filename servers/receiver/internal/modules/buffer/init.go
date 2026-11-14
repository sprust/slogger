package buffer

import (
	"context"
	"slogger/internal/modules/buffer/entities"
	"slogger/internal/modules/buffer/internal/domain/actions/mutations/deleteBufferByIdsAction"
	"slogger/internal/modules/buffer/internal/domain/actions/mutations/markBufferFailedAction"
	"slogger/internal/modules/buffer/internal/domain/actions/mutations/saveBufferAction"
	"slogger/internal/modules/buffer/internal/domain/actions/queries/findBufferForTransporterAction"
	"slogger/internal/modules/buffer/internal/errors"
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
) errors.Error {
	return b.saveAction.Handle(ctx, serviceId, creating, updating)
}

func (b *Buffer) FindForTransporter(ctx context.Context) (*entities.Batch, errors.Error) {
	return b.findForTransporterAction.Handle(ctx)
}

func (b *Buffer) DeleteByIds(ctx context.Context, ids []string) (int64, errors.Error) {
	return b.deleteByIdsAction.Handle(ctx, ids)
}

func (b *Buffer) MarkFailed(ctx context.Context, ids []string, maxAttempts int) errors.Error {
	return b.markFailedAction.Handle(ctx, ids, maxAttempts)
}
