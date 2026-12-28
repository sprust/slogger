package entities

import "time"

type TraceCreating struct {
	TraceId       string        `json:"tid"`
	ParentTraceId *string       `json:"ptid,omitempty"`
	Type          string        `json:"tp"`
	Status        string        `json:"st"`
	Tags          []interface{} `json:"tgs"`
	Data          Data          `json:"dt"`
	Duration      *float64      `json:"dur,omitempty"`
	Memory        *float64      `json:"mem,omitempty"`
	Cpu           *float64      `json:"cpu,omitempty"`
	LoggedAt      interface{}   `json:"lat"`
	// IsParent says whether an update is to come: true keeps the trace pending until it
	// does, false writes it as final. Absent, the status started decides (temporary).
	IsParent *bool   `json:"isP,omitempty"`
	Pid      *uint32 `json:"pid,omitempty"`
	// ReceivedAt is when the buffer took the trace in. Not part of the message: it is
	// read back from the buffer document, which is the only place that knows it.
	ReceivedAt time.Time `json:"-"`
}
