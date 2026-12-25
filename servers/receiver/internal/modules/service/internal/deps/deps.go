package deps

import (
	"slogger/internal/modules/service/internal/repository"
	"slogger/internal/platform/mysql"
	"sync"
)

var once sync.Once
var instance *Deps

type Deps struct {
	ServiceRepository    repository.ServiceRepository
	RawServiceRepository repository.RawServiceRepository
}

func Get() *Deps {
	once.Do(func() {
		instance = New(mysql.Get())
	})

	return instance
}

func New(conn *mysql.Connection) *Deps {
	return &Deps{
		ServiceRepository:    repository.NewMysqlServiceRepository(conn),
		RawServiceRepository: repository.NewMysqlRawServiceRepository(conn),
	}
}
