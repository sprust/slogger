//go:build integration

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/internal/config"
	commonConsole "slogger/internal/modules/common/infra/console"
	serviceConsole "slogger/internal/modules/service/infra/console"
	userConsole "slogger/internal/modules/user/infra/console"
	userTestFactory "slogger/internal/modules/user/testfactory"
	"slogger/internal/testkit"
)

func executeCommand(
	t *testing.T,
	env *testkit.Env,
	stdin string,
	args ...string,
) (string, error) {
	t.Helper()

	root := newRootCommand(
		commonConsole.NewCommands(env.Rabbitmq(), config.LoadRabbitmqFromEnv().QueueNames()),
		serviceConsole.NewWithConnection(env.Mysql()),
		userConsole.NewWithConnection(env.Mysql()),
	)

	var out bytes.Buffer
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)

	err := root.ExecuteContext(context.Background())

	return out.String(), err
}

func TestServiceCreateCommand(t *testing.T) {
	env := testkit.New(t)

	t.Run("creates service via flags and prints id and token", func(t *testing.T) {
		name := "CLI Service " + testkit.Unique("svc")
		out, err := executeCommand(t, env, "", "service:create", "--name", name)
		require.NoError(t, err)
		assert.Contains(t, out, "id")
		assert.Contains(t, out, "token")

		// Duplicate name returns domain error.
		_, dupErr := executeCommand(t, env, "", "service:create", "--name", name)
		require.Error(t, dupErr)
		assert.Contains(t, dupErr.Error(), "already exists")
	})

	t.Run("creates service interactively from stdin", func(t *testing.T) {
		name := "Interactive Service " + testkit.Unique("isvc")
		out, err := executeCommand(t, env, name+"\n", "service:create")
		require.NoError(t, err)
		assert.Contains(t, out, "Name *:")
		assert.Contains(t, out, "token")
	})

	t.Run("rejects empty name", func(t *testing.T) {
		_, err := executeCommand(t, env, "\n", "service:create")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Name * is required")
	})
}

func TestUserCreateCommand(t *testing.T) {
	env := testkit.New(t)

	t.Run("creates user via flags and rejects duplicate email", func(t *testing.T) {
		email := "cli-" + testkit.Unique("u") + "@example.test"
		out, err := executeCommand(
			t,
			env,
			"",
			"user:create",
			"--first-name", "Ann",
			"--last-name", "Smith",
			"--email", email,
			"--password", "secret12",
		)
		require.NoError(t, err)
		assert.Contains(t, out, "id")
		assert.Contains(t, out, email)

		_, dupErr := executeCommand(
			t,
			env,
			"",
			"user:create",
			"--first-name", "Ann",
			"--last-name", "",
			"--email", email,
			"--password", "secret12",
		)
		require.Error(t, dupErr)
		assert.Contains(t, dupErr.Error(), "already exists")
	})

	t.Run("creates user interactively from stdin", func(t *testing.T) {
		email := "interactive-" + testkit.Unique("iu") + "@example.test"
		stdin := strings.Join([]string{
			"Bob",
			"",
			email,
			"pass1234",
		}, "\n") + "\n"

		out, err := executeCommand(t, env, stdin, "user:create")
		require.NoError(t, err)
		assert.Contains(t, out, "First name *:")
		assert.Contains(t, out, email)
	})

	t.Run("rejects invalid email and short password", func(t *testing.T) {
		_, badEmailErr := executeCommand(
			t,
			env,
			"",
			"user:create",
			"--first-name", "Ann",
			"--last-name", "",
			"--email", "not-an-email",
			"--password", "secret12",
		)
		require.Error(t, badEmailErr)

		_, shortPassErr := executeCommand(
			t,
			env,
			"",
			"user:create",
			"--first-name", "Ann",
			"--last-name", "",
			"--email", "ok-"+testkit.Unique("p")+"@example.test",
			"--password", "short",
		)
		require.Error(t, shortPassErr)
	})
}

func TestUserTokensClearCommand(t *testing.T) {
	env := testkit.New(t)
	tokenFactory := userTestFactory.NewUserTokenFactory(env.Mysql())

	// Create two expired tokens and one active token.
	expiredAt := time.Now().UTC().Add(-time.Hour)
	createdAt := time.Now().UTC().Add(-10 * 24 * time.Hour)

	tokenFactory.Create(t, userTestFactory.UserTokenOpts{
		Now:       &createdAt,
		ExpiresAt: &expiredAt,
	})
	tokenFactory.Create(t, userTestFactory.UserTokenOpts{
		Now:       &createdAt,
		ExpiresAt: &expiredAt,
	})

	activeExpiresAt := time.Now().UTC().Add(48 * time.Hour)
	tokenFactory.Create(t, userTestFactory.UserTokenOpts{
		ExpiresAt: &activeExpiresAt,
	})

	out, err := executeCommand(t, env, "", "user:tokens:clear")
	require.NoError(t, err)
	assert.Contains(t, out, "expired sessions deleted")

	// Second run finds zero expired tokens left; active token remains intact.
	secondOut, err := executeCommand(t, env, "", "user:tokens:clear")
	require.NoError(t, err)
	assert.Equal(t, "0 expired sessions deleted\n", secondOut)

	db, err := env.Mysql().DB(context.Background())
	require.NoError(t, err)

	var activeCount int
	err = db.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM user_tokens WHERE expires_at > UTC_TIMESTAMP()",
	).Scan(&activeCount)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, activeCount, 1)
}

func TestQueuesDeclareCommand(t *testing.T) {
	env := testkit.New(t)

	out, err := executeCommand(t, env, "", "queues:declare")
	require.NoError(t, err)
	assert.Contains(t, out, "declared: go.default, go.default.retry, go.default.dlq")
	assert.Contains(t, out, "declared: go.trace-tree, go.trace-tree.retry, go.trace-tree.dlq")
	assert.Contains(t, out, "declared: go.traces-clearing, go.traces-clearing.retry, go.traces-clearing.dlq")
}
