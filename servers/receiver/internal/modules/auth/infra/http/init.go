package authHttp

import (
	"sync"

	"slogger/internal/modules/user"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Middleware

func Init() *Middleware {
	once.Do(func() {
		instance = NewMiddleware(user.Init())
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Middleware {
	return NewMiddleware(user.NewWithConnection(conn))
}
