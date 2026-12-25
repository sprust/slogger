//go:build integration

package findServiceByTokenAction

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/internal/modules/service/internal/domain/services/tokenCache"
	"slogger/internal/modules/service/internal/repository"
	"slogger/internal/modules/service/internal/testfactory"
	"slogger/internal/testkit"
)

func TestHandleAgainstRealMysql(t *testing.T) {
	env := testkit.New(t)
	ctx := context.Background()

	writeRepo := repository.NewMysqlServiceRepository(env.Mysql())
	rawRepo := repository.NewMysqlRawServiceRepository(env.Mysql())
	factory := testfactory.NewServiceFactory(writeRepo)

	existingToken := testkit.Unique("live-token")
	expectedId := factory.Create(t, testfactory.ServiceOpts{
		ApiToken: testkit.Ptr(existingToken),
	})

	action := New(rawRepo, tokenCache.New(time.Minute))

	cases := []struct {
		name           string
		token          string
		expectedId     int
		expectNotFound bool
	}{
		{
			name:       "existing token resolves service id",
			token:      existingToken,
			expectedId: expectedId,
		},
		{
			name:           "unknown token returns not found",
			token:          testkit.Unique("unknown-token"),
			expectNotFound: true,
		},
		{
			name:           "empty token returns not found",
			token:          "",
			expectNotFound: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id, err := action.Handle(ctx, tc.token)

			if tc.expectNotFound {
				require.Error(t, err)
				assert.True(t, err.IsNotFound())
				assert.Equal(t, 0, id)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedId, id)
		})
	}
}
