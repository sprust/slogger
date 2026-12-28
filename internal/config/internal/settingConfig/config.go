package settingConfig

import (
	"os"
	"strconv"
	"sync"
)

const (
	defaultTracesLifetimeHours = 72
	defaultLogsNginxKeepDays   = 14
)

var once sync.Once
var instance Config

type Config interface {
	TracesLifetimeHours() int
	LogsNginxKeepDays() int
}

type setting struct {
	tracesLifetimeHours int
	logsNginxKeepDays   int
}

func Get() Config {
	once.Do(func() {
		instance = &setting{
			tracesLifetimeHours: parsePositiveInt(os.Getenv("TRACES_LIFETIME_HOURS"), defaultTracesLifetimeHours),
			logsNginxKeepDays:   parsePositiveInt(os.Getenv("LOGS_NGINX_KEEP_DAYS"), defaultLogsNginxKeepDays),
		}
	})

	return instance
}

func (c *setting) TracesLifetimeHours() int {
	return c.tracesLifetimeHours
}

func (c *setting) LogsNginxKeepDays() int {
	return c.logsNginxKeepDays
}

func parsePositiveInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)

	if err != nil || value <= 0 {
		return fallback
	}

	return value
}
