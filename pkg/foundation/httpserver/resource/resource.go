package resource

import (
	"encoding/json"
	"time"
)

const (
	DateTimeLayout      = "2006-01-02 15:04:05"
	DateTimeMicroLayout = "2006-01-02 15:04:05.000000"
)

// Resource marks a struct as an HTTP JSON response resource.
// Embed Base in concrete resource structs so only pointers to explicit
// HTTP resources can be serialized through HTTP data responses.
type Resource interface {
	isHTTPResource()
}

// Base is embedded into concrete HTTP resource structs.
// Its pointer-receiver method ensures resources are always passed by pointer
// and prevents accidental serialization of domain entities or raw DB models.
type Base struct{}

func (*Base) isHTTPResource() {}

// Collection wraps a slice of HTTP resources and guarantees JSON "[]"
// instead of "null" when empty. It satisfies Resource for both top-level
// responses and nested collection fields inside parent resources.
type Collection[R Resource] struct {
	Base
	items []R
}

func NewCollection[R Resource](items []R) *Collection[R] {
	if items == nil {
		items = make([]R, 0)
	}

	return &Collection[R]{items: items}
}

func (c *Collection[R]) Items() []R {
	if c == nil || c.items == nil {
		return []R{}
	}

	return c.items
}

func (c *Collection[R]) MarshalJSON() ([]byte, error) {
	if c == nil || c.items == nil {
		return []byte("[]"), nil
	}

	return json.Marshal(c.items)
}

func Map[T any, R Resource](items []T, mapper func(T) R) *Collection[R] {
	resources := make([]R, 0, len(items))

	for _, item := range items {
		resources = append(resources, mapper(item))
	}

	return &Collection[R]{items: resources}
}

func MapIfNotNil[T any, R Resource](item *T, mapper func(*T) R) R {
	if item == nil {
		var zero R

		return zero
	}

	return mapper(item)
}

func FormatDateTime(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.UTC().Format(DateTimeLayout)
}

func FormatNullableDateTime(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := value.UTC().Format(DateTimeLayout)

	return &formatted
}

func FormatDateTimeMicro(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.UTC().Format(DateTimeMicroLayout)
}
