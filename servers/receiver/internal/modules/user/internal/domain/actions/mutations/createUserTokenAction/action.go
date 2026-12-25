package createUserTokenAction

import (
	"context"
	"crypto/rand"
	"math/big"
	"sync"
	"time"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/domain/actions/mutations/touchUserTokenAction"
	"slogger/internal/modules/user/internal/errors"
	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/modules/user/internal/repository/user_token_repository"
)

const (
	tokenLength   = 50
	tokenAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var once sync.Once
var instance *Action

type Action struct {
	userTokenRepository user_token_repository.UserTokenRepository
}

func Get() *Action {
	once.Do(func() {
		instance = New(deps.Get().UserTokenRepository)
	})

	return instance
}

func New(userTokenRepository user_token_repository.UserTokenRepository) *Action {
	return &Action{
		userTokenRepository: userTokenRepository,
	}
}

func (a *Action) Handle(ctx context.Context, userId int) (string, errors.Error) {
	token, err := generateToken(tokenLength)

	if err != nil {
		return "", errors.Internal(err)
	}

	now := time.Now().UTC()
	expiresAt := now.Add(touchUserTokenAction.IdleLifetime)

	_, err = a.userTokenRepository.Create(
		ctx,
		parameters.NewCreateUserTokenParams(userId, token, now, expiresAt),
	)

	if err != nil {
		return "", errors.Internal(err)
	}

	return token, nil
}

func generateToken(length int) (string, error) {
	result := make([]byte, length)
	alphabetLen := big.NewInt(int64(len(tokenAlphabet)))

	for index := range result {
		n, err := rand.Int(rand.Reader, alphabetLen)

		if err != nil {
			return "", err
		}

		result[index] = tokenAlphabet[n.Int64()]
	}

	return string(result), nil
}
