package events

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleEvent struct {
	id string
}

type otherEvent struct {
	code int
}

type stubListenerModule struct {
	order *[]string
}

func (m *stubListenerModule) Register(bus *Bus) {
	Subscribe(bus, func(_ context.Context, evt *sampleEvent) error {
		*m.order = append(*m.order, "module:"+evt.id)

		return nil
	})
}

func TestBusPublishesInOrderAndSupportsModulesAndPublishAny(t *testing.T) {
	bus := NewBus()
	var order []string

	Subscribe(bus, func(_ context.Context, evt *sampleEvent) error {
		order = append(order, "first:"+evt.id)

		return nil
	})
	bus.Register(nil, &stubListenerModule{order: &order})
	Subscribe(bus, func(_ context.Context, evt *otherEvent) error {
		order = append(order, "other")

		return nil
	})

	bus.Freeze()
	assert.True(t, bus.IsFrozen())

	require.NoError(t, Publish(context.Background(), bus, &sampleEvent{id: "1"}))
	require.NoError(t, bus.PublishAny(context.Background(), &sampleEvent{id: "2"}))
	require.NoError(t, bus.PublishAny(context.Background(), nil))

	assert.Equal(t, []string{
		"first:1",
		"module:1",
		"first:2",
		"module:2",
	}, order)
}

func TestBusSubscribeAfterFreezePanics(t *testing.T) {
	bus := NewBus()
	bus.Freeze()

	assert.Panics(t, func() {
		Subscribe(bus, func(_ context.Context, _ *sampleEvent) error {
			return nil
		})
	})
}

func TestBusRecoversListenerPanicsAndJoinsErrors(t *testing.T) {
	bus := NewBus()
	errFirst := errors.New("first failed")
	secondCalled := false

	Subscribe(bus, func(_ context.Context, _ *sampleEvent) error {
		return errFirst
	})
	Subscribe(bus, func(_ context.Context, _ *sampleEvent) error {
		panic("listener exploded")
	})
	Subscribe(bus, func(_ context.Context, _ *sampleEvent) error {
		secondCalled = true

		return nil
	})

	bus.Freeze()

	err := Publish(context.Background(), bus, &sampleEvent{id: "x"})
	require.Error(t, err)
	assert.ErrorIs(t, err, errFirst)
	assert.Contains(t, err.Error(), "listener exploded")
	assert.True(t, secondCalled)
}
