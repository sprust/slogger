package userConsole

import (
	"sync"

	"github.com/spf13/cobra"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/domain/actions/mutations/createUserAction"
	"slogger/internal/modules/user/internal/domain/actions/mutations/deleteExpiredUserTokensAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUserAction"
	"slogger/internal/modules/user/internal/domain/usecases/createUserByAdminUseCase"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Commands

type Commands struct {
	createUserByAdminUseCase      *createUserByAdminUseCase.UseCase
	deleteExpiredUserTokensAction *deleteExpiredUserTokensAction.Action
}

func Init() *Commands {
	once.Do(func() {
		instance = NewCommands(
			createUserByAdminUseCase.Get(),
			deleteExpiredUserTokensAction.Get(),
		)
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Commands {
	dependencies := deps.New(conn)

	createUser := createUserAction.New(dependencies.UserRepository)
	findUser := findUserAction.New(dependencies.RawUserRepository)
	deleteExpiredTokens := deleteExpiredUserTokensAction.New(dependencies.UserTokenRepository)

	return NewCommands(
		createUserByAdminUseCase.New(createUser, findUser),
		deleteExpiredTokens,
	)
}

func NewCommands(
	createUser *createUserByAdminUseCase.UseCase,
	deleteExpiredTokens *deleteExpiredUserTokensAction.Action,
) *Commands {
	return &Commands{
		createUserByAdminUseCase:      createUser,
		deleteExpiredUserTokensAction: deleteExpiredTokens,
	}
}

func (c *Commands) Register(root *cobra.Command) {
	root.AddCommand(
		c.newCreateUserCommand(),
		c.newClearExpiredTokensCommand(),
	)
}
