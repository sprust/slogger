package commonConsole

import (
	"sync"

	"github.com/spf13/cobra"

	"slogger/internal/config"
	"slogger/internal/platform/rabbitmq"
)

var (
	once     sync.Once
	instance *Commands
)

type Commands struct {
	rabbitmqConn *rabbitmq.Connection
	queues       []string
}

func Init() *Commands {
	once.Do(func() {
		instance = NewCommands(
			rabbitmq.Get(),
			config.Get().Rabbitmq().QueueNames(),
		)
	})

	return instance
}

func NewCommands(conn *rabbitmq.Connection, queues []string) *Commands {
	copied := make([]string, len(queues))
	copy(copied, queues)

	return &Commands{
		rabbitmqConn: conn,
		queues:       copied,
	}
}

func (c *Commands) Register(root *cobra.Command) {
	root.AddCommand(
		c.newQueuesDeclareCommand(),
	)
}
