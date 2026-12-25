//go:build integration

package watcher_repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/modules/watcher/internal/repository/watcher_repository"
	"slogger/internal/modules/watcher/internal/testfactory"
	"slogger/internal/platform/mysql"
	"slogger/internal/testkit"
)

func TestMysqlWatcherRepositoriesIntegration(t *testing.T) {
	env := testkit.New(t)
	ctx := context.Background()

	writeRepo := watcher_repository.NewMysqlWatcherRepository(env.Mysql())
	rawRepo := watcher_repository.NewMysqlRawWatcherRepository(env.Mysql())
	factory := testfactory.NewWatcherFactory(writeRepo)

	enabledId := factory.Create(t, testfactory.WatcherOpts{
		Enabled:    testkit.Ptr(true),
		TraceMatch: testkit.Ptr(`{"v":2,"types":["http"]}`),
	})

	disabledId := factory.Create(t, testfactory.WatcherOpts{
		Enabled: testkit.Ptr(false),
	})

	noMatchId := factory.Create(t, testfactory.WatcherOpts{
		Enabled:      testkit.Ptr(true),
		NoTraceMatch: true,
	})

	deletedId := factory.Create(t, testfactory.WatcherOpts{
		Enabled: testkit.Ptr(true),
	})
	require.NoError(t, writeRepo.Delete(ctx, deletedId))

	allIds := []int{enabledId, disabledId, noMatchId, deletedId}

	cases := []struct {
		name        string
		params      *parameters.FindWatcherParams
		expectedIds []int
	}{
		{
			name: "enabled with trace match excludes deleted and null match",
			params: &parameters.FindWatcherParams{
				Ids:           &allIds,
				Enabled:       testkit.Ptr(true),
				HasTraceMatch: testkit.Ptr(true),
				Sort: []parameters.WatcherSort{
					{Field: parameters.WatcherSortFieldId, Direction: mysql.SortAsc},
				},
			},
			expectedIds: []int{enabledId},
		},
		{
			name: "without trace match returns only null trace_match row",
			params: &parameters.FindWatcherParams{
				Ids:           &allIds,
				HasTraceMatch: testkit.Ptr(false),
			},
			expectedIds: []int{noMatchId},
		},
		{
			name: "disabled returns only disabled row",
			params: &parameters.FindWatcherParams{
				Ids:     &allIds,
				Enabled: testkit.Ptr(false),
			},
			expectedIds: []int{disabledId},
		},
		{
			name: "with deleted includes soft-deleted watcher",
			params: &parameters.FindWatcherParams{
				Ids:         &allIds,
				WithDeleted: true,
				Sort: []parameters.WatcherSort{
					{Field: parameters.WatcherSortFieldId, Direction: mysql.SortAsc},
				},
			},
			expectedIds: []int{enabledId, disabledId, noMatchId, deletedId},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := rawRepo.FindMany(ctx, tc.params)
			require.NoError(t, err)

			gotIds := make([]int, 0, len(rows))
			for _, row := range rows {
				gotIds = append(gotIds, row.Id())
			}

			assert.Equal(t, tc.expectedIds, gotIds)
		})
	}

	existsDeleted, err := writeRepo.Exists(ctx, &parameters.FindWatcherParams{
		Id: testkit.Ptr(deletedId),
	})
	require.NoError(t, err)
	assert.False(t, existsDeleted)

	existsWithDeleted, err := writeRepo.Exists(ctx, &parameters.FindWatcherParams{
		Id:          testkit.Ptr(deletedId),
		WithDeleted: true,
	})
	require.NoError(t, err)
	assert.True(t, existsWithDeleted)

	countActive, err := rawRepo.Count(ctx, &parameters.FindWatcherParams{
		Ids: &allIds,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3), countActive)
}
