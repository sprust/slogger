package user

import (
	"context"

	"slogger/internal/modules/user/entities"
	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/domain/actions/mutations/createUserTokenAction"
	"slogger/internal/modules/user/internal/domain/actions/mutations/deleteUserTokenAction"
	"slogger/internal/modules/user/internal/domain/actions/mutations/touchUserTokenAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUserByEmailAction"
	"slogger/internal/modules/user/internal/domain/actions/queries/findUserByTokenAction"
	"slogger/internal/platform/mysql"
)

type User struct {
	findUserByToken *findUserByTokenAction.Action
	findUserByEmail *findUserByEmailAction.Action
	createUserToken *createUserTokenAction.Action
	touchUserToken  *touchUserTokenAction.Action
	deleteUserToken *deleteUserTokenAction.Action
}

func Init() *User {
	return &User{
		findUserByToken: findUserByTokenAction.Get(),
		findUserByEmail: findUserByEmailAction.Get(),
		createUserToken: createUserTokenAction.Get(),
		touchUserToken:  touchUserTokenAction.Get(),
		deleteUserToken: deleteUserTokenAction.Get(),
	}
}

func NewWithConnection(conn *mysql.Connection) *User {
	dependencies := deps.New(conn)

	return &User{
		findUserByToken: findUserByTokenAction.New(
			dependencies.RawUserRepository,
			dependencies.RawUserTokenRepository,
		),
		findUserByEmail: findUserByEmailAction.New(dependencies.RawUserRepository),
		createUserToken: createUserTokenAction.New(dependencies.UserTokenRepository),
		touchUserToken:  touchUserTokenAction.New(dependencies.UserTokenRepository),
		deleteUserToken: deleteUserTokenAction.New(dependencies.UserTokenRepository),
	}
}

func (u *User) FindByToken(ctx context.Context, token string) (*entities.User, error) {
	return u.findUserByToken.Handle(ctx, token)
}

func (u *User) FindByEmail(ctx context.Context, email string) (*entities.UserCredentials, error) {
	creds, err := u.findUserByEmail.Handle(ctx, email)

	if err != nil {
		return nil, err
	}

	return creds, nil
}

func (u *User) CreateToken(ctx context.Context, userId int) (string, error) {
	token, err := u.createUserToken.Handle(ctx, userId)

	if err != nil {
		return "", err
	}

	return token, nil
}

func (u *User) TouchToken(ctx context.Context, token string) (bool, error) {
	return u.touchUserToken.Handle(ctx, token)
}

func (u *User) DeleteToken(ctx context.Context, token string) error {
	if err := u.deleteUserToken.Handle(ctx, token); err != nil {
		return err
	}

	return nil
}
