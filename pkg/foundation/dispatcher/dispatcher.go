package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const (
	DefaultJobVersion  = 1
	DefaultMaxAttempts = 3
	DefaultJobTimeout  = 60 * time.Second
)

// Job represents an asynchronous job payload dispatched to a message broker queue.
type Job interface {
	JobName() string
	QueueName() string
	MarshalPayload() ([]byte, error)
}

// PublishRequest is the immutable transport request handed to a JobPublisher.
type PublishRequest struct {
	jobName     string
	queueName   string
	version     int
	payload     json.RawMessage
	delay       time.Duration
	maxAttempts int
	backoff     []time.Duration
}

func NewPublishRequest(
	jobName string,
	queueName string,
	version int,
	payload json.RawMessage,
	delay time.Duration,
	maxAttempts int,
	backoff []time.Duration,
) *PublishRequest {
	return &PublishRequest{
		jobName:     jobName,
		queueName:   queueName,
		version:     version,
		payload:     payload,
		delay:       delay,
		maxAttempts: maxAttempts,
		backoff:     cloneBackoff(backoff),
	}
}

func (r *PublishRequest) JobName() string {
	return r.jobName
}

func (r *PublishRequest) QueueName() string {
	return r.queueName
}

func (r *PublishRequest) Version() int {
	return r.version
}

func (r *PublishRequest) Payload() json.RawMessage {
	return r.payload
}

func (r *PublishRequest) Delay() time.Duration {
	return r.delay
}

func (r *PublishRequest) MaxAttempts() int {
	return r.maxAttempts
}

func (r *PublishRequest) Backoff() []time.Duration {
	return cloneBackoff(r.backoff)
}

// JobPublisher is implemented by the message broker transport (e.g. internal/platform/rabbitmq).
type JobPublisher interface {
	Publish(ctx context.Context, req *PublishRequest) error
}

// Dispatcher is the single application entry point for domain events, async jobs, and error reporting.
type Dispatcher interface {
	PublishEvent(ctx context.Context, event any) error
	DispatchJob(ctx context.Context, job Job) error
	Report(ctx context.Context, err error, attrs ...any)
}

type permanentError struct {
	err error
}

func (e *permanentError) Error() string {
	return e.err.Error()
}

func (e *permanentError) Unwrap() error {
	return e.err
}

// Permanent marks an error as non-retryable so queue consumers route the message straight to DLQ.
func Permanent(err error) error {
	if err == nil {
		return nil
	}

	var existing *permanentError
	if errors.As(err, &existing) {
		return err
	}

	return &permanentError{err: err}
}

// IsPermanent reports whether err (or any wrapped cause) was marked non-retryable via Permanent.
func IsPermanent(err error) bool {
	if err == nil {
		return false
	}

	var target *permanentError

	return errors.As(err, &target)
}

var (
	ErrNilJob           = errors.New("job is nil")
	ErrUnknownJob       = errors.New("job is not registered")
	ErrDisallowedQueue  = errors.New("queue is not allowed")
	ErrJobQueueMismatch = errors.New("job queue does not match registered queue")
	ErrPublisherNil     = errors.New("job publisher is not configured")
)

type JobHandlerFunc func(ctx context.Context, payload json.RawMessage) error

// TypedJobHandler decodes a JSON payload into *P and delegates to fn.
// Malformed JSON payloads are wrapped with Permanent so workers send them straight to DLQ.
func TypedJobHandler[P any](fn func(ctx context.Context, payload *P) error) JobHandlerFunc {
	return func(ctx context.Context, raw json.RawMessage) error {
		var payload P
		if err := json.Unmarshal(raw, &payload); err != nil {
			return Permanent(fmt.Errorf("failed to decode job payload: %w", err))
		}

		return fn(ctx, &payload)
	}
}

type jobHandlerOptions struct {
	errorClassifier ErrorClassifier
}

// JobHandlerOption configures worker-side execution behavior (without overriding JobSpec policy).
type JobHandlerOption func(*jobHandlerOptions)

func WithErrorClassifier(classifier ErrorClassifier) JobHandlerOption {
	return func(opts *jobHandlerOptions) {
		opts.errorClassifier = classifier
	}
}

// JobDefinition is an immutable description of a background job registered in JobRegistry.
// Its policy (version, delay, maxAttempts, backoff, timeout) comes exclusively from JobSpec.
type JobDefinition struct {
	name            string
	queue           string
	version         int
	delay           time.Duration
	maxAttempts     int
	backoff         []time.Duration
	timeout         time.Duration
	handler         JobHandlerFunc
	errorClassifier ErrorClassifier
}

func (d *JobDefinition) Name() string {
	return d.name
}

func (d *JobDefinition) Queue() string {
	return d.queue
}

func (d *JobDefinition) Version() int {
	return d.version
}

func (d *JobDefinition) Delay() time.Duration {
	return d.delay
}

func (d *JobDefinition) MaxAttempts() int {
	return d.maxAttempts
}

func (d *JobDefinition) Backoff() []time.Duration {
	return cloneBackoff(d.backoff)
}

func (d *JobDefinition) RetryDelay(attempt int) time.Duration {
	return ComputeRetryDelay(attempt, d.backoff)
}

func (d *JobDefinition) Timeout() time.Duration {
	return d.timeout
}

func (d *JobDefinition) Handler() JobHandlerFunc {
	return d.handler
}

// ClassifyError resolves how the worker should handle err for this job.
// Returning nil means default transient retry using the job's backoff schedule.
func (d *JobDefinition) ClassifyError(err error) *FailureDecision {
	if err == nil {
		return nil
	}

	if IsPermanent(err) {
		return FailPermanently()
	}

	if d.errorClassifier != nil {
		if decision, ok := d.errorClassifier(err); ok && decision != nil {
			return decision
		}
	}

	if delay, ok := RetryAfterDelay(err); ok {
		return FailWithRetryAfter(delay)
	}

	return nil
}

// JobModule is implemented by each business module's infra/jobs adapter.
type JobModule interface {
	Jobs() []*JobDefinition
}
