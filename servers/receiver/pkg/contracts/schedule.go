package contracts

import (
	"time"
)

type Expression interface {
	Is(time.Time) bool
}

type Schedule interface {
	RegisterJob(Job, Expression)
}
