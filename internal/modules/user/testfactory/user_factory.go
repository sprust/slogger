package testfactory

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"slogger/internal/modules/user/internal/parameters"
	"slogger/internal/modules/user/internal/repository/user_repository"
	"slogger/internal/modules/user/internal/repository/user_token_repository"
	"slogger/internal/platform/mysql"
	"slogger/internal/testkit"
)

type UserOpts struct {
	FirstName *string
	LastName  *string
	Email     *string
	Password  *string
}

type UserFactory struct {
	repo user_repository.UserRepository
}

func NewUserFactory(conn *mysql.Connection) *UserFactory {
	return &UserFactory{
		repo: user_repository.NewMysqlUserRepository(conn),
	}
}

func (f *UserFactory) Create(t *testing.T, opts UserOpts) int {
	t.Helper()

	firstName := testkit.Unique("user")
	if opts.FirstName != nil {
		firstName = *opts.FirstName
	}

	email := testkit.Unique("user") + "@example.test"
	if opts.Email != nil {
		email = *opts.Email
	}

	password := "$2y$04$testpasswordhashplaceholder0000000000000000000000000000"
	if opts.Password != nil {
		password = *opts.Password
	}

	id, err := f.repo.Create(
		context.Background(),
		parameters.NewCreateUserParams(
			firstName,
			opts.LastName,
			email,
			password,
		),
	)
	require.NoError(t, err)

	return id
}

type UserTokenOpts struct {
	UserId    *int
	Token     *string
	Now       *time.Time
	ExpiresAt *time.Time
}

type UserTokenFactory struct {
	repo        user_token_repository.UserTokenRepository
	userFactory *UserFactory
}

func NewUserTokenFactory(conn *mysql.Connection) *UserTokenFactory {
	return &UserTokenFactory{
		repo:        user_token_repository.NewMysqlUserTokenRepository(conn),
		userFactory: NewUserFactory(conn),
	}
}

// Create inserts a user token and returns the raw bearer token string (matching PHP UserTokenFactory).
func (f *UserTokenFactory) Create(t *testing.T, opts UserTokenOpts) string {
	t.Helper()

	userId := 0
	if opts.UserId != nil {
		userId = *opts.UserId
	} else {
		userId = f.userFactory.Create(t, UserOpts{})
	}

	token := testkit.Unique("session-token")
	if opts.Token != nil {
		token = *opts.Token
	}

	now := time.Now().UTC()
	if opts.Now != nil {
		now = opts.Now.UTC()
	}

	expiresAt := now.Add(5 * 24 * time.Hour)
	if opts.ExpiresAt != nil {
		expiresAt = opts.ExpiresAt.UTC()
	}

	_, err := f.repo.Create(
		context.Background(),
		parameters.NewCreateUserTokenParams(
			userId,
			token,
			now,
			expiresAt,
		),
	)
	require.NoError(t, err)

	return token
}
