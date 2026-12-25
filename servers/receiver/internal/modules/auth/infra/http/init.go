package authHttp

import (
	"sync"

	"slogger/internal/modules/auth/internal/domain/actions/mutations/loginAction"
	"slogger/internal/modules/auth/internal/domain/actions/mutations/logoutAction"
	"slogger/internal/modules/auth/internal/domain/usecases/loginByAdminUseCase"
	"slogger/internal/modules/auth/internal/domain/usecases/logoutByAdminUseCase"
	"slogger/internal/modules/auth/internal/domain/usecases/meByAdminUseCase"
	"slogger/internal/modules/user"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Handler

func Init() *Handler {
	once.Do(func() {
		instance = NewHandler(
			NewMiddleware(user.Init()),
			loginByAdminUseCase.Get(),
			logoutByAdminUseCase.Get(),
			meByAdminUseCase.Get(),
		)
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Handler {
	userModule := user.NewWithConnection(conn)

	return NewHandler(
		NewMiddleware(userModule),
		loginByAdminUseCase.New(loginAction.New(userModule)),
		logoutByAdminUseCase.New(logoutAction.New(userModule)),
		meByAdminUseCase.New(),
	)
}
