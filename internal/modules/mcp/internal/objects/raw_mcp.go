package objects

import "time"

// RawMcp mirrors the columns of the `mcps` table in migration order.
type RawMcp struct {
	id            int
	name          string
	token         string
	enabled       bool
	requestsCount int64
	lastUsedAt    *time.Time
	createdAt     *time.Time
	updatedAt     *time.Time
}

func NewRawMcp(
	id int,
	name string,
	token string,
	enabled bool,
	requestsCount int64,
	lastUsedAt *time.Time,
	createdAt *time.Time,
	updatedAt *time.Time,
) *RawMcp {
	return &RawMcp{
		id:            id,
		name:          name,
		token:         token,
		enabled:       enabled,
		requestsCount: requestsCount,
		lastUsedAt:    lastUsedAt,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

func (m *RawMcp) Id() int {
	return m.id
}

func (m *RawMcp) Name() string {
	return m.name
}

func (m *RawMcp) Token() string {
	return m.token
}

func (m *RawMcp) Enabled() bool {
	return m.enabled
}

func (m *RawMcp) RequestsCount() int64 {
	return m.requestsCount
}

func (m *RawMcp) LastUsedAt() *time.Time {
	return m.lastUsedAt
}

func (m *RawMcp) CreatedAt() *time.Time {
	return m.createdAt
}

func (m *RawMcp) UpdatedAt() *time.Time {
	return m.updatedAt
}
