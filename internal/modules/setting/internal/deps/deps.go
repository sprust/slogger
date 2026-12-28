package deps

import (
	"sync"

	"slogger/internal/modules/setting/internal/repository"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Deps

type Deps struct {
	SettingRepository    repository.SettingRepository
	RawSettingRepository repository.RawSettingRepository
}

func Get() *Deps {
	once.Do(func() {
		instance = New(mysql.Get())
	})

	return instance
}

func New(conn *mysql.Connection) *Deps {
	return &Deps{
		SettingRepository:    repository.NewMysqlSettingRepository(conn),
		RawSettingRepository: repository.NewMysqlRawSettingRepository(conn),
	}
}
