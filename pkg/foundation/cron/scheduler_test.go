package cron

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchedulerAddValidationAndJobsIntrospection(t *testing.T) {
	s := New()

	assert.Error(t, s.Add("", "0 0 * * *", func(context.Context) error { return nil }))
	assert.Error(t, s.Add("empty-spec", "", func(context.Context) error { return nil }))
	assert.Error(t, s.Add("nil-fn", "0 0 * * *", nil))
	assert.Error(t, s.Add("bad-spec", "not a cron", func(context.Context) error { return nil }))

	require.NoError(t, s.Add("daily:job", "0 0 * * *", func(context.Context) error { return nil }))
	require.NoError(t, s.Add("minutely:job", "* * * * *", func(context.Context) error { return nil }, WithoutOverlapping()))
	assert.Error(t, s.Add("daily:job", "0 0 * * *", func(context.Context) error { return nil }))

	assert.Equal(t, []JobInfo{
		{Name: "daily:job", Spec: "0 0 * * *", WithoutOverlapping: false},
		{Name: "minutely:job", Spec: "* * * * *", WithoutOverlapping: true},
	}, s.Jobs())
}

func TestSchedulerRunsRecoversPanicsAndSkipsOverlaps(t *testing.T) {
	s := New(WithSeconds())

	var overlapRuns atomic.Int32
	var activeCount atomic.Int32
	var maxConcurrent atomic.Int32

	require.NoError(t, s.Add("slow", "* * * * * *", func(ctx context.Context) error {
		cur := activeCount.Add(1)
		if cur > maxConcurrent.Load() {
			maxConcurrent.Store(cur)
		}
		defer activeCount.Add(-1)

		overlapRuns.Add(1)

		select {
		case <-time.After(1500 * time.Millisecond):
		case <-ctx.Done():
		}

		return nil
	}, WithoutOverlapping()))

	var panicRuns atomic.Int32
	require.NoError(t, s.Add("panicker", "* * * * * *", func(context.Context) error {
		if panicRuns.Add(1) == 1 {
			panic("boom")
		}

		return nil
	}))

	ctx, cancel := context.WithTimeout(context.Background(), 2300*time.Millisecond)
	defer cancel()

	require.NoError(t, s.Run(ctx))

	assert.GreaterOrEqual(t, overlapRuns.Load(), int32(1))
	assert.Equal(t, int32(1), maxConcurrent.Load())
	assert.GreaterOrEqual(t, panicRuns.Load(), int32(2))
}

func TestSchedulerRunJobExecutesByName(t *testing.T) {
	s := New()

	called := false
	require.NoError(t, s.Add("test:job", "0 0 * * *", func(context.Context) error {
		called = true

		return nil
	}))

	require.NoError(t, s.RunJob(context.Background(), "test:job"))
	assert.True(t, called)
	assert.Error(t, s.RunJob(context.Background(), "missing:job"))
}

type stubCronModule struct {
	tasks []*Task
}

func (m *stubCronModule) Tasks() []*Task {
	return m.tasks
}

func TestSchedulerRegisterModules(t *testing.T) {
	s := New()

	task := NewTask("logs:index", EveryMinute, func(context.Context) error { return nil }, WithoutOverlapping())
	assert.Equal(t, "logs:index", task.Name())
	assert.Equal(t, EveryMinute, task.Spec())
	assert.True(t, task.WithoutOverlapping())

	err := s.Register(
		nil,
		&stubCronModule{tasks: []*Task{
			task,
			NewTask("user:tokens:clear", Daily, func(context.Context) error { return nil }),
		}},
	)
	require.NoError(t, err)

	assert.Equal(t, []JobInfo{
		{Name: "logs:index", Spec: EveryMinute, WithoutOverlapping: true},
		{Name: "user:tokens:clear", Spec: Daily, WithoutOverlapping: false},
	}, s.Jobs())

	assert.Error(t, s.AddTask(nil))
}
