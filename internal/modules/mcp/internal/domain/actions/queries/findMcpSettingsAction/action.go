package findMcpSettingsAction

import (
	"regexp"
	"strings"
	"sync"

	"slogger/internal/config"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
)

var serverNamePattern = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

var once sync.Once
var instance *Action

type Action struct {
	serverName string
	appUrl     string
}

func Get() *Action {
	once.Do(func() {
		conf := config.Get().Mcp()

		instance = New(conf.ServerName(), conf.AppUrl())
	})

	return instance
}

func New(serverName string, appUrl string) *Action {
	return &Action{
		serverName: serverName,
		appUrl:     appUrl,
	}
}

func (a *Action) Handle() (*objects.McpSettings, errors.Error) {
	if !serverNamePattern.MatchString(a.serverName) {
		return nil, errors.ServerNameInvalid(a.serverName)
	}

	appUrl := strings.TrimRight(a.appUrl, "/")

	return objects.NewMcpSettings(a.serverName, appUrl+"/mcp"), nil
}
