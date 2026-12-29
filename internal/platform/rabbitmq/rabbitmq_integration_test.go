//go:build integration

package rabbitmq_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/internal/platform/rabbitmq"
	"slogger/internal/testkit"
	"slogger/pkg/foundation/dispatcher"
	"slogger/pkg/foundation/events"
	"slogger/pkg/foundation/logging"
)

type testJobPayload struct {
	Value string `json:"value"`
}

func cleanupQueues(t *testing.T, conn *rabbitmq.Connection, logicalQueues ...string) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		ch, err := conn.Channel(ctx)
		if err != nil {
			return
		}
		defer func() { _ = ch.Close() }()

		for _, q := range logicalQueues {
			_, _ = ch.QueueDelete(conn.PrefixedQueue(q), false, false, false)
			_, _ = ch.QueueDelete(conn.RetryQueueName(q), false, false, false)
			_, _ = ch.QueueDelete(conn.DLQName(q), false, false, false)
		}
	})
}

func waitForDLQMessage(t *testing.T, conn *rabbitmq.Connection, logicalQueue string, timeout time.Duration) amqp.Delivery {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ch, err := conn.Channel(ctx)
	require.NoError(t, err)
	defer func() { _ = ch.Close() }()

	dlq := conn.DLQName(logicalQueue)
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		msg, ok, getErr := ch.Get(dlq, true)
		require.NoError(t, getErr)
		if ok {
			return msg
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatalf("timed out waiting for DLQ message in %q", dlq)

	return amqp.Delivery{}
}

func TestRabbitMQEndToEndPublishRetryDLQAndShutdown(t *testing.T) {
	env := testkit.New(t)
	conn := env.Rabbitmq()
	queueName := testkit.Unique("rmq")
	cleanupQueues(t, conn, queueName)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	require.NoError(t, rabbitmq.DeclareTopology(ctx, conn, []string{queueName}))

	pub := rabbitmq.NewPublisher(conn)
	defer func() { _ = pub.Close() }()

	okSpec := dispatcher.NewJobSpec[testJobPayload]("test.ok", queueName)
	delayedSpec := dispatcher.NewJobSpec[testJobPayload](
		"test.delayed",
		queueName,
		dispatcher.WithDelay(200*time.Millisecond),
	)
	retrySpec := dispatcher.NewJobSpec[testJobPayload](
		"test.retry",
		queueName,
		dispatcher.WithMaxAttempts(3),
		dispatcher.WithBackoff(150*time.Millisecond),
	)
	retryAfterSpec := dispatcher.NewJobSpec[testJobPayload](
		"test.retry_after",
		queueName,
		dispatcher.WithMaxAttempts(3),
		dispatcher.WithBackoff(10*time.Second),
	)
	permSpec := dispatcher.NewJobSpec[testJobPayload](
		"test.permanent",
		queueName,
		dispatcher.WithMaxAttempts(5),
	)
	exhaustSpec := dispatcher.NewJobSpec[testJobPayload](
		"test.exhaust",
		queueName,
		dispatcher.WithMaxAttempts(2),
		dispatcher.WithBackoff(100*time.Millisecond),
	)
	inFlightSpec := dispatcher.NewJobSpec[testJobPayload]("test.inflight", queueName)

	errPermanent := errors.New("forbidden channel")
	errRateLimited := errors.New("429 rate limited")

	okDone := make(chan string, 1)
	delayedDone := make(chan time.Time, 1)
	retryDone := make(chan int32, 1)
	retryAfterDone := make(chan time.Time, 1)
	inFlightStarted := make(chan struct{}, 1)
	inFlightFinished := make(chan struct{}, 1)

	var retryAttempts atomic.Int32
	var retryAfterAttempts atomic.Int32
	var permAttempts atomic.Int32
	var exhaustAttempts atomic.Int32

	registry := dispatcher.NewJobRegistry(queueName)
	require.NoError(t, registry.RegisterJob(okSpec.Define(func(_ context.Context, p *testJobPayload) error {
		okDone <- p.Value

		return nil
	})))
	require.NoError(t, registry.RegisterJob(delayedSpec.Define(func(_ context.Context, _ *testJobPayload) error {
		delayedDone <- time.Now()

		return nil
	})))
	require.NoError(t, registry.RegisterJob(retrySpec.Define(func(_ context.Context, _ *testJobPayload) error {
		n := retryAttempts.Add(1)
		if n == 1 {
			return errors.New("temporary blip")
		}
		retryDone <- n

		return nil
	})))
	require.NoError(t, registry.RegisterJob(retryAfterSpec.Define(
		func(_ context.Context, _ *testJobPayload) error {
			if retryAfterAttempts.Add(1) == 1 {
				return errRateLimited
			}
			retryAfterDone <- time.Now()

			return nil
		},
		dispatcher.WithErrorClassifier(func(err error) (*dispatcher.FailureDecision, bool) {
			if errors.Is(err, errRateLimited) {
				return dispatcher.FailWithRetryAfter(200 * time.Millisecond), true
			}

			return nil, false
		}),
	)))
	require.NoError(t, registry.RegisterJob(permSpec.Define(
		func(_ context.Context, _ *testJobPayload) error {
			permAttempts.Add(1)

			return errPermanent
		},
		dispatcher.WithErrorClassifier(func(err error) (*dispatcher.FailureDecision, bool) {
			if errors.Is(err, errPermanent) {
				return dispatcher.FailPermanently(), true
			}

			return nil, false
		}),
	)))
	require.NoError(t, registry.RegisterJob(exhaustSpec.Define(func(_ context.Context, _ *testJobPayload) error {
		exhaustAttempts.Add(1)

		return errors.New("always failing")
	})))
	require.NoError(t, registry.RegisterJob(inFlightSpec.Define(func(_ context.Context, _ *testJobPayload) error {
		inFlightStarted <- struct{}{}
		time.Sleep(250 * time.Millisecond)
		inFlightFinished <- struct{}{}

		return nil
	})))

	appDisp := dispatcher.NewAppDispatcher(events.NewBus(), registry, pub)

	consumerCtx, stopConsumer := context.WithCancel(ctx)
	consumer := rabbitmq.NewConsumer(
		conn,
		pub,
		registry,
		[]*rabbitmq.QueueConsumerConfig{
			rabbitmq.NewQueueConsumerConfig(queueName, 2, 4),
		},
	)
	consumerErrCh := make(chan error, 1)
	go func() {
		consumerErrCh <- consumer.Run(consumerCtx)
	}()

	// 1. Happy path.
	require.NoError(t, appDisp.DispatchJob(ctx, okSpec.New(&testJobPayload{Value: "hello"})))
	select {
	case val := <-okDone:
		assert.Equal(t, "hello", val)
	case <-ctx.Done():
		t.Fatal("timed out waiting for ok job")
	}

	// 2. Initial delay.
	dispatchedAt := time.Now()
	require.NoError(t, appDisp.DispatchJob(ctx, delayedSpec.New(&testJobPayload{Value: "later"})))
	select {
	case ranAt := <-delayedDone:
		assert.GreaterOrEqual(t, ranAt.Sub(dispatchedAt), 150*time.Millisecond)
	case <-ctx.Done():
		t.Fatal("timed out waiting for delayed job")
	}

	// 3. Transient failure retries with backoff and succeeds on attempt 2.
	require.NoError(t, appDisp.DispatchJob(ctx, retrySpec.New(&testJobPayload{Value: "retry"})))
	select {
	case n := <-retryDone:
		assert.Equal(t, int32(2), n)
	case <-ctx.Done():
		t.Fatal("timed out waiting for retried job")
	}

	// 4. ErrorClassifier FailWithRetryAfter overrides 10s static backoff with 200ms.
	rateLimitSentAt := time.Now()
	require.NoError(t, appDisp.DispatchJob(ctx, retryAfterSpec.New(&testJobPayload{Value: "429"})))
	select {
	case ranAt := <-retryAfterDone:
		elapsed := ranAt.Sub(rateLimitSentAt)
		assert.GreaterOrEqual(t, elapsed, 150*time.Millisecond)
		assert.Less(t, elapsed, 3*time.Second)
	case <-ctx.Done():
		t.Fatal("timed out waiting for RetryAfter job")
	}

	// 5. ErrorClassifier FailPermanently routes straight to DLQ on attempt 1.
	require.NoError(t, appDisp.DispatchJob(ctx, permSpec.New(&testJobPayload{Value: "perm"})))
	permDLQ := waitForDLQMessage(t, conn, queueName, 5*time.Second)
	assert.Equal(t, int32(1), permAttempts.Load())
	assert.Equal(t, "test.permanent", permDLQ.Headers["x-job-name"])
	assert.Contains(t, permDLQ.Headers["x-error"], "forbidden channel")

	// 6. Exhausted max_attempts (2) lands in DLQ after 2 attempts.
	require.NoError(t, appDisp.DispatchJob(ctx, exhaustSpec.New(&testJobPayload{Value: "exhaust"})))
	exhaustDLQ := waitForDLQMessage(t, conn, queueName, 5*time.Second)
	assert.Equal(t, int32(2), exhaustAttempts.Load())
	assert.Equal(t, "test.exhaust", exhaustDLQ.Headers["x-job-name"])
	assert.Contains(t, exhaustDLQ.Headers["x-error"], "always failing")

	// 7. Malformed JSON goes straight to DLQ.
	rawCh, err := conn.Channel(ctx)
	require.NoError(t, err)
	require.NoError(t, rawCh.PublishWithContext(ctx, "", conn.PrefixedQueue(queueName), false, false, amqp.Publishing{
		Body: []byte(`{broken-json`),
	}))
	_ = rawCh.Close()
	badDLQ := waitForDLQMessage(t, conn, queueName, 5*time.Second)
	assert.Equal(t, []byte(`{broken-json`), badDLQ.Body)
	assert.Contains(t, badDLQ.Headers["x-error"], "invalid job envelope JSON")

	// 8. Graceful shutdown waits for in-flight job to complete before stopping.
	require.NoError(t, appDisp.DispatchJob(ctx, inFlightSpec.New(&testJobPayload{Value: "shutdown"})))
	select {
	case <-inFlightStarted:
	case <-ctx.Done():
		t.Fatal("timed out waiting for in-flight job to start")
	}

	stopConsumer()

	select {
	case <-inFlightFinished:
	case <-ctx.Done():
		t.Fatal("in-flight job did not finish during graceful shutdown")
	}

	select {
	case runErr := <-consumerErrCh:
		require.NoError(t, runErr)
	case <-ctx.Done():
		t.Fatal("consumer did not exit after cancel")
	}
}

func TestRabbitMQVersionedJobsAndFailedJobPayloadLogging(t *testing.T) {
	env := testkit.New(t)
	conn := env.Rabbitmq()
	queueName := testkit.Unique("rmq-ver")
	cleanupQueues(t, conn, queueName)

	failedJobsDir := t.TempDir()
	failedJobsLog, err := logging.NewDailyFileLogger(failedJobsDir, 7)
	require.NoError(t, err)
	defer func() { _ = failedJobsLog.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	require.NoError(t, rabbitmq.DeclareTopology(ctx, conn, []string{queueName}))

	pub := rabbitmq.NewPublisher(conn)
	defer func() { _ = pub.Close() }()

	type payloadV1 struct {
		Id string `json:"id"`
	}
	type payloadV2 struct {
		Id       string `json:"id"`
		Priority string `json:"priority"`
	}
	type payloadV3 struct {
		Id string `json:"id"`
	}

	specV1 := dispatcher.NewJobSpec[payloadV1]("deploy.notify", queueName, dispatcher.WithVersion(1))
	specV2 := dispatcher.NewJobSpec[payloadV2]("deploy.notify", queueName, dispatcher.WithVersion(2))
	specV3 := dispatcher.NewJobSpec[payloadV3](
		"deploy.notify",
		queueName,
		dispatcher.WithVersion(3),
		dispatcher.WithMaxAttempts(2),
		dispatcher.WithBackoff(100*time.Millisecond),
	)

	v1Done := make(chan string, 1)
	v2Done := make(chan string, 1)

	// Worker supports v1 + v2 simultaneously (zero-downtime deploy compatibility),
	// and does NOT know v3 yet.
	workerRegistry := dispatcher.NewJobRegistry(queueName)
	require.NoError(t, workerRegistry.RegisterJob(specV1.Define(func(_ context.Context, p *payloadV1) error {
		v1Done <- p.Id

		return nil
	})))
	require.NoError(t, workerRegistry.RegisterJob(specV2.Define(func(_ context.Context, p *payloadV2) error {
		v2Done <- p.Id + ":" + p.Priority

		return nil
	})))

	// Publisher knows v1, v2, and newer v3.
	pubRegistry := dispatcher.NewJobRegistry(queueName)
	require.NoError(t, pubRegistry.RegisterSpec(specV1, specV2, specV3))
	appDisp := dispatcher.NewAppDispatcher(events.NewBus(), pubRegistry, pub)

	consumerCtx, stopConsumer := context.WithCancel(ctx)
	consumer := rabbitmq.NewConsumer(
		conn,
		pub,
		workerRegistry,
		[]*rabbitmq.QueueConsumerConfig{
			rabbitmq.NewQueueConsumerConfig(queueName, 2, 4),
		},
		rabbitmq.WithFailedJobsLogger(failedJobsLog.Logger()),
	)
	consumerErrCh := make(chan error, 1)
	go func() {
		consumerErrCh <- consumer.Run(consumerCtx)
	}()

	// v1 and v2 both execute on their exact handlers.
	require.NoError(t, appDisp.DispatchJob(ctx, specV1.New(&payloadV1{Id: "old-1"})))
	require.NoError(t, appDisp.DispatchJob(ctx, specV2.New(&payloadV2{Id: "new-2", Priority: "high"})))

	select {
	case id := <-v1Done:
		assert.Equal(t, "old-1", id)
	case <-ctx.Done():
		t.Fatal("timed out waiting for v1 handler")
	}

	select {
	case res := <-v2Done:
		assert.Equal(t, "new-2:high", res)
	case <-ctx.Done():
		t.Fatal("timed out waiting for v2 handler")
	}

	// Future v3 message on v2-max worker: defers via retry (attempt 1 -> 2),
	// then routes to DLQ and writes "failed_job" with full JSON payload to daily log file.
	require.NoError(t, appDisp.DispatchJob(ctx, specV3.New(&payloadV3{Id: "future-3"})))
	dlqMsg := waitForDLQMessage(t, conn, queueName, 5*time.Second)
	assert.Equal(t, "deploy.notify", dlqMsg.Headers["x-job-name"])
	assert.Equal(t, int32(2), dlqMsg.Headers["x-attempts"])

	stopConsumer()
	require.NoError(t, <-consumerErrCh)
	require.NoError(t, failedJobsLog.Close())

	dailyLogPath := filepath.Join(failedJobsDir, time.Now().Format("2006-01-02")+".log")
	content, err := os.ReadFile(dailyLogPath)
	require.NoError(t, err)

	logs := string(content)
	assert.Contains(t, logs, "ERROR failed_job")
	assert.Contains(t, logs, "job=deploy.notify")
	assert.Contains(t, logs, "version=3")
	assert.Contains(t, logs, `payload={"id":"future-3"}`)
}
