package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"slogger/pkg/foundation/dispatcher"
)

const (
	initialReconnectBackoff   = time.Second
	maxReconnectBackoff       = 30 * time.Second
	settleTimeout             = 5 * time.Second
	defaultFutureVersionDelay = 5 * time.Second
)

type QueueConsumerConfig struct {
	logicalName string
	concurrency int
	prefetch    int
}

func NewQueueConsumerConfig(logicalName string, concurrency int, prefetch int) *QueueConsumerConfig {
	if concurrency <= 0 {
		concurrency = 1
	}

	if prefetch <= 0 {
		prefetch = concurrency
	}

	return &QueueConsumerConfig{
		logicalName: logicalName,
		concurrency: concurrency,
		prefetch:    prefetch,
	}
}

func (q *QueueConsumerConfig) LogicalName() string { return q.logicalName }
func (q *QueueConsumerConfig) Concurrency() int    { return q.concurrency }
func (q *QueueConsumerConfig) Prefetch() int       { return q.prefetch }

type ConsumerOption func(*Consumer)

// WithFailedJobsLogger configures a dedicated logger (e.g. daily rotating failed-jobs file)
// where failed jobs are written with their full JSON payload.
func WithFailedJobsLogger(logger *slog.Logger) ConsumerOption {
	return func(c *Consumer) {
		if logger != nil {
			c.failedJobsLogger = logger
		}
	}
}

// Consumer runs a pool of AMQP queue consumers with QoS prefetch, reconnect backoff,
// panic recovery, per-job timeouts, retry/DLQ routing, and graceful shutdown.
type Consumer struct {
	conn             *Connection
	publisher        *Publisher
	registry         *dispatcher.JobRegistry
	queues           []*QueueConsumerConfig
	failedJobsLogger *slog.Logger
}

func NewConsumer(
	conn *Connection,
	publisher *Publisher,
	registry *dispatcher.JobRegistry,
	queues []*QueueConsumerConfig,
	opts ...ConsumerOption,
) *Consumer {
	copied := make([]*QueueConsumerConfig, 0, len(queues))
	for _, q := range queues {
		if q != nil && q.logicalName != "" {
			copied = append(copied, q)
		}
	}

	c := &Consumer{
		conn:      conn,
		publisher: publisher,
		registry:  registry,
		queues:    copied,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	return c
}

func (c *Consumer) Run(ctx context.Context) error {
	if len(c.queues) == 0 {
		slog.Info("RabbitMQ consumer started with no configured queues; waiting for shutdown")
		<-ctx.Done()

		return nil
	}

	var wg sync.WaitGroup

	for _, queueCfg := range c.queues {
		wg.Add(1)
		go func(q *QueueConsumerConfig) {
			defer wg.Done()
			c.runQueueSupervisor(ctx, q)
		}(queueCfg)
	}

	wg.Wait()
	slog.Info("RabbitMQ consumer stopped cleanly")

	return nil
}

func (c *Consumer) runQueueSupervisor(ctx context.Context, queueCfg *QueueConsumerConfig) {
	backoff := initialReconnectBackoff

	for {
		if ctx.Err() != nil {
			return
		}

		started := time.Now()
		err := c.consumeQueue(ctx, queueCfg)
		if ctx.Err() != nil {
			return
		}

		if time.Since(started) > 10*time.Second {
			backoff = initialReconnectBackoff
		}

		slog.Warn(
			"RabbitMQ consumer disconnected; reconnecting",
			"queue", c.conn.PrefixedQueue(queueCfg.logicalName),
			"backoff", backoff.String(),
			"error", err,
		)

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()

			return
		case <-timer.C:
		}

		backoff *= 2
		if backoff > maxReconnectBackoff {
			backoff = maxReconnectBackoff
		}
	}
}

