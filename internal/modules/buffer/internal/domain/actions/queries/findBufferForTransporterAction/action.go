package findBufferForTransporterAction

import (
	"context"
	"slogger/internal/config"
	"slogger/internal/modules/buffer/entities"
	"slogger/internal/modules/buffer/internal/deps"
	"slogger/internal/modules/buffer/internal/errors"
	"slogger/internal/modules/buffer/internal/repository"
	"sync"
)

var once sync.Once
var instance *Action

type Action struct {
	repository repository.BufferRepository
	batchSize  int
}

func Get() *Action {
	once.Do(func() {
		instance = New(
			deps.Get().BufferRepository,
			config.Get().Receiver().TransporterBatchSize(),
		)
	})

	return instance
}

func New(repository repository.BufferRepository, batchSize int) *Action {
	return &Action{
		repository: repository,
		batchSize:  batchSize,
	}
}

func (a *Action) Handle(ctx context.Context) (*entities.Batch, errors.Error) {
	batch, err := a.repository.FindMany(ctx, a.batchSize)

	if err != nil {
		return nil, errors.Internal(err)
	}

	return batch, nil
}
