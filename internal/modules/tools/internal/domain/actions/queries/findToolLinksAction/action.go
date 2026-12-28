package findToolLinksAction

import (
	"sync"

	"slogger/internal/config"
	"slogger/internal/modules/tools/internal/objects"
)

var once sync.Once
var instance *Action

type Action struct {
	rabbitmqAdminUrl string
}

func Get() *Action {
	once.Do(func() {
		instance = New(config.Get().Tools().RabbitmqAdminUrl())
	})

	return instance
}

func New(rabbitmqAdminUrl string) *Action {
	return &Action{
		rabbitmqAdminUrl: rabbitmqAdminUrl,
	}
}

func (a *Action) Handle() []*objects.ToolLink {
	return []*objects.ToolLink{
		objects.NewToolLink("RabbitMQ", a.rabbitmqAdminUrl),
	}
}
