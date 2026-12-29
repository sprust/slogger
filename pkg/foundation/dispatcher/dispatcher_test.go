package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/pkg/foundation/events"
)

type samplePayload struct {
	Id string `json:"id"`
}

type sampleEvent struct {
	value string
}

type stubPublisher struct {
	published []*PublishRequest
	err       error
}

func (p *stubPublisher) Publish(_ context.Context, req *PublishRequest) error {
	if p.err != nil {
		return p.err
	}

	p.published = append(p.published, req)

	return nil
}

type stubJobModule struct {
	jobs []*JobDefinition
}

func (m *stubJobModule) Jobs() []*JobDefinition {
	return m.jobs
}

func TestAppDispatcherUsesJobSpecAsSingleSourceOfTruth(t *testing.T) {
	bus := events.NewBus()
	var received string
	events.Subscribe(bus, func(_ context.Context, evt *sampleEvent) error {
		received = evt.value

		return nil
	})
	bus.Freeze()

	notifySpec := NewJobSpec[samplePayload](
		"notification.send",
		"default",
		WithVersion(2),
		WithDelay(3*time.Second),
		WithMaxAttempts(6),
		WithBackoff(15*time.Second, 60*time.Second, 300*time.Second),
		WithTimeout(30*time.Second),
	)
	traceSpec := NewJobSpec[samplePayload](
		"trace.build_tree_cache",
		"trace-tree",
	)

	var handledId string
	registry := NewJobRegistry("default", "trace-tree")
	require.NoError(t, registry.Register(
		nil,
		&stubJobModule{jobs: []*JobDefinition{
			notifySpec.Define(func(_ context.Context, p *samplePayload) error {
				handledId = p.Id

				return nil
			}),
		}},
	))
	require.NoError(t, registry.RegisterSpec(traceSpec))

	pub := &stubPublisher{}
	d := NewAppDispatcher(bus, registry, pub)

	require.NoError(t, d.PublishEvent(context.Background(), &sampleEvent{value: "hello"}))
	assert.Equal(t, "hello", received)

	// Dispatched job carries exact policy from notifySpec (no overrides).
	require.NoError(t, d.DispatchJob(context.Background(), notifySpec.New(&samplePayload{Id: "n-1"})))
	require.Len(t, pub.published, 1)

	req := pub.published[0]
	assert.Equal(t, "notification.send", req.JobName())
	assert.Equal(t, "default", req.QueueName())
	assert.Equal(t, 2, req.Version())
	assert.Equal(t, 3*time.Second, req.Delay())
	assert.Equal(t, 6, req.MaxAttempts())
	assert.Equal(t, []time.Duration{15 * time.Second, 60 * time.Second, 300 * time.Second}, req.Backoff())
	assert.JSONEq(t, `{"id":"n-1"}`, string(req.Payload()))

	// Round-trip into registered worker handler.
	def, ok := registry.Lookup("notification.send")
	require.True(t, ok)
	require.NoError(t, def.Handler()(context.Background(), req.Payload()))
	assert.Equal(t, "n-1", handledId)

	// Publisher-only RegisterSpec preserves spec defaults (version=1, delay=0, maxAttempts=3, DefaultBackoff).
	require.NoError(t, d.DispatchJob(context.Background(), traceSpec.New(&samplePayload{Id: "t-1"})))
	require.Len(t, pub.published, 2)
	assert.Equal(t, 1, pub.published[1].Version())
	assert.Equal(t, time.Duration(0), pub.published[1].Delay())
	assert.Equal(t, DefaultMaxAttempts, pub.published[1].MaxAttempts())
	assert.Equal(t, DefaultBackoff(), pub.published[1].Backoff())

	// Publisher-only RegisterSpec on custom policy spec also carries exact policy.
	pubOnlyRegistry := NewJobRegistry("default")
	require.NoError(t, pubOnlyRegistry.RegisterSpec(notifySpec))
	pubOnly := &stubPublisher{}
	dPubOnly := NewAppDispatcher(events.NewBus(), pubOnlyRegistry, pubOnly)
	require.NoError(t, dPubOnly.DispatchJob(context.Background(), notifySpec.New(&samplePayload{Id: "n-2"})))
	require.Len(t, pubOnly.published, 1)
	assert.Equal(t, 6, pubOnly.published[0].MaxAttempts())
	assert.Equal(t, []time.Duration{15 * time.Second, 60 * time.Second, 300 * time.Second}, pubOnly.published[0].Backoff())

	// Report handles nil and non-nil without panic.
	d.Report(context.Background(), nil)
	d.Report(context.Background(), errors.New("boom"), "key", "val")
}

