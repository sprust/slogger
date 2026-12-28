package objects

import "time"

// RawSetting mirrors the columns of the `settings` table in migration order.
type RawSetting struct {
	id        int
	key       string
	value     string
	createdAt *time.Time
	updatedAt *time.Time
}

func NewRawSetting(
	id int,
	key string,
	value string,
	createdAt *time.Time,
	updatedAt *time.Time,
) *RawSetting {
	return &RawSetting{
		id:        id,
		key:       key,
		value:     value,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (s *RawSetting) Id() int {
	return s.id
}

func (s *RawSetting) Key() string {
	return s.key
}

func (s *RawSetting) Value() string {
	return s.value
}

func (s *RawSetting) CreatedAt() *time.Time {
	return s.createdAt
}

func (s *RawSetting) UpdatedAt() *time.Time {
	return s.updatedAt
}
