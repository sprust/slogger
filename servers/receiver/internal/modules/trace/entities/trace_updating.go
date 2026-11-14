package entities

type TraceUpdating struct {
	TraceId        string         `json:"tid"`
	Status         string         `json:"st"`
	Tags           *[]interface{} `json:"tgs,omitempty"`
	Data           Data           `json:"dt"`
	Duration       *float64       `json:"dur,omitempty"`
	Memory         *float64       `json:"mem,omitempty"`
	Cpu            *float64       `json:"cpu,omitempty"`
	ParentLoggedAt interface{}    `json:"plat"`
}