func (c *Consumer) consumeQueue(ctx context.Context, queueCfg *QueueConsumerConfig) error {
	ch, err := c.conn.Channel(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = ch.Close()
	}()

	if err := ch.Qos(queueCfg.prefetch, 0, false); err != nil {
		return fmt.Errorf("failed to set QoS prefetch=%d: %w", queueCfg.prefetch, err)
	}

	amqpQueue := c.conn.PrefixedQueue(queueCfg.logicalName)
	consumerTag := fmt.Sprintf("slogger-%s-%s", amqpQueue, generateEnvelopeId()[:8])

	deliveries, err := ch.Consume(
		amqpQueue,
		consumerTag,
		false, // autoAck
		false, // exclusive
		false, // noLocal
		false, // noWait
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming %q: %w", amqpQueue, err)
	}

	slog.Info(
		"RabbitMQ queue consumer started",
		"queue", amqpQueue,
		"concurrency", queueCfg.concurrency,
		"prefetch", queueCfg.prefetch,
	)

	var cancelOnce sync.Once
	cancelConsumer := func() {
		cancelOnce.Do(func() {
			if cancelErr := ch.Cancel(consumerTag, false); cancelErr != nil {
				slog.Warn("failed to cancel AMQP consumer tag", "queue", amqpQueue, "error", cancelErr)
			}
		})
	}

	stopDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			cancelConsumer()
		case <-stopDone:
		}
	}()

	// Guard Ack/Nack calls on the shared consumer channel because amqp.Channel is not safe
	// for concurrent ack/nack writes from multiple worker goroutines.
	var ackMu sync.Mutex
	var workers sync.WaitGroup

	for range queueCfg.concurrency {
		workers.Add(1)
		go func() {
			defer workers.Done()

			for delivery := range deliveries {
				c.handleDelivery(ctx, queueCfg.logicalName, delivery, &ackMu)
			}
		}()
	}

	workers.Wait()
	close(stopDone)

	if ctx.Err() != nil {
		return nil
	}

	return fmt.Errorf("deliveries channel closed for queue %q", amqpQueue)
}

func (c *Consumer) handleDelivery(
	ctx context.Context,
	logicalQueue string,
	d amqp.Delivery,
	ackMu *sync.Mutex,
) {
	ack := func() {
		ackMu.Lock()
		defer ackMu.Unlock()
		if err := d.Ack(false); err != nil {
			slog.Error("failed to ack AMQP message", "queue", logicalQueue, "error", err)
		}
	}

	requeue := func() {
		ackMu.Lock()
		defer ackMu.Unlock()
		if err := d.Nack(false, true); err != nil {
			slog.Error("failed to nack(requeue) AMQP message", "queue", logicalQueue, "error", err)
		}
	}

	settleCtx, cancelSettle := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancelSettle()

	var env Envelope
	if err := json.Unmarshal(d.Body, &env); err != nil || env.Name == "" {
		reason := "invalid job envelope JSON"
		if err != nil {
			reason = fmt.Sprintf("invalid job envelope JSON: %v", err)
		}

		c.logFailedJob(logicalQueue, nil, d.Body, 0, reason)

		if dlqErr := c.publisher.PublishDLQ(settleCtx, logicalQueue, nil, d.Body, reason); dlqErr != nil {
			slog.Error("failed to publish malformed message to DLQ; requeuing", "queue", logicalQueue, "error", dlqErr)
			requeue()

			return
		}

		ack()

		return
	}

	if env.Queue == "" {
		env.Queue = logicalQueue
	}
	if env.Version <= 0 {
		env.Version = dispatcher.DefaultJobVersion
	}
	if env.Attempt <= 0 {
		env.Attempt = 1
	}

	def, ok := c.registry.LookupVersion(env.Name, env.Version)
	if !ok || def.Handler() == nil {
		// Rolling deploy protection: if a known job arrives with a newer payload version than
		// this worker knows, delay-retry it so a newly rolled-out worker can pick it up.
		if maxVer, exists := c.registry.MaxVersion(env.Name); exists && env.Version > maxVer {
			maxAttempts := env.MaxAttempts
			if maxAttempts <= 0 {
				maxAttempts = dispatcher.DefaultMaxAttempts
			}

			if env.Attempt < maxAttempts {
				delay := env.NextRetryDelay()
				if delay <= 0 {
					delay = defaultFutureVersionDelay
				}

				nextEnv := env.NextAttempt()
				slog.Warn(
					"job payload version is newer than worker supports; deferring for rolling deploy",
					"job", env.Name,
					"version", env.Version,
					"worker_max_version", maxVer,
					"queue", logicalQueue,
					"job_id", env.Id,
					"attempt", env.Attempt,
					"next_attempt", nextEnv.Attempt,
					"max_attempts", maxAttempts,
					"delay_ms", delay.Milliseconds(),
					"outcome", "retry_future_version",
				)

				if retryErr := c.publisher.PublishRetry(settleCtx, nextEnv, delay); retryErr != nil {
					slog.Error("failed to defer newer-version job; requeuing", "job", env.Name, "job_id", env.Id, "error", retryErr)
					requeue()

					return
				}

				ack()

				return
			}
		}

		reason := fmt.Sprintf("unregistered job handler: %s (v%d)", env.Name, env.Version)
		c.logFailedJob(logicalQueue, &env, d.Body, 0, reason)

		if dlqErr := c.publisher.PublishDLQ(settleCtx, logicalQueue, &env, d.Body, reason); dlqErr != nil {
			slog.Error("failed to publish unknown job to DLQ; requeuing", "job", env.Name, "version", env.Version, "error", dlqErr)
			requeue()

			return
		}

		ack()

		return
	}

	if env.MaxAttempts <= 0 {
		env.MaxAttempts = def.MaxAttempts()
	}

	started := time.Now()
	err := runHandlerSafely(ctx, def, env.Payload)
	durationMs := time.Since(started).Milliseconds()

	if err == nil {
		slog.Info(
			"job processed",
			"job", env.Name,
			"version", env.Version,
			"queue", logicalQueue,
			"job_id", env.Id,
			"attempt", env.Attempt,
			"duration_ms", durationMs,
			"outcome", "ok",
		)
		ack()

		return
	}

	decision := def.ClassifyError(err)
	permanent := (decision != nil && decision.IsPermanent()) || env.Attempt >= env.MaxAttempts

	if permanent {
		c.logFailedJob(logicalQueue, &env, d.Body, durationMs, err.Error())

		if dlqErr := c.publisher.PublishDLQ(settleCtx, logicalQueue, &env, d.Body, err.Error()); dlqErr != nil {
			slog.Error("failed to publish failed job to DLQ; requeuing", "job", env.Name, "job_id", env.Id, "error", dlqErr)
			requeue()

			return
		}

		ack()

		return
	}

	delay := env.NextRetryDelay()
	if delay == 0 && len(env.BackoffMillis) == 0 {
		delay = def.RetryDelay(env.Attempt)
	}
	if decision != nil && decision.RetryAfter() > 0 {
		delay = decision.RetryAfter()
	}

	nextEnv := env.NextAttempt()
	slog.Warn(
		"job failed; scheduling retry",
		"job", env.Name,
		"version", env.Version,
		"queue", logicalQueue,
		"job_id", env.Id,
		"attempt", env.Attempt,
		"next_attempt", nextEnv.Attempt,
		"max_attempts", env.MaxAttempts,
		"delay_ms", delay.Milliseconds(),
		"duration_ms", durationMs,
		"outcome", "retry",
		"error", err,
	)

	if retryErr := c.publisher.PublishRetry(settleCtx, nextEnv, delay); retryErr != nil {
		slog.Error("failed to publish retry message; requeuing", "job", env.Name, "job_id", env.Id, "error", retryErr)
		requeue()

		return
	}

	ack()
}

