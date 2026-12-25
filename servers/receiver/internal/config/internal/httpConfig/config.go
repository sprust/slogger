package httpConfig

import (
	"os"
	"sync"
)

var once sync.Once
var instance Config

type Config interface {
	Port() string
}

type httpConf struct {
	port string
}

const defaultHttpPort = "28095"

func Get() Config {
	once.Do(func() {
		port := os.Getenv("HTTP_PORT")

		if port == "" {
			port = defaultHttpPort
		}

		instance = &httpConf{
			port: port,
		}
	})

	return instance
}

func (c *httpConf) Port() string {
	return c.port
}
