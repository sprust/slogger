//go:build integration

package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/internal/modules/service/internal/parameters"
	"slogger/internal/modules/service/internal/repository"
	"slogger/internal/modules/service/internal/testfactory"
	"slogger/internal/platform/mysql"
	"slogger/internal/testkit"
)

func TestMysqlServiceRepositoriesIntegration(t *testing.T) {
	env := testkit.New(t)
	ctx := context.Background()

	writeRepo := repository.NewMysqlServiceRepository(env.Mysql())
	rawRepo := repository.NewMysqlRawServiceRepository(env.Mysql())
	factory := testfactory.NewServiceFactory(writeRepo)

	firstToken := testkit.Unique("token-a")
	firstKey := testkit.Unique("key-a")
	firstId := factory.Create(t, testfactory.ServiceOpts{
		Name:      testkit.Ptr("Service A"),
		UniqueKey: testkit.Ptr(firstKey),
		ApiToken:  testkit.Ptr(firstToken),
		Position:  testkit.Ptr(20),
	})

	secondToken := testkit.Unique("token-b")
	secondKey := testkit.Unique("key-b")
	secondId := factory.Create(t, testfactory.ServiceOpts{
		Name:      testkit.Ptr("Service B"),
		UniqueKey: testkit.Ptr(secondKey),
		ApiToken:  testkit.Ptr(secondToken),
		Position:  testkit.Ptr(10),
	})

	t.Run("FindOne by ApiToken returns RawService or nil", func(t *testing.T) {
		found, err := rawRepo.FindOne(ctx, &parameters.FindServiceParams{
			ApiToken: testkit.Ptr(firstToken),
		})
		require.NoError(t, err)
		require.NotNil(t, found)

		assert.Equal(t, firstId, found.Id())
		assert.Equal(t, "Service A", found.Name())
		assert.Equal(t, firstKey, found.UniqueKey())
		assert.Equal(t, firstToken, found.ApiToken())
		assert.Equal(t, 20, found.Position())
		assert.NotNil(t, found.CreatedAt())

		missing, err := rawRepo.FindOne(ctx, &parameters.FindServiceParams{
			ApiToken: testkit.Ptr(testkit.Unique("missing-token")),
		})
		require.NoError(t, err)
		assert.Nil(t, missing)
	})

	t.Run("Exists checks matching rows", func(t *testing.T) {
		exists, err := writeRepo.Exists(ctx, &parameters.FindServiceParams{
			UniqueKey: testkit.Ptr(secondKey),
		})
		require.NoError(t, err)
		assert.True(t, exists)

		missing, err := writeRepo.Exists(ctx, &parameters.FindServiceParams{
			UniqueKey: testkit.Ptr(testkit.Unique("missing-key")),
		})
		require.NoError(t, err)
		assert.False(t, missing)
	})

	t.Run("FindMany and Count respect Ids filter, empty Ids pointer and Sort", func(t *testing.T) {
		var nilSlice []int
		emptySlice := []int{}

		cases := []struct {
			name        string
			params      *parameters.FindServiceParams
			expectedIds []int
		}{
			{
				name: "sorted by position asc",
				params: &parameters.FindServiceParams{
					Ids: testkit.Ptr([]int{firstId, secondId}),
					Sort: []parameters.ServiceSort{
						{Field: parameters.ServiceSortFieldPosition, Direction: mysql.SortAsc},
					},
				},
				expectedIds: []int{secondId, firstId},
			},
			{
				name: "sorted by position desc with limit",
				params: &parameters.FindServiceParams{
					Ids: testkit.Ptr([]int{firstId, secondId}),
					Sort: []parameters.ServiceSort{
						{Field: parameters.ServiceSortFieldPosition, Direction: mysql.SortDesc},
					},
					Limit: testkit.Ptr(int64(1)),
				},
				expectedIds: []int{firstId},
			},
			{
				name:        "empty slice pointer returns zero rows",
				params:      &parameters.FindServiceParams{Ids: &emptySlice},
				expectedIds: []int{},
			},
			{
				name:        "nil slice pointer returns zero rows",
				params:      &parameters.FindServiceParams{Ids: &nilSlice},
				expectedIds: []int{},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				items, err := rawRepo.FindMany(ctx, tc.params)
				require.NoError(t, err)

				gotIds := make([]int, 0, len(items))
				for _, item := range items {
					gotIds = append(gotIds, item.Id())
				}

				assert.Equal(t, tc.expectedIds, gotIds)
			})
		}

		count, err := rawRepo.Count(ctx, &parameters.FindServiceParams{
			Ids: testkit.Ptr([]int{firstId, secondId}),
		})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})
}
