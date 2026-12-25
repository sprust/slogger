//go:build integration

package collector

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/internal/modules/watcher/internal/repository/watcher_repository"
	"slogger/internal/modules/watcher/internal/testfactory"
	"slogger/internal/testkit"
)

func TestReloadLoadsOnlyActiveWatchersWithTraceMatchFromMysql(t *testing.T) {
	env := testkit.New(t)
	ctx := context.Background()

	writeRepo := watcher_repository.NewMysqlWatcherRepository(env.Mysql())
	rawRepo := watcher_repository.NewMysqlRawWatcherRepository(env.Mysql())
	factory := testfactory.NewWatcherFactory(writeRepo)

	uniqueTag := testkit.Unique("tag")
	matchJson := fmt.Sprintf(`{"v":2,"tags":[%q]}`, uniqueTag)

	activeId := factory.Create(t, testfactory.WatcherOpts{
		Enabled:    testkit.Ptr(true),
		TraceMatch: testkit.Ptr(matchJson),
	})

	disabledId := factory.Create(t, testfactory.WatcherOpts{
		Enabled:    testkit.Ptr(false),
		TraceMatch: testkit.Ptr(matchJson),
	})

	deletedId := factory.Create(t, testfactory.WatcherOpts{
		Enabled:    testkit.Ptr(true),
		TraceMatch: testkit.Ptr(matchJson),
	})
	require.NoError(t, writeRepo.Delete(ctx, deletedId))

	noMatchId := factory.Create(t, testfactory.WatcherOpts{
		Enabled:      testkit.Ptr(true),
		NoTraceMatch: true,
	})

	service := New(rawRepo, nil)
	require.NoError(t, service.Reload(ctx))

	service.AddTrace(1, "trace-1", "http", []string{uniqueTag}, "ok", nil, time.Now().UTC(), true)
	buckets := service.takeBuckets(true)

	assert.Contains(t, buckets, activeId)
	assert.NotContains(t, buckets, disabledId)
	assert.NotContains(t, buckets, deletedId)
	assert.NotContains(t, buckets, noMatchId)
}
