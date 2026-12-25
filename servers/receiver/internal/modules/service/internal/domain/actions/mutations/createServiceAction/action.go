package createServiceAction

import (
	"context"
	"crypto/rand"
	"math/big"
	"sync"

	"github.com/gosimple/slug"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/errors"
	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
)

const (
	apiTokenLength   = 50
	apiTokenAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var once sync.Once
var instance *Action

type Action struct {
	serviceRepository    repository.ServiceRepository
	rawServiceRepository repository.RawServiceRepository
}

func Get() *Action {
	once.Do(func() {
		dependencies := deps.Get()

		instance = New(
			dependencies.ServiceRepository,
			dependencies.RawServiceRepository,
		)
	})

	return instance
}

func New(
	serviceRepository repository.ServiceRepository,
	rawServiceRepository repository.RawServiceRepository,
) *Action {
	return &Action{
		serviceRepository:    serviceRepository,
		rawServiceRepository: rawServiceRepository,
	}
}

func (a *Action) Handle(ctx context.Context, params *parameters.CreateServiceByAdminParams) (int, errors.Error) {
	uniqueKey := slug.Make(params.Name())

	exists, err := a.serviceRepository.Exists(ctx, &parameters.FindServiceParams{
		UniqueKey: &uniqueKey,
	})

	if err != nil {
		return 0, errors.Internal(err)
	}

	if exists {
		return 0, errors.AlreadyExists(params.Name())
	}

	maxPosition, err := a.rawServiceRepository.MaxPosition(ctx)

	if err != nil {
		return 0, errors.Internal(err)
	}

	apiToken, err := generateApiToken(apiTokenLength)

	if err != nil {
		return 0, errors.Internal(err)
	}

	id, err := a.serviceRepository.Create(
		ctx,
		parameters.NewCreateServiceParams(
			params.Name(),
			uniqueKey,
			apiToken,
			maxPosition+1,
		),
	)

	if err != nil {
		return 0, errors.Internal(err)
	}

	return id, nil
}

func generateApiToken(length int) (string, error) {
	result := make([]byte, length)
	alphabetLen := big.NewInt(int64(len(apiTokenAlphabet)))

	for index := range result {
		n, err := rand.Int(rand.Reader, alphabetLen)

		if err != nil {
			return "", err
		}

		result[index] = apiTokenAlphabet[n.Int64()]
	}

	return string(result), nil
}
