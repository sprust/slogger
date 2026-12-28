package toolsConfig

import (
	"os"
	"sync"
)

var once sync.Once
var instance Config

type Config interface {
	RabbitmqAdminUrl() string
}

type tools struct {
	rabbitmqAdminUrl string
}

func Get() Config {
	once.Do(func() {
		instance = &tools{
			rabbitmqAdminUrl: os.Getenv("RABBITMQ_ADMIN_URL"),
		}
	})

	return instance
}

func (c *tools) RabbitmqAdminUrl() string {
	return c.rabbitmqAdminUrl
}
