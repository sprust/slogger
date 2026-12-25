package parameters

import "time"

type CreateUserTokenParams struct {
	userId    int
	token     string
	now       time.Time
	expiresAt time.Time
}

func NewCreateUserTokenParams(
	userId int,
	token string,
	now time.Time,
	expiresAt time.Time,
) *CreateUserTokenParams {
	return &CreateUserTokenParams{
		userId:    userId,
		token:     token,
		now:       now,
		expiresAt: expiresAt,
	}
}

func (p *CreateUserTokenParams) UserId() int {
	return p.userId
}

func (p *CreateUserTokenParams) Token() string {
	return p.token
}

func (p *CreateUserTokenParams) Now() time.Time {
	return p.now
}

func (p *CreateUserTokenParams) ExpiresAt() time.Time {
	return p.expiresAt
}
