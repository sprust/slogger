//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userCron "slogger/internal/modules/user/infra/cron"
	userTestFactory "slogger/internal/modules/user/testfactory"
	"slogger/internal/testkit"
	"slogger/pkg/foundation/cron"
)

func TestCronRegistersAndRunsUserTokensClear(t *testing.T) {
	env := testkit.New(t)
	tokenFactory := userTestFactory.NewUserTokenFactory(env.Mysql())

	scheduler, err := newScheduler(
		userCron.NewWithConnection(env.Mysql()),
	)
	require.NoError(t, err)

	assert.Equal(t, []cron.JobInfo{
		{
			Name:               userCron.ClearExpiredTokensJobName,
			Spec:               userCron.ClearExpiredTokensSchedule,
			WithoutOverlapping: false,
		},
	}, scheduler.Jobs())

	expiredAt := time.Now().UTC().Add(-time.Hour)
	createdAt := time.Now().UTC().Add(-10 * 24 * time.Hour)
	tokenFactory.Create(t, userTestFactory.UserTokenOpts{
		Now:       &createdAt,
		ExpiresAt: &expiredAt,
	})

	activeExpiresAt := time.Now().UTC().Add(48 * time.Hour)
	tokenFactory.Create(t, userTestFactory.UserTokenOpts{
		ExpiresAt: &activeExpiresAt,
	})

	require.NoError(t, scheduler.RunJob(context.Background(), userCron.ClearExpiredTokensJobName))

	db, err := env.Mysql().DB(context.Background())
	require.NoError(t, err)

	var expiredCount int
	err = db.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM user_tokens WHERE expires_at <= UTC_TIMESTAMP()",
	).Scan(&expiredCount)
	require.NoError(t, err)
	assert.Equal(t, 0, expiredCount)

	var activeCount int
	err = db.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM user_tokens WHERE expires_at > UTC_TIMESTAMP()",
	).Scan(&activeCount)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, activeCount, 1)
}
