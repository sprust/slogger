package mysql

import (
	"context"
	"database/sql"

	jetmysql "github.com/go-jet/jet/v2/mysql"
	"github.com/go-jet/jet/v2/qrm"
)

type SortDirection string

const (
	SortAsc  SortDirection = "asc"
	SortDesc SortDirection = "desc"
)

// Executor is satisfied by both *sql.DB and *sql.Tx so repository methods can run
// identically inside or outside a transaction.
type Executor interface {
	qrm.Queryable
	qrm.Executable
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Optional distinguishes an omitted field from a field explicitly set to a zero or nil
// value in PartialUpdate parameters.
type Optional[T any] struct {
	set   bool
	value T
}

func Some[T any](value T) Optional[T] {
	return Optional[T]{
		set:   true,
		value: value,
	}
}

func Unset[T any]() Optional[T] {
	return Optional[T]{}
}

func (o Optional[T]) IsSet() bool {
	return o.set
}

func (o Optional[T]) Get() T {
	return o.value
}

// And combines non-nil Jet boolean expressions into a single AND chain.
// Returns nil when no conditions are provided so callers can omit WHERE completely.
func And(conditions ...jetmysql.BoolExpression) jetmysql.BoolExpression {
	var combined jetmysql.BoolExpression

	for _, condition := range conditions {
		if condition == nil {
			continue
		}

		if combined == nil {
			combined = condition

			continue
		}

		combined = combined.AND(condition)
	}

	return combined
}

func OrderByColumn(column jetmysql.Column, direction SortDirection) jetmysql.OrderByClause {
	if direction == SortDesc {
		return column.DESC()
	}

	return column.ASC()
}
