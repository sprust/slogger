package deps

import (
	"sync"

	"slogger/internal/modules/mcp/internal/repository"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Deps

type Deps struct {
	McpRepository    repository.McpRepository
	RawMcpRepository repository.RawMcpRepository
}

func Get() *Deps {
	once.Do(func() {
		instance = New(mysql.Get())
	})

	return instance
}

func New(conn *mysql.Connection) *Deps {
	return &Deps{
		McpRepository:    repository.NewMysqlMcpRepository(conn),
		RawMcpRepository: repository.NewMysqlRawMcpRepository(conn),
	}
}
