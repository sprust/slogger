package trace

import (
	"context"
	"slogger/internal/modules/trace/entities"
	"slogger/internal/modules/trace/internal/domain/actions/mutations/saveTraceAction"
	"sync"
)

var once sync.Once
var instance *Trace

type Trace struct {
	saveAction *saveTraceAction.Action
}

func Get() *Trace {
	once.Do(func() {
		instance = &Trace{
			saveAction: saveTraceAction.Get(),
		}
	})

	return instance
}

func (s *Trace) Save(ctx context.Context, batch map[int]*entities.ServiceTraces) (entities.Result, error) {
	result, err := s.saveAction.Handle(ctx, batch)

	if err != nil {
		return result, err
	}

	return result, nil
}
