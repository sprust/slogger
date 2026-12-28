package testfactory

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/modules/watcher/internal/repository/watcher_repository"
	"slogger/internal/testkit"
)

type WatcherOpts struct {
	Name                  *string
	Type                  *string
	Enabled               *bool
	TraceMatch            *string
	NoTraceMatch          bool
	Settings              *string
	CooldownSeconds       *int
	NotificationChannelId *int
	NotifyOnOpened        *bool
	NotifyOnEvent         *bool
	NotifyOnClosed        *bool
	CollectSince          *time.Time
}

type WatcherFactory struct {
	repo watcher_repository.WatcherRepository
}

func NewWatcherFactory(repo watcher_repository.WatcherRepository) *WatcherFactory {
	return &WatcherFactory{repo: repo}
}

func (f *WatcherFactory) Create(t *testing.T, opts WatcherOpts) int {
	t.Helper()

	name := testkit.Unique("watcher")
	if opts.Name != nil {
		name = *opts.Name
	}

	watcherType := "many_traces"
	if opts.Type != nil {
		watcherType = *opts.Type
	}

	enabled := true
	if opts.Enabled != nil {
		enabled = *opts.Enabled
	}

	var traceMatch *string
	if !opts.NoTraceMatch {
		if opts.TraceMatch != nil {
			traceMatch = opts.TraceMatch
		} else {
			traceMatch = testkit.Ptr(`{"v":2}`)
		}
	}

	settings := `{"window_minutes":5,"threshold":10}`
	if opts.Settings != nil {
		settings = *opts.Settings
	}

	cooldownSeconds := 60
	if opts.CooldownSeconds != nil {
		cooldownSeconds = *opts.CooldownSeconds
	}

	notifyOnOpened := true
	if opts.NotifyOnOpened != nil {
		notifyOnOpened = *opts.NotifyOnOpened
	}

	notifyOnEvent := false
	if opts.NotifyOnEvent != nil {
		notifyOnEvent = *opts.NotifyOnEvent
	}

	notifyOnClosed := false
	if opts.NotifyOnClosed != nil {
		notifyOnClosed = *opts.NotifyOnClosed
	}

	collectSince := opts.CollectSince
	if collectSince == nil {
		now := time.Now().UTC()
		collectSince = &now
	}

	id, err := f.repo.Create(
		context.Background(),
		parameters.NewCreateWatcherParams(
			name,
			watcherType,
			enabled,
			traceMatch,
			settings,
			cooldownSeconds,
			opts.NotificationChannelId,
			notifyOnOpened,
			notifyOnEvent,
			notifyOnClosed,
			collectSince,
		),
	)
	require.NoError(t, err)

	return id
}
