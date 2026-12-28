package createMcpAction

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/deps"
	"slogger/internal/modules/mcp/internal/domain/services/tokenGenerator"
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

func (a *Action) Handle(ctx context.Context, params *parameters.CreateMcpByAdminParams) (int, errors.Error) {
	token, err := tokenGenerator.Generate()

	if err != nil {
		return 0, errors.Internal(err)
	}

	id, err := a.mcpRepository.Create(
		ctx,
		parameters.NewCreateMcpParams(params.Name(), token, true),
	)

	if err != nil {
		return 0, errors.Internal(err)
	}

	return id, nil
}
