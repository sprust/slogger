package testfactory

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
	"slogger/internal/testkit"
)

type ServiceOpts struct {
	Name      *string
	UniqueKey *string
	ApiToken  *string
	Position  *int
}

type ServiceFactory struct {
	repo repository.ServiceRepository
}

func NewServiceFactory(repo repository.ServiceRepository) *ServiceFactory {
	return &ServiceFactory{repo: repo}
}

func (f *ServiceFactory) Create(t *testing.T, opts ServiceOpts) int {
	t.Helper()

	name := testkit.Unique("service")
	if opts.Name != nil {
		name = *opts.Name
	}

	uniqueKey := testkit.Unique("service-key")
	if opts.UniqueKey != nil {
		uniqueKey = *opts.UniqueKey
	}

	apiToken := testkit.Unique("service-token")
	if opts.ApiToken != nil {
		apiToken = *opts.ApiToken
	}

	position := 1
	if opts.Position != nil {
		position = *opts.Position
	}

	id, err := f.repo.Create(
		context.Background(),
		parameters.NewCreateServiceParams(
			name,
			uniqueKey,
			apiToken,
			position,
		),
	)
	require.NoError(t, err)

	return id
}
