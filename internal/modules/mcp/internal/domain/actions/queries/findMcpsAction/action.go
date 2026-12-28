package findMcpsAction

import (
	"context"
	"sync"

	"slogger/internal/modules/mcp/internal/deps"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
	"slogger/internal/modules/mcp/internal/parameters"
	"slogger/internal/modules/mcp/internal/repository"
	"slogger/internal/platform/mysql"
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

func (a *Action) Handle(ctx context.Context) ([]*objects.RawMcp, errors.Error) {
	items, err := a.rawMcpRepository.FindMany(ctx, &parameters.FindMcpParams{
		Sort: []parameters.McpSort{
			{
				Field:     parameters.McpSortFieldId,
				Direction: mysql.SortAsc,
			},
		},
	})

	if err != nil {
		return nil, errors.Internal(err)
	}

	return items, nil
}
