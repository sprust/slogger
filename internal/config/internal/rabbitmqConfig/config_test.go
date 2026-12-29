package rabbitmqConfig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFromEnvDefaultsAndOverrides(t *testing.T) {
	t.Setenv("RABBITMQ_HOST", "")
	t.Setenv("RABBITMQ_PORT", "")
	t.Setenv("RABBITMQ_USER", "slogger")
	t.Setenv("RABBITMQ_PASSWORD", "p@ss/word")
	t.Setenv("RABBITMQ_VHOST", "/")
	t.Setenv("RABBITMQ_QUEUE_PREFIX", "go.")
	t.Setenv("RABBITMQ_PREFETCH", "invalid")
	t.Setenv("RABBITMQ_DEFAULT_CONCURRENCY", "7")
	t.Setenv("RABBITMQ_TRACE_TREE_CONCURRENCY", "2")
	t.Setenv("RABBITMQ_CLEANER_CONCURRENCY", "0")
	t.Setenv("FAILED_JOBS_LOG_DIR", "")
	t.Setenv("FAILED_JOBS_LOG_KEEP_DAYS", "30")

	cfg := LoadFromEnv()

	assert.Equal(t, DefaultHost, cfg.Host())
	assert.Equal(t, DefaultPort, cfg.Port())
	assert.Equal(t, DefaultPrefetch, cfg.Prefetch())
	assert.Equal(t, DefaultFailedJobsLogDir, cfg.FailedJobsLogDir())
	assert.Equal(t, 30, cfg.FailedJobsLogKeepDays())
	assert.Equal(t, "amqp://slogger:p%40ss%2Fword@rabbitmq:5672/", cfg.AMQPURL())
	assert.Equal(t, "go.default", cfg.PrefixedQueue("default"))
	assert.Equal(t, "go.default", cfg.PrefixedQueue("go.default"))

	queues := cfg.Queues()
	require.Len(t, queues, 3)
	assert.Equal(t, QueueDefault, queues[0].Name())
	assert.Equal(t, 7, queues[0].Concurrency())
	assert.Equal(t, QueueTraceTree, queues[1].Name())
	assert.Equal(t, 2, queues[1].Concurrency())
	assert.Equal(t, QueueTracesCleaner, queues[2].Name())
	assert.Equal(t, DefaultCleanerConcurrency, queues[2].Concurrency())
}

func TestEmptyPrefixAllowsUnprefixedQueues(t *testing.T) {
	t.Setenv("RABBITMQ_QUEUE_PREFIX", "")

	cfg := LoadFromEnv()
	assert.Equal(t, "", cfg.QueuePrefix())
	assert.Equal(t, "default", cfg.PrefixedQueue("default"))
}
