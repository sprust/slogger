package updateMcpAction

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/deps"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/parameters"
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

func (a *Action) Handle(ctx context.Context, params *parameters.UpdateMcpParams) errors.Error {
	id := params.Id()

	exists, err := a.mcpRepository.Exists(ctx, &parameters.FindMcpParams{
		Id: &id,
	})

	if err != nil {
		return errors.Internal(err)
	}

	if !exists {
		return errors.NotFoundById(id)
	}

	if err := a.mcpRepository.Update(ctx, params); err != nil {
		return errors.Internal(err)
	}

	return nil
}
