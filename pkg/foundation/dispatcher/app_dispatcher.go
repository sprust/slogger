package dispatcher

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"slogger/pkg/foundation/events"
)

// JobRegistry holds the boot-time allow-list of queues and job definitions.
type JobRegistry struct {
	mu            sync.RWMutex
	allowedQueues map[string]struct{}
	jobs          map[string]*JobDefinition
}

func NewJobRegistry(allowedQueues ...string) *JobRegistry {
	queues := make(map[string]struct{}, len(allowedQueues))
	for _, q := range allowedQueues {
		if q != "" {
			queues[q] = struct{}{}
		}
	}

	return &JobRegistry{
		allowedQueues: queues,
		jobs:          make(map[string]*JobDefinition),
	}
}

func (r *JobRegistry) Register(modules ...JobModule) error {
	for _, module := range modules {
		if module == nil {
			continue
		}

		for _, def := range module.Jobs() {
			if err := r.RegisterJob(def); err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *JobRegistry) RegisterJob(def *JobDefinition) error {
	if def == nil {
		return fmt.Errorf("job definition is nil")
	}

	if def.name == "" {
		return fmt.Errorf("job name is required")
	}

	if def.queue == "" {
		return fmt.Errorf("job %q queue is required", def.name)
	}

	if def.handler == nil {
		return fmt.Errorf("job %q handler is nil", def.name)
	}

	return r.store(def)
}

// RegisterSpec registers a JobSpec's routing metadata and policy for publisher-only processes
// without importing worker job handler implementations.
func (r *JobRegistry) RegisterSpec(routes ...JobRoute) error {
	for _, route := range routes {
		if route == nil {
			return fmt.Errorf("job route is nil")
		}

		def := route.routeDefinition()
		if def == nil {
			return fmt.Errorf("job route definition is nil")
		}

		if def.name == "" {
			return fmt.Errorf("job name is required")
		}

		if def.queue == "" {
			return fmt.Errorf("job %q queue is required", def.name)
		}

		if err := r.store(def); err != nil {
			return err
		}
	}

	return nil
}

func (r *JobRegistry) store(def *JobDefinition) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.allowedQueues) > 0 {
		if _, ok := r.allowedQueues[def.queue]; !ok {
			return fmt.Errorf("job %q targets disallowed queue %q: %w", def.name, def.queue, ErrDisallowedQueue)
		}
	}

	if _, exists := r.jobs[def.name]; exists {
		return fmt.Errorf("job %q is already registered", def.name)
	}

	r.jobs[def.name] = def

	return nil
}

func (r *JobRegistry) Lookup(jobName string) (*JobDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	def, ok := r.jobs[jobName]

	return def, ok
}

func (r *JobRegistry) IsQueueAllowed(queueName string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.allowedQueues) == 0 {
		return queueName != ""
	}

	_, ok := r.allowedQueues[queueName]

	return ok
}

func (r *JobRegistry) AllowedQueues() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]string, 0, len(r.allowedQueues))
	for q := range r.allowedQueues {
		result = append(result, q)
	}

	return result
}

// AppDispatcher is the production Dispatcher combining an in-process events.Bus,
// a JobRegistry allow-list, and a JobPublisher (e.g. RabbitMQ).
type AppDispatcher struct {
	bus       *events.Bus
	registry  *JobRegistry
	publisher JobPublisher
}

func NewAppDispatcher(
	bus *events.Bus,
	registry *JobRegistry,
	publisher JobPublisher,
) *AppDispatcher {
	if bus == nil {
		bus = events.NewBus()
	}

	if registry == nil {
		registry = NewJobRegistry()
	}

	return &AppDispatcher{
		bus:       bus,
		registry:  registry,
		publisher: publisher,
	}
}

func (d *AppDispatcher) PublishEvent(ctx context.Context, event any) error {
	return d.bus.PublishAny(ctx, event)
}

func (d *AppDispatcher) DispatchJob(ctx context.Context, job Job) error {
	if job == nil {
		slog.ErrorContext(ctx, "cannot dispatch nil job")

		return ErrNilJob
	}

	jobName := job.JobName()
	queueName := job.QueueName()

	def, ok := d.registry.Lookup(jobName)
	if !ok {
		slog.ErrorContext(
			ctx,
			"refused to dispatch unregistered job",
			"job", jobName,
			"queue", queueName,
		)

		return fmt.Errorf("%w: %s", ErrUnknownJob, jobName)
	}

	if !d.registry.IsQueueAllowed(queueName) {
		slog.ErrorContext(
			ctx,
			"refused to dispatch job to disallowed queue",
			"job", jobName,
			"queue", queueName,
		)

		return fmt.Errorf("%w: %s", ErrDisallowedQueue, queueName)
	}

	if def.Queue() != queueName {
		slog.ErrorContext(
			ctx,
			"refused to dispatch job to mismatched queue",
			"job", jobName,
			"queue", queueName,
			"expected_queue", def.Queue(),
		)

		return fmt.Errorf("%w: job %s expects %s, got %s", ErrJobQueueMismatch, jobName, def.Queue(), queueName)
	}

	if d.publisher == nil {
		slog.ErrorContext(
			ctx,
			"cannot dispatch job without configured publisher",
			"job", jobName,
			"queue", queueName,
		)

		return ErrPublisherNil
	}

	payload, err := job.MarshalPayload()
	if err != nil {
		return fmt.Errorf("failed to marshal job %q payload: %w", jobName, err)
	}

	req := NewPublishRequest(
		jobName,
		queueName,
		def.Version(),
		payload,
		def.Delay(),
		def.MaxAttempts(),
		def.Backoff(),
	)

	return d.publisher.Publish(ctx, req)
}

func (d *AppDispatcher) Report(ctx context.Context, err error, attrs ...any) {
	if err == nil {
		return
	}

	logAttrs := make([]any, 0, len(attrs)+2)
	logAttrs = append(logAttrs, "error", err)
	logAttrs = append(logAttrs, attrs...)

	slog.ErrorContext(ctx, "reported application error", logAttrs...)
}
