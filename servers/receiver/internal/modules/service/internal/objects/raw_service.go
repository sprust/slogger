package objects

import "time"

// RawService mirrors the columns of the `services` table in migration order.
type RawService struct {
	id        int
	name      string
	uniqueKey string
	apiToken  string
	position  int
	createdAt *time.Time
	updatedAt *time.Time
}

func NewRawService(
	id int,
	name string,
	uniqueKey string,
	apiToken string,
	position int,
	createdAt *time.Time,
	updatedAt *time.Time,
) *RawService {
	return &RawService{
		id:        id,
		name:      name,
		uniqueKey: uniqueKey,
		apiToken:  apiToken,
		position:  position,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (s *RawService) Id() int {
	return s.id
}

func (s *RawService) Name() string {
	return s.name
}

func (s *RawService) UniqueKey() string {
	return s.uniqueKey
}

func (s *RawService) ApiToken() string {
	return s.apiToken
}

func (s *RawService) Position() int {
	return s.position
}

func (s *RawService) CreatedAt() *time.Time {
	return s.createdAt
}

func (s *RawService) UpdatedAt() *time.Time {
	return s.updatedAt
}
