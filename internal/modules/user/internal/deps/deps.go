package deps

import (
	"slogger/internal/modules/user/internal/repository/user_repository"
	"slogger/internal/modules/user/internal/repository/user_token_repository"
	"slogger/internal/platform/mysql"
	"sync"
)

var once sync.Once
var instance *Deps

type Deps struct {
	UserRepository         user_repository.UserRepository
	RawUserRepository      user_repository.RawUserRepository
	UserTokenRepository    user_token_repository.UserTokenRepository
	RawUserTokenRepository user_token_repository.RawUserTokenRepository
}

func Get() *Deps {
	once.Do(func() {
		instance = New(mysql.Get())
	})

	return instance
}

func New(conn *mysql.Connection) *Deps {
	return &Deps{
		UserRepository:         user_repository.NewMysqlUserRepository(conn),
		RawUserRepository:      user_repository.NewMysqlRawUserRepository(conn),
		UserTokenRepository:    user_token_repository.NewMysqlUserTokenRepository(conn),
		RawUserTokenRepository: user_token_repository.NewMysqlRawUserTokenRepository(conn),
	}
}
