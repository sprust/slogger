package testkit

import (
	"context"
	"sync"

	"slogger/pkg/foundation/dispatcher"
)

type ReportedErrorRecord struct {
	err   error
	attrs []any
}

func (r *ReportedErrorRecord) Err() error {
	return r.err
}

func (r *ReportedErrorRecord) Attrs() []any {
	return r.attrs
}

// FakeDispatcher records published events, dispatched jobs, and reported errors in memory
// for domain and integration tests (analog of Laravel's Event::fake / Queue::fake).
type FakeDispatcher struct {
	mu              sync.Mutex
	events          []any
	jobs            []dispatcher.Job
	reports         []*ReportedErrorRecord
	publishEventErr error
	dispatchJobErr  error
}

func NewFakeDispatcher() *FakeDispatcher {
	return &FakeDispatcher{}
}

func (f *FakeDispatcher) PublishEvent(_ context.Context, event any) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.publishEventErr != nil {
		return f.publishEventErr
	}

	f.events = append(f.events, event)

	return nil
}

func (f *FakeDispatcher) DispatchJob(_ context.Context, job dispatcher.Job) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.dispatchJobErr != nil {
		return f.dispatchJobErr
	}

	f.jobs = append(f.jobs, job)

	return nil
}

func (f *FakeDispatcher) Report(_ context.Context, err error, attrs ...any) {
	if err == nil {
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	copiedAttrs := make([]any, len(attrs))
	copy(copiedAttrs, attrs)

	f.reports = append(f.reports, &ReportedErrorRecord{
		err:   err,
		attrs: copiedAttrs,
	})
}

func (f *FakeDispatcher) Events() []any {
	f.mu.Lock()
	defer f.mu.Unlock()

	copied := make([]any, len(f.events))
	copy(copied, f.events)

	return copied
}

func (f *FakeDispatcher) Jobs() []dispatcher.Job {
	f.mu.Lock()
	defer f.mu.Unlock()

	copied := make([]dispatcher.Job, len(f.jobs))
	copy(copied, f.jobs)

	return copied
}

func (f *FakeDispatcher) Reports() []*ReportedErrorRecord {
	f.mu.Lock()
	defer f.mu.Unlock()

	copied := make([]*ReportedErrorRecord, len(f.reports))
	copy(copied, f.reports)

	return copied
}

func (f *FakeDispatcher) SetPublishEventErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.publishEventErr = err
}

func (f *FakeDispatcher) SetDispatchJobErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.dispatchJobErr = err
}

func (f *FakeDispatcher) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.events = nil
	f.jobs = nil
	f.reports = nil
	f.publishEventErr = nil
	f.dispatchJobErr = nil
}
