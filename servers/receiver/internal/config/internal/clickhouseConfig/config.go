package clickhouseConfig

import (
	"os"
	"sync"
)

var once sync.Once
var instance Config

type Config interface {
	Url() string
	Database() string
	Username() string
	Password() string
	TableTraces() string
}

type clickhouse struct {
	url         string
	database    string
	username    string
	password    string
	tableTraces string
}

func Get() Config {
	once.Do(func() {
		tableTraces := os.Getenv("CLICKHOUSE_TABLE_TRACES")

		if tableTraces == "" {
			tableTraces = "traces"
		}

		instance = &clickhouse{
			url:         os.Getenv("CLICKHOUSE_URL"),
			database:    os.Getenv("CLICKHOUSE_DATABASE"),
			username:    os.Getenv("CLICKHOUSE_USERNAME"),
			password:    os.Getenv("CLICKHOUSE_PASSWORD"),
			tableTraces: tableTraces,
		}
	})

	return instance
}

func (c *clickhouse) Url() string {
	return c.url
}

func (c *clickhouse) Database() string {
	return c.database
}

func (c *clickhouse) Username() string {
	return c.username
}

func (c *clickhouse) Password() string {
	return c.password
}

func (c *clickhouse) TableTraces() string {
	return c.tableTraces
}
