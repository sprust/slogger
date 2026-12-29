package rabbitmq

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// DeclareTopology idempotently declares main, retry (DLX -> main), and dead-letter durable queues
// for every logical queue name.
func DeclareTopology(ctx context.Context, conn *Connection, logicalQueues []string) error {
	ch, err := conn.Channel(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = ch.Close()
	}()

	for _, logicalName := range logicalQueues {
		if logicalName == "" {
			continue
		}

		mainQueue := conn.PrefixedQueue(logicalName)
		retryQueue := conn.RetryQueueName(logicalName)
		dlqQueue := conn.DLQName(logicalName)

		if _, err := ch.QueueDeclare(
			mainQueue,
			true,  // durable
			false, // autoDelete
			false, // exclusive
			false, // noWait
			nil,
		); err != nil {
			return fmt.Errorf("failed to declare queue %q: %w", mainQueue, err)
		}

		if _, err := ch.QueueDeclare(
			retryQueue,
			true,
			false,
			false,
			false,
			amqp.Table{
				"x-dead-letter-exchange":    "",
				"x-dead-letter-routing-key": mainQueue,
			},
		); err != nil {
			return fmt.Errorf("failed to declare retry queue %q: %w", retryQueue, err)
		}

		if _, err := ch.QueueDeclare(
			dlqQueue,
			true,
			false,
			false,
			false,
			nil,
		); err != nil {
			return fmt.Errorf("failed to declare dlq %q: %w", dlqQueue, err)
		}
	}

	return nil
}
