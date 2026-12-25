package objects

import "time"

// RawUserToken mirrors the columns of the `user_tokens` table in migration order.
type RawUserToken struct {
	id         int
	userId     int
	tokenHash  string
	createdAt  time.Time
	lastUsedAt time.Time
	expiresAt  time.Time
}

func NewRawUserToken(
	id int,
	userId int,
	tokenHash string,
	createdAt time.Time,
	lastUsedAt time.Time,
	expiresAt time.Time,
) *RawUserToken {
	return &RawUserToken{
		id:         id,
		userId:     userId,
		tokenHash:  tokenHash,
		createdAt:  createdAt,
		lastUsedAt: lastUsedAt,
		expiresAt:  expiresAt,
	}
}

func (t *RawUserToken) Id() int {
	return t.id
}

func (t *RawUserToken) UserId() int {
	return t.userId
}

func (t *RawUserToken) TokenHash() string {
	return t.tokenHash
}

func (t *RawUserToken) CreatedAt() time.Time {
	return t.createdAt
}

func (t *RawUserToken) LastUsedAt() time.Time {
	return t.lastUsedAt
}

func (t *RawUserToken) ExpiresAt() time.Time {
	return t.expiresAt
}
