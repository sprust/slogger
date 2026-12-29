package testkit

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/pkg/foundation/dispatcher"
)

type fakeTestPayload struct {
	Id string `json:"id"`
}

var fakeTestJobSpec = dispatcher.NewJobSpec[fakeTestPayload]("notification.send", "default")

func TestFakeDispatcherRecordsAndResets(t *testing.T) {
	fake := NewFakeDispatcher()

	require.NoError(t, fake.PublishEvent(context.Background(), "evt-1"))
	require.NoError(t, fake.DispatchJob(
		context.Background(),
		fakeTestJobSpec.New(&fakeTestPayload{Id: "n-1"}),
	))
	fake.Report(context.Background(), errors.New("oops"), "k", "v")
	fake.Report(context.Background(), nil)

	assert.Equal(t, []any{"evt-1"}, fake.Events())
	require.Len(t, fake.Jobs(), 1)
	assert.Equal(t, "notification.send", fake.Jobs()[0].JobName())
	assert.Equal(t, "default", fake.Jobs()[0].QueueName())
	require.Len(t, fake.Reports(), 1)
	assert.EqualError(t, fake.Reports()[0].Err(), "oops")

	errInjected := errors.New("broker down")
	fake.SetDispatchJobErr(errInjected)
	assert.ErrorIs(t, fake.DispatchJob(context.Background(), fakeTestJobSpec.New(&fakeTestPayload{Id: "n-2"})), errInjected)

	fake.Reset()
	assert.Empty(t, fake.Events())
	assert.Empty(t, fake.Jobs())
	assert.Empty(t, fake.Reports())
}
