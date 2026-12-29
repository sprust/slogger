package dispatcher

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"time"
)

var ErrNilPayload = errors.New("job payload is nil")

// EmptyPayload is used with JobSpec[EmptyPayload] for jobs that carry no payload fields.
type EmptyPayload struct{}

// JobRoute exposes a JobSpec's static metadata and policy for publisher-only registration.
type JobRoute interface {
	Name() string
	Queue() string
	Version() int
	Delay() time.Duration
	MaxAttempts() int
	Backoff() []time.Duration
	Timeout() time.Duration
	routeDefinition() *JobDefinition
}

type jobSpecOptions struct {
	version     int
	delay       time.Duration
	maxAttempts int
	backoff     []time.Duration
	hasBackoff  bool
	timeout     time.Duration
}

// JobSpecOption configures a job's single-source-of-truth execution policy on NewJobSpec.
type JobSpecOption func(*jobSpecOptions)

func WithVersion(version int) JobSpecOption {
	return func(opts *jobSpecOptions) {
		if version > 0 {
			opts.version = version
		}
	}
}

func WithDelay(delay time.Duration) JobSpecOption {
	return func(opts *jobSpecOptions) {
		if delay > 0 {
			opts.delay = delay
		}
	}
}

func WithMaxAttempts(attempts int) JobSpecOption {
	return func(opts *jobSpecOptions) {
		if attempts > 0 {
			opts.maxAttempts = attempts
		}
	}
}

func WithBackoff(delays ...time.Duration) JobSpecOption {
	return func(opts *jobSpecOptions) {
		opts.backoff = cloneBackoff(delays)
		opts.hasBackoff = true
	}
}

func WithTimeout(timeout time.Duration) JobSpecOption {
	return func(opts *jobSpecOptions) {
		if timeout > 0 {
			opts.timeout = timeout
		}
	}
}

// JobSpec is the single source of truth for a job's name, queue, payload type, and retry/delay policy.
// Both producers (New) and workers (Define) share this exact spec without policy overrides.
type JobSpec[P any] struct {
	name        string
	queue       string
	version     int
	delay       time.Duration
	maxAttempts int
	backoff     []time.Duration
	timeout     time.Duration
}

func NewJobSpec[P any](name string, queue string, opts ...JobSpecOption) *JobSpec[P] {
	cfg := jobSpecOptions{
		version:     DefaultJobVersion,
		maxAttempts: DefaultMaxAttempts,
		timeout:     DefaultJobTimeout,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	backoff := DefaultBackoff()
	if cfg.hasBackoff {
		backoff = cfg.backoff
	}

	return &JobSpec[P]{
		name:        name,
		queue:       queue,
		version:     cfg.version,
		delay:       cfg.delay,
		maxAttempts: cfg.maxAttempts,
		backoff:     backoff,
		timeout:     cfg.timeout,
	}
}

func (s *JobSpec[P]) Name() string {
	if s == nil {
		return ""
	}

	return s.name
}

func (s *JobSpec[P]) Queue() string {
	if s == nil {
		return ""
	}

	return s.queue
}

func (s *JobSpec[P]) Version() int {
	if s == nil || s.version <= 0 {
		return DefaultJobVersion
	}

	return s.version
}

func (s *JobSpec[P]) Delay() time.Duration {
	if s == nil {
		return 0
	}

	return s.delay
}

func (s *JobSpec[P]) MaxAttempts() int {
	if s == nil || s.maxAttempts <= 0 {
		return DefaultMaxAttempts
	}

	return s.maxAttempts
}

func (s *JobSpec[P]) Backoff() []time.Duration {
	if s == nil {
		return DefaultBackoff()
	}

	return cloneBackoff(s.backoff)
}

func (s *JobSpec[P]) Timeout() time.Duration {
	if s == nil || s.timeout <= 0 {
		return DefaultJobTimeout
	}

	return s.timeout
}

// New creates a dispatchable Job for this spec.
// Never panics: passing nil for a non-empty payload returns ErrNilPayload on MarshalPayload.
func (s *JobSpec[P]) New(payload *P) Job {
	return &typedJob[P]{
		spec:    s,
		payload: payload,
	}
}

// Define binds a worker handler (and optional error classifier) to this spec.
func (s *JobSpec[P]) Define(
	fn func(ctx context.Context, payload *P) error,
	opts ...JobHandlerOption,
) *JobDefinition {
	if s == nil {
		return nil
	}

	var handlerOpts jobHandlerOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&handlerOpts)
		}
	}

	var handler JobHandlerFunc
	if fn != nil {
		handler = TypedJobHandler(fn)
	}

	return &JobDefinition{
		name:            s.name,
		queue:           s.queue,
		version:         s.Version(),
		delay:           s.delay,
		maxAttempts:     s.MaxAttempts(),
		backoff:         s.Backoff(),
		timeout:         s.Timeout(),
		handler:         handler,
		errorClassifier: handlerOpts.errorClassifier,
	}
}

// DefineRaw binds a raw json.RawMessage handler for specs that parse JSON manually.
func (s *JobSpec[P]) DefineRaw(
	handler JobHandlerFunc,
	opts ...JobHandlerOption,
) *JobDefinition {
	if s == nil {
		return nil
	}

	var handlerOpts jobHandlerOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&handlerOpts)
		}
	}

	return &JobDefinition{
		name:            s.name,
		queue:           s.queue,
		version:         s.Version(),
		delay:           s.delay,
		maxAttempts:     s.MaxAttempts(),
		backoff:         s.Backoff(),
		timeout:         s.Timeout(),
		handler:         handler,
		errorClassifier: handlerOpts.errorClassifier,
	}
}

func (s *JobSpec[P]) routeDefinition() *JobDefinition {
	if s == nil {
		return nil
	}

	return &JobDefinition{
		name:        s.name,
		queue:       s.queue,
		version:     s.Version(),
		delay:       s.delay,
		maxAttempts: s.MaxAttempts(),
		backoff:     s.Backoff(),
		timeout:     s.Timeout(),
	}
}

type typedJob[P any] struct {
	spec    *JobSpec[P]
	payload *P
}

func (j *typedJob[P]) JobName() string {
	if j == nil || j.spec == nil {
		return ""
	}

	return j.spec.Name()
}

func (j *typedJob[P]) QueueName() string {
	if j == nil || j.spec == nil {
		return ""
	}

	return j.spec.Queue()
}

func (j *typedJob[P]) JobVersion() int {
	if j == nil || j.spec == nil {
		return DefaultJobVersion
	}

	return j.spec.Version()
}

func (j *typedJob[P]) MarshalPayload() ([]byte, error) {
	if j == nil || j.spec == nil {
		return nil, ErrNilJob
	}

	if j.payload == nil {
		t := reflect.TypeFor[P]()
		if t.Kind() == reflect.Struct && t.NumField() == 0 {
			return []byte("{}"), nil
		}

		return nil, ErrNilPayload
	}

	return json.Marshal(j.payload)
}
