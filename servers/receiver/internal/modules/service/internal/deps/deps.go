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
		conn := mysql.Get()

		instance = &Deps{
			ServiceRepository:    repository.NewMysqlServiceRepository(conn),
			RawServiceRepository: repository.NewMysqlRawServiceRepository(conn),
		}
	})

	return instance
}
