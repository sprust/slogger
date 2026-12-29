package config

import (
	"slogger/internal/config/internal/clickhouseConfig"
	"slogger/internal/config/internal/httpConfig"
	"slogger/internal/config/internal/mcpConfig"
	"slogger/internal/config/internal/mongodbConfig"
	"slogger/internal/config/internal/mysqlConfig"
	"slogger/internal/config/internal/rabbitmqConfig"
	"slogger/internal/config/internal/receiverConfig"
	"slogger/internal/config/internal/settingConfig"
	"slogger/internal/config/internal/toolsConfig"
	"sync"
)

var once sync.Once
var instance Config

type RabbitmqConfig = rabbitmqConfig.Config

func LoadRabbitmqFromEnv() RabbitmqConfig {
	return rabbitmqConfig.LoadFromEnv()
}

type Config interface {
	Receiver() receiverConfig.Config
	Http() httpConfig.Config
	Tools() toolsConfig.Config
	Setting() settingConfig.Config
	Mcp() mcpConfig.Config
	Mongodb() mongodbConfig.Config
	Mysql() mysqlConfig.Config
	Clickhouse() clickhouseConfig.Config
	Rabbitmq() rabbitmqConfig.Config
}

type config struct {
	receiver   receiverConfig.Config
	http       httpConfig.Config
	tools      toolsConfig.Config
	setting    settingConfig.Config
	mcp        mcpConfig.Config
	mongodb    mongodbConfig.Config
	mysql      mysqlConfig.Config
	clickhouse clickhouseConfig.Config
	rabbitmq   rabbitmqConfig.Config
}

func Get() Config {
	once.Do(func() {
		instance = &config{
			receiver:   receiverConfig.Get(),
			http:       httpConfig.Get(),
			tools:      toolsConfig.Get(),
			setting:    settingConfig.Get(),
			mcp:        mcpConfig.Get(),
			mongodb:    mongodbConfig.Get(),
			mysql:      mysqlConfig.Get(),
			clickhouse: clickhouseConfig.Get(),
			rabbitmq:   rabbitmqConfig.Get(),
		}
	})

	return instance
}

func (c *config) Receiver() receiverConfig.Config {
	return c.receiver
}

func (c *config) Http() httpConfig.Config {
	return c.http
}

func (c *config) Tools() toolsConfig.Config {
	return c.tools
}

func (c *config) Setting() settingConfig.Config {
	return c.setting
}

func (c *config) Mcp() mcpConfig.Config {
	return c.mcp
}

func (c *config) Mysql() mysqlConfig.Config {
	return c.mysql
}

func (c *config) Clickhouse() clickhouseConfig.Config {
	return c.clickhouse
}

func (c *config) Mongodb() mongodbConfig.Config {
	return c.mongodb
}

func (c *config) Rabbitmq() rabbitmqConfig.Config {
	return c.rabbitmq
}