func TestAppDispatcherRejectsUnregisteredOrDisallowedJobs(t *testing.T) {
	notifySpec := NewJobSpec[samplePayload]("notification.send", "default")
	badQueueSpec := NewJobSpec[samplePayload]("bad.job", "unknown-queue")
	wrongQueueSpec := NewJobSpec[samplePayload]("notification.send", "other")
	unknownSpec := NewJobSpec[samplePayload]("unknown.job", "default")

	registry := NewJobRegistry("default")
	require.NoError(t, registry.RegisterSpec(notifySpec))
	assert.ErrorIs(t, registry.RegisterSpec(badQueueSpec), ErrDisallowedQueue)
	assert.Error(t, registry.RegisterSpec(nil))

	pub := &stubPublisher{}
	d := NewAppDispatcher(events.NewBus(), registry, pub)

	assert.ErrorIs(t, d.DispatchJob(context.Background(), nil), ErrNilJob)
	assert.ErrorIs(t, d.DispatchJob(context.Background(), unknownSpec.New(&samplePayload{Id: "1"})), ErrUnknownJob)
	assert.ErrorIs(t, d.DispatchJob(context.Background(), wrongQueueSpec.New(&samplePayload{Id: "1"})), ErrDisallowedQueue)

	registryTwoQueues := NewJobRegistry("default", "other")
	require.NoError(t, registryTwoQueues.RegisterSpec(notifySpec))
	dTwo := NewAppDispatcher(events.NewBus(), registryTwoQueues, pub)
	assert.ErrorIs(t, dTwo.DispatchJob(context.Background(), wrongQueueSpec.New(&samplePayload{Id: "1"})), ErrJobQueueMismatch)

	dNoPub := NewAppDispatcher(events.NewBus(), registry, nil)
	assert.ErrorIs(t, dNoPub.DispatchJob(context.Background(), notifySpec.New(&samplePayload{Id: "1"})), ErrPublisherNil)

	assert.Empty(t, pub.published)
}

func TestBackoffStrategiesAndRetryAfter(t *testing.T) {
	assert.Equal(t, []time.Duration{2 * time.Second}, FixedBackoff(2*time.Second))
	assert.Equal(t, []time.Duration{
		5 * time.Second,
		10 * time.Second,
		20 * time.Second,
		30 * time.Second,
		30 * time.Second,
	}, ExponentialBackoff(5*time.Second, 5, 30*time.Second))

	spec := NewJobSpec[samplePayload](
		"notification.send",
		"default",
		WithBackoff(15*time.Second, 60*time.Second, 300*time.Second),
	)
	def := spec.Define(func(context.Context, *samplePayload) error { return nil })
	assert.Equal(t, 15*time.Second, def.RetryDelay(1))
	assert.Equal(t, 60*time.Second, def.RetryDelay(2))
	assert.Equal(t, 300*time.Second, def.RetryDelay(3))
	assert.Equal(t, 300*time.Second, def.RetryDelay(99))

	// Explicit empty backoff produces 0 delay.
	immediateSpec := NewJobSpec[samplePayload]("immediate.job", "default", WithBackoff())
	immediateDef := immediateSpec.Define(func(context.Context, *samplePayload) error { return nil })
	assert.Equal(t, time.Duration(0), immediateDef.RetryDelay(1))

	// RetryAfter carries explicit delay and preserves underlying error.
	rateLimited := errors.New("429 too many requests")
	retryErr := RetryAfter(45*time.Second, rateLimited)
	assert.ErrorIs(t, retryErr, rateLimited)
	assert.False(t, IsPermanent(retryErr))

	delay, ok := RetryAfterDelay(retryErr)
	require.True(t, ok)
	assert.Equal(t, 45*time.Second, delay)

	nilBaseRetry := RetryAfter(10*time.Second, nil)
	require.Error(t, nilBaseRetry)
	delay2, ok2 := RetryAfterDelay(nilBaseRetry)
	require.True(t, ok2)
	assert.Equal(t, 10*time.Second, delay2)

	_, okPlain := RetryAfterDelay(errors.New("plain"))
	assert.False(t, okPlain)
}

