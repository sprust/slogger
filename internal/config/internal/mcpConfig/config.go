package mcpConfig

import (
	"os"
	"strings"
	"sync"
)

var once sync.Once
var instance Config

type Config interface {
	ServerName() string
	AppUrl() string
}

type mcp struct {
	serverName string
	appUrl     string
}

func Get() Config {
	once.Do(func() {
		serverName := strings.TrimSpace(os.Getenv("MCP_SERVER_NAME"))
		if serverName == "" {
			serverName = strings.TrimSpace(os.Getenv("APP_ENV"))
		}
		if serverName == "" {
			serverName = "local"
		}

		instance = &mcp{
			serverName: serverName,
			appUrl:     strings.TrimSpace(os.Getenv("APP_URL")),
		}
	})

	return instance
}

func (c *mcp) ServerName() string {
	return c.serverName
}

func (c *mcp) AppUrl() string {
	return c.appUrl
}
