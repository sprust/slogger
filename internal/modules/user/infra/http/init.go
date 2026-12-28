package userHttp

import (
	"sync"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/domain/actions/mutations/createUserAction"
	"slogger/internal/modules/user/internal/domain/actions/mutations/updateUserAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUserAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUsersAction"
	"slogger/internal/modules/user/internal/domain/usecases/createUserByAdminUseCase"
	"slogger/internal/modules/user/internal/domain/usecases/findUsersByAdminUseCase"
	"slogger/internal/modules/user/internal/domain/usecases/updateUserByAdminUseCase"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Handler

func Init() *Handler {
	once.Do(func() {
		instance = NewHandler(
			findUsersByAdminUseCase.Get(),
			createUserByAdminUseCase.Get(),
			updateUserByAdminUseCase.Get(),
		)
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Handler {
	dependencies := deps.New(conn)

	findUsers := findUsersAction.New(dependencies.RawUserRepository)
	findUser := findUserAction.New(dependencies.RawUserRepository)
	createUser := createUserAction.New(dependencies.UserRepository)
	updateUser := updateUserAction.New(dependencies.UserRepository)

	return NewHandler(
		findUsersByAdminUseCase.New(findUsers),
		createUserByAdminUseCase.New(createUser, findUser),
		updateUserByAdminUseCase.New(updateUser, findUser),
	)
}
