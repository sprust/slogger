package deleteMcpAction

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/deps"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/repository"
)

var once sync.Once
var instance *Action

type Action struct {
	mcpRepository repository.McpRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().McpRepository)
	})

	return instance
}

func New(mcpRepository repository.McpRepository) *Action {
	return &Action{
		mcpRepository: mcpRepository,
	}
}

func (a *Action) Handle(ctx context.Context, id int) errors.Error {
	deleted, err := a.mcpRepository.Delete(ctx, id)

	if err != nil {
		return errors.Internal(err)
	}

	if !deleted {
		return errors.NotFoundById(id)
	}

	return nil
}
