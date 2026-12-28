package cron

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	robfigcron "github.com/robfig/cron/v3"
)

const (
	EveryMinute      = "* * * * *"
	EveryFiveMinutes = "*/5 * * * *"
	Hourly           = "0 * * * *"
	Daily            = "0 0 * * *"
)

type JobFunc func(ctx context.Context) error

type JobInfo struct {
	Name               string
	Spec               string
	WithoutOverlapping bool
}

type jobConfig struct {
	withoutOverlapping bool
}

type JobOption func(*jobConfig)

// WithoutOverlapping skips a tick if the previous execution of the same job is still running.
func WithoutOverlapping() JobOption {
	return func(cfg *jobConfig) {
		cfg.withoutOverlapping = true
	}
}

// Task is an immutable declarative scheduled job definition returned by module cron adapters.
type Task struct {
	name               string
	spec               string
	fn                 JobFunc
	withoutOverlapping bool
}

func NewTask(name string, spec string, fn JobFunc, opts ...JobOption) *Task {
	var cfg jobConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return &Task{
		name:               name,
		spec:               spec,
		fn:                 fn,
		withoutOverlapping: cfg.withoutOverlapping,
	}
}

func (t *Task) Name() string {
	return t.name
}

func (t *Task) Spec() string {
	return t.spec
}

func (t *Task) WithoutOverlapping() bool {
	return t.withoutOverlapping
}

// Module is implemented by each business module's infra/cron adapter.
type Module interface {
	Tasks() []*Task
}

type Option func(*Scheduler)

func WithLocation(loc *time.Location) Option {
	return func(s *Scheduler) {
		if loc != nil {
			s.location = loc
		}
	}
}

func WithSeconds() Option {
	return func(s *Scheduler) {
		s.withSeconds = true
	}
}

type registeredJob struct {
	info    JobInfo
	fn      JobFunc
	running *atomic.Bool
}

type Scheduler struct {
	mu          sync.RWMutex
	location    *time.Location
	withSeconds bool
	cron        *robfigcron.Cron
	jobs        []registeredJob
	jobIndex    map[string]int
	runCtx      context.Context
}

func New(opts ...Option) *Scheduler {
	s := &Scheduler{
		location: time.UTC,
		jobIndex: make(map[string]int),
		runCtx:   context.Background(),
	}

	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}

	cronOpts := []robfigcron.Option{
		robfigcron.WithLocation(s.location),
	}
	if s.withSeconds {
		cronOpts = append(cronOpts, robfigcron.WithSeconds())
	}

	s.cron = robfigcron.New(cronOpts...)

	return s
}

func (s *Scheduler) Register(modules ...Module) error {
	for _, module := range modules {
		if module == nil {
			continue
		}

		for _, task := range module.Tasks() {
			if err := s.AddTask(task); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *Scheduler) AddTask(task *Task) error {
	if task == nil {
		return fmt.Errorf("cron task is nil")
	}

	if task.name == "" {
		return fmt.Errorf("cron job name is required")
	}

	if task.spec == "" {
		return fmt.Errorf("cron job %q spec is required", task.name)
	}

	if task.fn == nil {
		return fmt.Errorf("cron job %q handler is nil", task.name)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.jobIndex[task.name]; exists {
		return fmt.Errorf("cron job %q is already registered", task.name)
	}

	job := registeredJob{
		info: JobInfo{
			Name:               task.name,
			Spec:               task.spec,
			WithoutOverlapping: task.withoutOverlapping,
		},
		fn:      task.fn,
		running: &atomic.Bool{},
	}

	if _, err := s.cron.AddFunc(task.spec, func() {
		s.execute(s.currentRunCtx(), job)
	}); err != nil {
		return fmt.Errorf("failed to register cron job %q (%q): %w", task.name, task.spec, err)
	}

	s.jobIndex[task.name] = len(s.jobs)
	s.jobs = append(s.jobs, job)

	return nil
}

func (s *Scheduler) Add(name string, spec string, fn JobFunc, opts ...JobOption) error {
	return s.AddTask(NewTask(name, spec, fn, opts...))
}

func (s *Scheduler) Jobs() []JobInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]JobInfo, 0, len(s.jobs))
	for _, job := range s.jobs {
		result = append(result, job.info)
	}

	return result
}

// RunJob executes a registered job immediately by name (useful for integration tests and tooling).
func (s *Scheduler) RunJob(ctx context.Context, name string) error {
	s.mu.RLock()
	idx, exists := s.jobIndex[name]
	if !exists {
		s.mu.RUnlock()

		return fmt.Errorf("cron job %q is not registered", name)
	}
	job := s.jobs[idx]
	s.mu.RUnlock()

	return job.fn(ctx)
}

func (s *Scheduler) Run(ctx context.Context) error {
	s.mu.Lock()
	s.runCtx = ctx
	jobCount := len(s.jobs)
	s.mu.Unlock()

	s.cron.Start()
	slog.Info("cron scheduler started", "jobs", jobCount)

	<-ctx.Done()

	stopCtx := s.cron.Stop()
	<-stopCtx.Done()

	slog.Info("cron scheduler stopped")

	return nil
}

func (s *Scheduler) currentRunCtx() context.Context {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.runCtx == nil {
		return context.Background()
	}

	return s.runCtx
}

func (s *Scheduler) execute(ctx context.Context, job registeredJob) {
	if job.info.WithoutOverlapping {
		if !job.running.CompareAndSwap(false, true) {
			slog.Warn("cron job skipped: previous run still active", "job", job.info.Name)

			return
		}
		defer job.running.Store(false)
	}

	started := time.Now()

	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error(
				"cron job panicked",
				"job", job.info.Name,
				"panic", recovered,
				"duration_ms", time.Since(started).Milliseconds(),
				"stack", string(debug.Stack()),
			)
		}
	}()

	if err := job.fn(ctx); err != nil {
		slog.Error(
			"cron job failed",
			"job", job.info.Name,
			"duration_ms", time.Since(started).Milliseconds(),
			"error", err,
		)

		return
	}

	slog.Info(
		"cron job completed",
		"job", job.info.Name,
		"duration_ms", time.Since(started).Milliseconds(),
	)
}
