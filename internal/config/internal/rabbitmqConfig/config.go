package rabbitmqConfig

import (
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
)

const (
	DefaultHost                  = "rabbitmq"
	DefaultPort                  = "5672"
	DefaultVHost                 = "/"
	DefaultQueuePrefix           = "go."
	DefaultPrefetch              = 10
	DefaultDefaultConcurrency    = 5
	DefaultTreeConcurrency       = 1
	DefaultCleanerConcurrency    = 1
	DefaultFailedJobsLogDir      = "storage/logs/failed-jobs"
	DefaultFailedJobsLogKeepDays = 14

	QueueDefault       = "default"
	QueueTraceTree     = "trace-tree"
	QueueTracesCleaner = "traces-clearing"
)

type QueueConfig struct {
	name        string
	concurrency int
}

func NewQueueConfig(name string, concurrency int) *QueueConfig {
	if concurrency <= 0 {
		concurrency = 1
	}

	return &QueueConfig{
		name:        name,
		concurrency: concurrency,
	}
}

func (q *QueueConfig) Name() string {
	return q.name
}

func (q *QueueConfig) Concurrency() int {
	return q.concurrency
}

type Config interface {
	Host() string
	Port() string
	User() string
	Password() string
	VHost() string
	AMQPURL() string
	QueuePrefix() string
	Prefetch() int
	Queues() []*QueueConfig
	QueueNames() []string
	PrefixedQueue(logicalName string) string
	FailedJobsLogDir() string
	FailedJobsLogKeepDays() int
}

type rabbitmqConfig struct {
	host                  string
	port                  string
	user                  string
	password              string
	vhost                 string
	queuePrefix           string
	prefetch              int
	queues                []*QueueConfig
	failedJobsLogDir      string
	failedJobsLogKeepDays int
}

var once sync.Once
var instance Config

func Get() Config {
	once.Do(func() {
		instance = LoadFromEnv()
	})

	return instance
}

func LoadFromEnv() Config {
	host := envOrDefault("RABBITMQ_HOST", DefaultHost)
	port := envOrDefault("RABBITMQ_PORT", DefaultPort)
	user := strings.TrimSpace(os.Getenv("RABBITMQ_USER"))
	password := os.Getenv("RABBITMQ_PASSWORD")
	vhost := envOrDefault("RABBITMQ_VHOST", DefaultVHost)
	prefix := os.Getenv("RABBITMQ_QUEUE_PREFIX")
	if _, ok := os.LookupEnv("RABBITMQ_QUEUE_PREFIX"); !ok {
		prefix = DefaultQueuePrefix
	}

	prefetch := positiveIntEnv("RABBITMQ_PREFETCH", DefaultPrefetch)
	defaultConcurrency := positiveIntEnv("RABBITMQ_DEFAULT_CONCURRENCY", DefaultDefaultConcurrency)
	treeConcurrency := positiveIntEnv("RABBITMQ_TRACE_TREE_CONCURRENCY", DefaultTreeConcurrency)
	cleanerConcurrency := positiveIntEnv("RABBITMQ_CLEANER_CONCURRENCY", DefaultCleanerConcurrency)
	failedJobsLogDir := envOrDefault("FAILED_JOBS_LOG_DIR", DefaultFailedJobsLogDir)
	failedJobsLogKeepDays := nonNegativeIntEnv("FAILED_JOBS_LOG_KEEP_DAYS", DefaultFailedJobsLogKeepDays)

	return New(
		host,
		port,
		user,
		password,
		vhost,
		prefix,
		prefetch,
		[]*QueueConfig{
			NewQueueConfig(QueueDefault, defaultConcurrency),
			NewQueueConfig(QueueTraceTree, treeConcurrency),
			NewQueueConfig(QueueTracesCleaner, cleanerConcurrency),
		},
		failedJobsLogDir,
		failedJobsLogKeepDays,
	)
}

func New(
	host string,
	port string,
	user string,
	password string,
	vhost string,
	queuePrefix string,
	prefetch int,
	queues []*QueueConfig,
	failedJobsLogDir string,
	failedJobsLogKeepDays int,
) Config {
	if host == "" {
		host = DefaultHost
	}
	if port == "" {
		port = DefaultPort
	}
	if vhost == "" {
		vhost = DefaultVHost
	}
	if prefetch <= 0 {
		prefetch = DefaultPrefetch
	}
	if failedJobsLogDir == "" {
		failedJobsLogDir = DefaultFailedJobsLogDir
	}
	if failedJobsLogKeepDays < 0 {
		failedJobsLogKeepDays = DefaultFailedJobsLogKeepDays
	}

	copied := make([]*QueueConfig, 0, len(queues))
	for _, q := range queues {
		if q != nil && q.name != "" {
			copied = append(copied, NewQueueConfig(q.name, q.concurrency))
		}
	}

	return &rabbitmqConfig{
		host:                  host,
		port:                  port,
		user:                  user,
		password:              password,
		vhost:                 vhost,
		queuePrefix:           queuePrefix,
		prefetch:              prefetch,
		queues:                copied,
		failedJobsLogDir:      failedJobsLogDir,
		failedJobsLogKeepDays: failedJobsLogKeepDays,
	}
}

func (c *rabbitmqConfig) Host() string               { return c.host }
func (c *rabbitmqConfig) Port() string               { return c.port }
func (c *rabbitmqConfig) User() string               { return c.user }
func (c *rabbitmqConfig) Password() string           { return c.password }
func (c *rabbitmqConfig) VHost() string              { return c.vhost }
func (c *rabbitmqConfig) QueuePrefix() string        { return c.queuePrefix }
func (c *rabbitmqConfig) Prefetch() int              { return c.prefetch }
func (c *rabbitmqConfig) FailedJobsLogDir() string   { return c.failedJobsLogDir }
func (c *rabbitmqConfig) FailedJobsLogKeepDays() int { return c.failedJobsLogKeepDays }

func (c *rabbitmqConfig) AMQPURL() string {
	u := &url.URL{
		Scheme: "amqp",
		Host:   net.JoinHostPort(c.host, c.port),
		Path:   "/" + strings.TrimPrefix(c.vhost, "/"),
	}

	if c.user != "" || c.password != "" {
		u.User = url.UserPassword(c.user, c.password)
	}

	return u.String()
}

func (c *rabbitmqConfig) Queues() []*QueueConfig {
	copied := make([]*QueueConfig, len(c.queues))
	copy(copied, c.queues)

	return copied
}

func (c *rabbitmqConfig) QueueNames() []string {
	names := make([]string, 0, len(c.queues))
	for _, q := range c.queues {
		names = append(names, q.name)
	}

	return names
}

func (c *rabbitmqConfig) PrefixedQueue(logicalName string) string {
	if c.queuePrefix == "" || strings.HasPrefix(logicalName, c.queuePrefix) {
		return logicalName
	}

	return c.queuePrefix + logicalName
}

func envOrDefault(key string, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}

	return fallback
}

func positiveIntEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}

func nonNegativeIntEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 0 {
		return fallback
	}

	return parsed
}
