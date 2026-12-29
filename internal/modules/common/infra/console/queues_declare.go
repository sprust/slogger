package commonConsole

import (
	"fmt"

	"github.com/spf13/cobra"

	"slogger/internal/platform/rabbitmq"
)

func (c *Commands) newQueuesDeclareCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "queues:declare",
		Short: "Declare RabbitMQ main, retry, and dead-letter queues for Go workers",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := rabbitmq.DeclareTopology(cmd.Context(), c.rabbitmqConn, c.queues); err != nil {
				return err
			}

			for _, logical := range c.queues {
				if _, err := fmt.Fprintf(
					cmd.OutOrStdout(),
					"declared: %s, %s, %s\n",
					c.rabbitmqConn.PrefixedQueue(logical),
					c.rabbitmqConn.RetryQueueName(logical),
					c.rabbitmqConn.DLQName(logical),
				); err != nil {
					return err
				}
			}

			return nil
		},
	}
}
