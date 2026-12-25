package parameters

import "time"

type CreateWatcherParams struct {
	name                  string
	watcherType           string
	enabled               bool
	traceMatch            *string
	settings              string
	cooldownSeconds       int
	notificationChannelId *int
	notifyOnOpened        bool
	notifyOnEvent         bool
	notifyOnClosed        bool
	collectSince          *time.Time
}

func NewCreateWatcherParams(
	name string,
	watcherType string,
	enabled bool,
	traceMatch *string,
	settings string,
	cooldownSeconds int,
	notificationChannelId *int,
	notifyOnOpened bool,
	notifyOnEvent bool,
	notifyOnClosed bool,
	collectSince *time.Time,
) *CreateWatcherParams {
	return &CreateWatcherParams{
		name:                  name,
		watcherType:           watcherType,
		enabled:               enabled,
		traceMatch:            traceMatch,
		settings:              settings,
		cooldownSeconds:       cooldownSeconds,
		notificationChannelId: notificationChannelId,
		notifyOnOpened:        notifyOnOpened,
		notifyOnEvent:         notifyOnEvent,
		notifyOnClosed:        notifyOnClosed,
		collectSince:          collectSince,
	}
}

func (p *CreateWatcherParams) Name() string {
	return p.name
}

func (p *CreateWatcherParams) Type() string {
	return p.watcherType
}

func (p *CreateWatcherParams) Enabled() bool {
	return p.enabled
}

func (p *CreateWatcherParams) TraceMatch() *string {
	return p.traceMatch
}

func (p *CreateWatcherParams) Settings() string {
	return p.settings
}

func (p *CreateWatcherParams) CooldownSeconds() int {
	return p.cooldownSeconds
}

func (p *CreateWatcherParams) NotificationChannelId() *int {
	return p.notificationChannelId
}

func (p *CreateWatcherParams) NotifyOnOpened() bool {
	return p.notifyOnOpened
}

func (p *CreateWatcherParams) NotifyOnEvent() bool {
	return p.notifyOnEvent
}

func (p *CreateWatcherParams) NotifyOnClosed() bool {
	return p.notifyOnClosed
}

func (p *CreateWatcherParams) CollectSince() *time.Time {
	return p.collectSince
}
