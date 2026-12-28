package findMcpAction

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/deps"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
	"slogger/internal/modules/mcp/internal/parameters"
	"slogger/internal/modules/mcp/internal/repository"
)

var once sync.Once
var instance *Action

type Action struct {
	rawMcpRepository repository.RawMcpRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().RawMcpRepository)
	})

	return instance
}

func New(rawMcpRepository repository.RawMcpRepository) *Action {
	return &Action{
		rawMcpRepository: rawMcpRepository,
	}
}

func (a *Action) Handle(ctx context.Context, id int) (*objects.RawMcp, errors.Error) {
	item, err := a.rawMcpRepository.FindOne(ctx, &parameters.FindMcpParams{
		Id: &id,
	})

	if err != nil {
		return nil, errors.Internal(err)
	}

	return item, nil
}
