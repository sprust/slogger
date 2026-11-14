package transport

import (
	"encoding/json"
	traceEntities "slogger/internal/modules/trace/entities"
)

type TracesMessage struct {
	Creating string `json:"c,omitempty"`
	Updating string `json:"u,omitempty"`
}

func (m TracesMessage) Decode() ([]traceEntities.TraceCreating, []traceEntities.TraceUpdating, error) {
	var creating []traceEntities.TraceCreating
	var updating []traceEntities.TraceUpdating

	if m.Creating != "" {
		if err := json.Unmarshal([]byte(m.Creating), &creating); err != nil {
			return nil, nil, err
		}
	}

	if m.Updating != "" {
		if err := json.Unmarshal([]byte(m.Updating), &updating); err != nil {
			return nil, nil, err
		}
	}

	return creating, updating, nil
}