func TestJobDefinitionClassifyError(t *testing.T) {
	errForbidden := errors.New("channel forbidden")
	errRateLimit := errors.New("429 rate limited")
	errNetwork := errors.New("connection reset")

	spec := NewJobSpec[samplePayload]("notification.send", "default")
	def := spec.Define(
		func(context.Context, *samplePayload) error { return nil },
		WithErrorClassifier(func(err error) (*FailureDecision, bool) {
			switch {
			case errors.Is(err, errForbidden):
				return FailPermanently(), true
			case errors.Is(err, errRateLimit):
				return FailWithRetryAfter(30 * time.Second), true
			default:
				return nil, false
			}
		}),
	)

	assert.Nil(t, def.ClassifyError(nil))

	permDecision := def.ClassifyError(errForbidden)
	require.NotNil(t, permDecision)
	assert.True(t, permDecision.IsPermanent())

	retryDecision := def.ClassifyError(errRateLimit)
	require.NotNil(t, retryDecision)
	assert.False(t, retryDecision.IsPermanent())
	assert.Equal(t, 30*time.Second, retryDecision.RetryAfter())

	assert.Nil(t, def.ClassifyError(errNetwork))

	malformedDecision := def.ClassifyError(Permanent(errors.New("bad json")))
	require.NotNil(t, malformedDecision)
	assert.True(t, malformedDecision.IsPermanent())
}

func TestJobSpecEmptyPayloadNilSafetyAndTypedHandler(t *testing.T) {
	clearSpec := NewJobSpec[EmptyPayload]("cleaner.clear_traces", "traces-clearing")
	notifySpec := NewJobSpec[samplePayload]("notification.send", "default")

	clearCalled := false
	clearDef := clearSpec.Define(func(_ context.Context, p *EmptyPayload) error {
		require.NotNil(t, p)
		clearCalled = true

		return nil
	})

	registry := NewJobRegistry("default", "traces-clearing")
	require.NoError(t, registry.RegisterJob(clearDef))
	require.NoError(t, registry.RegisterSpec(notifySpec))

	pub := &stubPublisher{}
	d := NewAppDispatcher(events.NewBus(), registry, pub)

	// EmptyPayload works cleanly even with nil pointer (no panic).
	require.NoError(t, d.DispatchJob(context.Background(), clearSpec.New(nil)))
	require.Len(t, pub.published, 1)
	assert.JSONEq(t, `{}`, string(pub.published[0].Payload()))
	require.NoError(t, clearDef.Handler()(context.Background(), pub.published[0].Payload()))
	assert.True(t, clearCalled)

	// Nil payload on non-empty struct returns ErrNilPayload instead of panicking.
	assert.ErrorIs(t, d.DispatchJob(context.Background(), notifySpec.New(nil)), ErrNilPayload)

	// Nil handler in Define is rejected cleanly at RegisterJob (no panic).
	assert.Error(t, registry.RegisterJob(notifySpec.Define(nil)))

	// Malformed JSON in TypedJobHandler returns Permanent error.
	badJSONErr := TypedJobHandler(func(_ context.Context, _ *samplePayload) error {
		return nil
	})(context.Background(), json.RawMessage(`{invalid`))
	require.Error(t, badJSONErr)
	assert.True(t, IsPermanent(badJSONErr))
	assert.False(t, IsPermanent(errors.New("transient")))
	assert.False(t, IsPermanent(nil))
	assert.Nil(t, Permanent(nil))
}

func TestJobRegistrySupportsMultiplePayloadVersionsForRollingDeploys(t *testing.T) {
	type payloadV1 struct {
		Id string `json:"id"`
	}
	type payloadV2 struct {
		Id       string `json:"id"`
		Priority string `json:"priority"`
	}

	specV1 := NewJobSpec[payloadV1]("notification.send", "default", WithVersion(1))
	specV2 := NewJobSpec[payloadV2]("notification.send", "default", WithVersion(2))
	specV2WrongQueue := NewJobSpec[payloadV2]("notification.send", "other", WithVersion(2))

	registry := NewJobRegistry("default", "other")
	require.NoError(t, registry.RegisterJob(specV1.Define(func(context.Context, *payloadV1) error { return nil })))
	require.NoError(t, registry.RegisterJob(specV2.Define(func(context.Context, *payloadV2) error { return nil })))

	// Duplicate (name, version) and queue mismatch across versions are rejected.
	assert.Error(t, registry.RegisterJob(specV1.Define(func(context.Context, *payloadV1) error { return nil })))
	assert.ErrorIs(t, registry.RegisterJob(specV2WrongQueue.Define(func(context.Context, *payloadV2) error { return nil })), ErrJobQueueMismatch)

	maxVer, ok := registry.MaxVersion("notification.send")
	require.True(t, ok)
	assert.Equal(t, 2, maxVer)

	defV1, ok := registry.LookupVersion("notification.send", 1)
	require.True(t, ok)
	assert.Equal(t, 1, defV1.Version())

	defV2, ok := registry.LookupVersion("notification.send", 2)
	require.True(t, ok)
	assert.Equal(t, 2, defV2.Version())

	_, okV3 := registry.LookupVersion("notification.send", 3)
	assert.False(t, okV3)

	// Latest version is used as default publish route.
	latest, ok := registry.Lookup("notification.send")
	require.True(t, ok)
	assert.Equal(t, 2, latest.Version())
}
