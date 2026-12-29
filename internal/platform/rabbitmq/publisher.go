package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"slogger/pkg/foundation/dispatcher"
)

var ErrPublishNacked = errors.New("RabbitMQ broker nacked published message")

// Publisher publishes job envelopes to RabbitMQ using Publisher Confirms.
type Publisher struct {
	conn *Connection

	mu       sync.Mutex
	ch       *amqp.Channel
	confirms <-chan amqp.Confirmation
}

func NewPublisher(conn *Connection) *Publisher {
	return &Publisher{
		conn: conn,
	}
}

func (p *Publisher) Publish(ctx context.Context, req *dispatcher.PublishRequest) error {
	if req == nil {
		return fmt.Errorf("publish request is nil")
	}

	env := NewEnvelopeFromPublishRequest(req)

	return p.publishEnvelope(ctx, env, req.Delay())
}

func (p *Publisher) PublishRetry(ctx context.Context, env *Envelope, delay time.Duration) error {
	if env == nil {
		return fmt.Errorf("retry envelope is nil")
	}

	return p.publishEnvelope(ctx, env, delay)
}

func (p *Publisher) PublishDLQ(
	ctx context.Context,
	logicalQueue string,
	env *Envelope,
	rawBody []byte,
	reason string,
) error {
	body := rawBody
	jobName := ""
	messageId := ""
	attempt := 0

	if env != nil {
		encoded, err := json.Marshal(env)
		if err == nil {
			body = encoded
		}
		jobName = env.Name
		messageId = env.Id
		attempt = env.Attempt
	}

	msg := amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		MessageId:    messageId,
		Type:         jobName,
		Timestamp:    time.Now().UTC(),
		Headers: amqp.Table{
			"x-error":    reason,
			"x-job-name": jobName,
			"x-attempts": int32(attempt),
		},
		Body: body,
	}

	return p.publishConfirmed(ctx, p.conn.DLQName(logicalQueue), msg)
}

func (p *Publisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.ch == nil {
		return nil
	}

	err := p.ch.Close()
	p.ch = nil
	p.confirms = nil

	return err
}

func (p *Publisher) publishEnvelope(ctx context.Context, env *Envelope, delay time.Duration) error {
	body, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("failed to marshal job envelope %q: %w", env.Name, err)
	}

	routingKey := p.conn.PrefixedQueue(env.Queue)
	expiration := ""

	if delay > 0 {
		routingKey = p.conn.RetryQueueName(env.Queue)
		delayMs := delay.Milliseconds()
		if delayMs <= 0 {
			delayMs = 1
		}
		expiration = strconv.FormatInt(delayMs, 10)
	}

	msg := amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		MessageId:    env.Id,
		Type:         env.Name,
		Timestamp:    time.Now().UTC(),
		Expiration:   expiration,
		Body:         body,
	}

	return p.publishConfirmed(ctx, routingKey, msg)
}

func (p *Publisher) publishConfirmed(ctx context.Context, routingKey string, msg amqp.Publishing) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if err := p.ensureChannel(ctx); err != nil {
		return err
	}

	if err := p.ch.PublishWithContext(ctx, "", routingKey, false, false, msg); err != nil {
		// Stale idle channel: reset once and reopen before surfacing error.
		p.resetChannelLocked()

		if reopenErr := p.ensureChannel(ctx); reopenErr != nil {
			return fmt.Errorf("failed to publish to %q (%v) and reopen channel: %w", routingKey, err, reopenErr)
		}

		if retryErr := p.ch.PublishWithContext(ctx, "", routingKey, false, false, msg); retryErr != nil {
			p.resetChannelLocked()

			return fmt.Errorf("failed to publish to %q: %w", routingKey, retryErr)
		}
	}

	select {
	case confirm, ok := <-p.confirms:
		if !ok {
			p.resetChannelLocked()

			return fmt.Errorf("RabbitMQ confirm channel closed while publishing to %q", routingKey)
		}

		if !confirm.Ack {
			return fmt.Errorf("%w (queue=%s)", ErrPublishNacked, routingKey)
		}

		return nil
	case <-ctx.Done():
		p.resetChannelLocked()

		return ctx.Err()
	}
}

func (p *Publisher) ensureChannel(ctx context.Context) error {
	if p.ch != nil && !p.ch.IsClosed() && p.confirms != nil {
		return nil
	}

	ch, err := p.conn.Channel(ctx)
	if err != nil {
		return err
	}

	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()

		return fmt.Errorf("failed to enable AMQP publisher confirms: %w", err)
	}

	p.ch = ch
	p.confirms = ch.NotifyPublish(make(chan amqp.Confirmation, 1))

	return nil
}

func (p *Publisher) resetChannelLocked() {
	if p.ch != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	p.confirms = nil
}
