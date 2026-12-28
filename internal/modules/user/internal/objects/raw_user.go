package objects

import "time"

// RawUser mirrors the columns of the `users` table in migration order.
type RawUser struct {
	id              int
	firstName       string
	lastName        *string
	email           string
	emailVerifiedAt *time.Time
	password        string
	createdAt       *time.Time
	updatedAt       *time.Time
}

func NewRawUser(
	id int,
	firstName string,
	lastName *string,
	email string,
	emailVerifiedAt *time.Time,
	password string,
	createdAt *time.Time,
	updatedAt *time.Time,
) *RawUser {
	return &RawUser{
		id:              id,
		firstName:       firstName,
		lastName:        lastName,
		email:           email,
		emailVerifiedAt: emailVerifiedAt,
		password:        password,
		createdAt:       createdAt,
		updatedAt:       updatedAt,
	}
}

func (u *RawUser) Id() int {
	return u.id
}

func (u *RawUser) FirstName() string {
	return u.firstName
}

func (u *RawUser) LastName() *string {
	return u.lastName
}

func (u *RawUser) Email() string {
	return u.email
}

func (u *RawUser) EmailVerifiedAt() *time.Time {
	return u.emailVerifiedAt
}

func (u *RawUser) Password() string {
	return u.password
}

func (u *RawUser) CreatedAt() *time.Time {
	return u.createdAt
}

func (u *RawUser) UpdatedAt() *time.Time {
	return u.updatedAt
}
