package rabbitmq

import (
	"context"
	"fmt"
	"strings"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"

	"slogger/internal/config"
)

var (
	once     sync.Once
	instance *Connection
)

type Connection struct {
	amqpURL     string
	queuePrefix string

	mu   sync.Mutex
	conn *amqp.Connection
}

func Get() *Connection {
	once.Do(func() {
		cfg := config.Get().Rabbitmq()
		instance = New(cfg.AMQPURL(), cfg.QueuePrefix())
	})

	return instance
}

func New(amqpURL string, queuePrefix string) *Connection {
	return &Connection{
		amqpURL:     amqpURL,
		queuePrefix: queuePrefix,
	}
}

func (c *Connection) PrefixedQueue(logicalName string) string {
	if c.queuePrefix == "" || strings.HasPrefix(logicalName, c.queuePrefix) {
		return logicalName
	}

	return c.queuePrefix + logicalName
}

func (c *Connection) RetryQueueName(logicalName string) string {
	return c.PrefixedQueue(logicalName) + ".retry"
}

func (c *Connection) DLQName(logicalName string) string {
	return c.PrefixedQueue(logicalName) + ".dlq"
}

func (c *Connection) Channel(ctx context.Context) (*amqp.Channel, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	conn, err := c.dial()
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		// Connection may have died concurrently; force a fresh dial once.
		c.resetConn(conn)

		conn, dialErr := c.dial()
		if dialErr != nil {
			return nil, fmt.Errorf("failed to open AMQP channel (%v) and reconnect: %w", err, dialErr)
		}

		ch, err = conn.Channel()
		if err != nil {
			return nil, fmt.Errorf("failed to open AMQP channel after reconnect: %w", err)
		}
	}

	return ch, nil
}

func (c *Connection) dial() (*amqp.Connection, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil && !c.conn.IsClosed() {
		return c.conn, nil
	}

	conn, err := amqp.Dial(c.amqpURL)
	if err != nil {
		return nil, fmt.Errorf("failed to dial RabbitMQ: %w", err)
	}

	c.conn = conn

	return c.conn, nil
}

func (c *Connection) resetConn(stale *amqp.Connection) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == stale {
		_ = c.conn.Close()
		c.conn = nil
	}
}

func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil
	}

	err := c.conn.Close()
	c.conn = nil

	return err
}
