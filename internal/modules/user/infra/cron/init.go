package userCron

import (
	"sync"

	"slogger/internal/modules/user/internal/deps"
	"slogger/internal/modules/user/internal/domain/actions/mutations/deleteExpiredUserTokensAction"
	"slogger/internal/platform/mysql"
	"slogger/pkg/foundation/cron"
)

const ClearExpiredTokensJobName = "user:tokens:clear"
const ClearExpiredTokensSchedule = cron.Daily

var once sync.Once
var instance *Schedules

type Schedules struct {
	deleteExpiredUserTokensAction *deleteExpiredUserTokensAction.Action
}

func Init() *Schedules {
	once.Do(func() {
		instance = NewSchedules(
			deleteExpiredUserTokensAction.Get(),
		)
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Schedules {
	dependencies := deps.New(conn)

	return NewSchedules(
		deleteExpiredUserTokensAction.New(dependencies.UserTokenRepository),
	)
}

func NewSchedules(deleteExpiredTokens *deleteExpiredUserTokensAction.Action) *Schedules {
	return &Schedules{
		deleteExpiredUserTokensAction: deleteExpiredTokens,
	}
}

func (s *Schedules) Tasks() []*cron.Task {
	return []*cron.Task{
		cron.NewTask(
			ClearExpiredTokensJobName,
			ClearExpiredTokensSchedule,
			s.clearExpiredTokens,
		),
	}
}
