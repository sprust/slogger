package meByAdminUseCase

import (
	"sync"

	"slogger/internal/modules/auth/internal/errors"
	"slogger/internal/modules/auth/internal/objects"
	userEntities "slogger/internal/modules/user/entities"
)

var once sync.Once
var instance *UseCase

type UseCase struct{}

func Get() *UseCase {
	once.Do(func() {
		instance = New()
	})

	return instance
}

func New() *UseCase {
	return &UseCase{}
}

func (u *UseCase) Handle(loggedUser *userEntities.User, bearerToken string) (*objects.LoggedUser, errors.Error) {
	if loggedUser == nil || bearerToken == "" {
		return nil, errors.AuthenticationFailed()
	}

	return objects.NewLoggedUser(
		loggedUser.Id(),
		loggedUser.FirstName(),
		loggedUser.LastName(),
		loggedUser.Email(),
		bearerToken,
	), nil
}
