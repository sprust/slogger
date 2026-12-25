package user

import (
	"context"

	"slogger/internal/modules/user/entities"
	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/domain/actions/mutations/touchUserTokenAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUserByTokenAction"
	"slogger/internal/platform/mysql"
)

type User struct {
	findUserByToken *findUserByTokenAction.Action
	touchUserToken  *touchUserTokenAction.Action
}

func Init() *User {
	return &User{
		findUserByToken: findUserByTokenAction.Get(),
		touchUserToken:  touchUserTokenAction.Get(),
	}
}

func NewWithConnection(conn *mysql.Connection) *User {
	dependencies := deps.New(conn)

	return &User{
		findUserByToken: findUserByTokenAction.New(
			dependencies.RawUserRepository,
			dependencies.RawUserTokenRepository,
		),
		touchUserToken: touchUserTokenAction.New(dependencies.UserTokenRepository),
	}
}

func (u *User) FindByToken(ctx context.Context, token string) (*entities.User, error) {
	return u.findUserByToken.Handle(ctx, token)
}

func (u *User) TouchToken(ctx context.Context, token string) (bool, error) {
	return u.touchUserToken.Handle(ctx, token)
}
