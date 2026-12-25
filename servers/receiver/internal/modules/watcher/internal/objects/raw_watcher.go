package objects

import "time"

// RawWatcher mirrors the columns of the `watchers` table in migration order, excluding deleted_at.
type RawWatcher struct {
	Id                    int
	Name                  string
	Type                  string
	Enabled               bool
	TraceMatch            *string
	Settings              string
	CooldownSeconds       int
	NotificationChannelId *int
	NotifyOnOpened        bool
	NotifyOnEvent         bool
	NotifyOnClosed        bool
	CollectSince          *time.Time
	LastCheckedAt         *time.Time
	LastTriggeredAt       *time.Time
	CreatedAt             *time.Time
	UpdatedAt             *time.Time
}
