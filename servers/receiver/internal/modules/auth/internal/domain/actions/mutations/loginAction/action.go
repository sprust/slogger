package loginAction

import (
	"context"
	stdErrors "errors"
	"sync"

	"golang.org/x/crypto/bcrypt"

	"slogger/internal/modules/auth/internal/errors"
	"slogger/internal/modules/auth/internal/objects"
	"slogger/internal/modules/auth/internal/parameters"
	"slogger/internal/modules/user"
	userEntities "slogger/internal/modules/user/entities"
)

type UserGateway interface {
	FindByEmail(ctx context.Context, email string) (*userEntities.UserCredentials, error)
	CreateToken(ctx context.Context, userId int) (string, error)
}

var once sync.Once
var instance *Action

type Action struct {
	userGateway UserGateway
}

func Get() *Action {
	once.Do(func() {
		instance = New(user.Init())
	})

	return instance
}

func New(userGateway UserGateway) *Action {
	return &Action{
		userGateway: userGateway,
	}
}

func (a *Action) Handle(ctx context.Context, params *parameters.LoginParams) (*objects.LoggedUser, errors.Error) {
	creds, err := a.userGateway.FindByEmail(ctx, params.Email())

	if err != nil {
		return nil, errors.Internal(err)
	}

	if creds == nil {
		return nil, nil
	}

	err = bcrypt.CompareHashAndPassword([]byte(creds.PasswordHash()), []byte(params.Password()))

	if err != nil {
		if stdErrors.Is(err, bcrypt.ErrMismatchedHashAndPassword) || stdErrors.Is(err, bcrypt.ErrHashTooShort) {
			return nil, nil
		}

		return nil, errors.Internal(err)
	}

	apiToken, err := a.userGateway.CreateToken(ctx, creds.Id())

	if err != nil {
		return nil, errors.Internal(err)
	}

	return objects.NewLoggedUser(
		creds.Id(),
		creds.FirstName(),
		creds.LastName(),
		creds.Email(),
		apiToken,
	), nil
}
