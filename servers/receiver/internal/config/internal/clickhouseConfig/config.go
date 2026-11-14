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
}

type clickhouse struct {
	url      string
	database string
	username string
	password string
}

func Get() Config {
	once.Do(func() {
		instance = &clickhouse{
			url:      os.Getenv("CLICKHOUSE_URL"),
			database: os.Getenv("CLICKHOUSE_DATABASE"),
			username: os.Getenv("CLICKHOUSE_USERNAME"),
			password: os.Getenv("CLICKHOUSE_PASSWORD"),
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
