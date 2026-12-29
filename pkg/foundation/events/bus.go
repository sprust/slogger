package events

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime/debug"
	"sync"
	"sync/atomic"
)

type Handler[E any] func(ctx context.Context, event E) error

// Module is implemented by each business module's infra/listeners adapter.
type Module interface {
	Register(bus *Bus)
}

// Bus is a typed in-process synchronous domain event bus.
// Subscriptions are registered at boot time and locked via Freeze() before serving traffic.
type Bus struct {
	mu       sync.RWMutex
	frozen   atomic.Bool
	handlers map[reflect.Type][]func(ctx context.Context, event any) error
}

func NewBus() *Bus {
	return &Bus{
		handlers: make(map[reflect.Type][]func(ctx context.Context, event any) error),
	}
}

func (b *Bus) Register(modules ...Module) {
	for _, module := range modules {
		if module == nil {
			continue
		}

		module.Register(b)
	}
}

func (b *Bus) Freeze() {
	b.mu.Lock()
	b.frozen.Store(true)
	b.mu.Unlock()
}

func (b *Bus) IsFrozen() bool {
	return b.frozen.Load()
}

func Subscribe[E any](bus *Bus, handler Handler[E]) {
	if bus == nil {
		panic("events.Subscribe: bus is nil")
	}

	if handler == nil {
		panic("events.Subscribe: handler is nil")
	}

	bus.mu.Lock()
	defer bus.mu.Unlock()

	if bus.frozen.Load() {
		panic("events.Subscribe: cannot subscribe to frozen event bus")
	}

	eventType := reflect.TypeFor[E]()
	wrapped := func(ctx context.Context, raw any) (err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("event listener for %s panicked: %v\n%s", eventType, recovered, string(debug.Stack()))
			}
		}()

		typed, ok := raw.(E)
		if !ok {
			return fmt.Errorf("event type mismatch: expected %s, got %T", eventType, raw)
		}

		return handler(ctx, typed)
	}

	bus.handlers[eventType] = append(bus.handlers[eventType], wrapped)
}

func Publish[E any](ctx context.Context, bus *Bus, event E) error {
	if bus == nil {
		return nil
	}

	return bus.publishByType(ctx, reflect.TypeFor[E](), event)
}

// PublishAny publishes an event resolved by its concrete runtime type.
func (b *Bus) PublishAny(ctx context.Context, event any) error {
	if b == nil || event == nil {
		return nil
	}

	return b.publishByType(ctx, reflect.TypeOf(event), event)
}

func (b *Bus) publishByType(ctx context.Context, eventType reflect.Type, event any) error {
	handlers := b.snapshotHandlers(eventType)
	if len(handlers) == 0 {
		return nil
	}

	var joined error
	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			joined = errors.Join(joined, err)
		}
	}

	return joined
}

func (b *Bus) snapshotHandlers(eventType reflect.Type) []func(ctx context.Context, event any) error {
	if b.frozen.Load() {
		return b.handlers[eventType]
	}

	b.mu.RLock()
	list := b.handlers[eventType]
	copied := make([]func(ctx context.Context, event any) error, len(list))
	copy(copied, list)
	b.mu.RUnlock()

	return copied
}
