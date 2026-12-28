package objects

import "time"

// RawWatcher mirrors the columns of the `watchers` table in migration order, excluding deleted_at.
type RawWatcher struct {
	id                    int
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
	lastCheckedAt         *time.Time
	lastTriggeredAt       *time.Time
	createdAt             *time.Time
	updatedAt             *time.Time
}

func NewRawWatcher(
	id int,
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
	lastCheckedAt *time.Time,
	lastTriggeredAt *time.Time,
	createdAt *time.Time,
	updatedAt *time.Time,
) *RawWatcher {
	return &RawWatcher{
		id:                    id,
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
		lastCheckedAt:         lastCheckedAt,
		lastTriggeredAt:       lastTriggeredAt,
		createdAt:             createdAt,
		updatedAt:             updatedAt,
	}
}

func (w *RawWatcher) Id() int {
	return w.id
}

func (w *RawWatcher) Name() string {
	return w.name
}

func (w *RawWatcher) Type() string {
	return w.watcherType
}

func (w *RawWatcher) Enabled() bool {
	return w.enabled
}

func (w *RawWatcher) TraceMatch() *string {
	return w.traceMatch
}

func (w *RawWatcher) Settings() string {
	return w.settings
}

func (w *RawWatcher) CooldownSeconds() int {
	return w.cooldownSeconds
}

func (w *RawWatcher) NotificationChannelId() *int {
	return w.notificationChannelId
}

func (w *RawWatcher) NotifyOnOpened() bool {
	return w.notifyOnOpened
}

func (w *RawWatcher) NotifyOnEvent() bool {
	return w.notifyOnEvent
}

func (w *RawWatcher) NotifyOnClosed() bool {
	return w.notifyOnClosed
}

func (w *RawWatcher) CollectSince() *time.Time {
	return w.collectSince
}

func (w *RawWatcher) LastCheckedAt() *time.Time {
	return w.lastCheckedAt
}

func (w *RawWatcher) LastTriggeredAt() *time.Time {
	return w.lastTriggeredAt
}

func (w *RawWatcher) CreatedAt() *time.Time {
	return w.createdAt
}

func (w *RawWatcher) UpdatedAt() *time.Time {
	return w.updatedAt
}
