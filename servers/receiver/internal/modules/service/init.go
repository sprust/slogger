package service

import (
	"context"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceByTokenAction"
	"sync"
)

var once sync.Once
var instance *Service

type Service struct {
	findServiceIdByTokenAction *findServiceByTokenAction.Action
}

func Get() *Service {
	once.Do(func() {
		instance = &Service{
			findServiceIdByTokenAction: findServiceByTokenAction.Get(),
		}
	})

	return instance
}

func (s *Service) FindIdByToken(ctx context.Context, token string) (int, error) {
	serviceId, err := s.findServiceIdByTokenAction.Handle(ctx, token)

	if err != nil {
		return 0, err
	}

	return serviceId, nil
}
