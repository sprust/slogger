package entities

import traceEntities "slogger/internal/modules/trace/entities"

type Batch struct {
	Traces map[int]*traceEntities.ServiceTraces
	Ids    map[int]map[string][]string
}

func (b *Batch) AddId(serviceId int, traceId string, id string) {
	if b.Ids == nil {
		b.Ids = make(map[int]map[string][]string)
	}

	if b.Ids[serviceId] == nil {
		b.Ids[serviceId] = make(map[string][]string)
	}

	b.Ids[serviceId][traceId] = append(b.Ids[serviceId][traceId], id)
}