func (c *Consumer) logFailedJob(
	logicalQueue string,
	env *Envelope,
	rawBody []byte,
	durationMs int64,
	reason string,
) {
	dlq := c.conn.DLQName(logicalQueue)
	targetLogger := c.failedJobsLogger
	if targetLogger == nil {
		targetLogger = slog.Default()
	}

	if env == nil {
		targetLogger.Error(
			"failed_job",
			"queue", logicalQueue,
			"dlq", dlq,
			"reason", reason,
			"payload", string(rawBody),
		)

		if c.failedJobsLogger != nil {
			slog.Error(
				"job routed to DLQ",
				"queue", logicalQueue,
				"dlq", dlq,
				"reason", reason,
			)
		}

		return
	}

	payload := string(env.Payload)
	if payload == "" {
		payload = string(rawBody)
	}

	targetLogger.Error(
		"failed_job",
		"job", env.Name,
		"version", env.Version,
		"queue", logicalQueue,
		"dlq", dlq,
		"job_id", env.Id,
		"attempt", env.Attempt,
		"max_attempts", env.MaxAttempts,
		"created_at", env.CreatedAt,
		"duration_ms", durationMs,
		"reason", reason,
		"payload", payload,
	)

	if c.failedJobsLogger != nil {
		slog.Error(
			"job routed to DLQ",
			"job", env.Name,
			"version", env.Version,
			"queue", logicalQueue,
			"dlq", dlq,
			"job_id", env.Id,
			"attempt", env.Attempt,
			"max_attempts", env.MaxAttempts,
			"duration_ms", durationMs,
			"reason", reason,
		)
	}
}

func runHandlerSafely(ctx context.Context, def *dispatcher.JobDefinition, payload json.RawMessage) (err error) {
	jobCtx := ctx
	var cancel context.CancelFunc
	if def.Timeout() > 0 {
		jobCtx, cancel = context.WithTimeout(ctx, def.Timeout())
		defer cancel()
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("job %q panicked: %v\n%s", def.Name(), recovered, string(debug.Stack()))
		}
	}()

	return def.Handler()(jobCtx, payload)
}
