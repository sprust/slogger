package contracts

import (
	"context"
	"encoding/json"
)

type Job interface {
	GetConnectionName() string
	GetQueueName() string
	GetDelaySec() uint32
	GetTriesCount() uint32
	GetBackoffSec() uint32
	GetBackoffSecs() []uint32
	ToJson() json.RawMessage
	FromJson(data json.RawMessage) (Job, error)
	Handle(context.Context)
}
