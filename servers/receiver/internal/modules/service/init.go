package service

import (
	"context"
	"sync"

	"github.com/go-chi/chi/v5"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/domain/actions/mutations/createServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/mutations/sortServicesAction"
	"slogger/internal/modules/service/internal/domain/actions/mutations/updateServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceByTokenAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServicesAction"
	"slogger/internal/modules/service/internal/domain/usecases/createServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/sortServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/updateServiceByAdminUseCase"
	serviceHttp "slogger/internal/modules/service/internal/infrastructure/http"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Service

type Service struct {
	findServiceIdByTokenAction *findServiceByTokenAction.Action
	httpHandler                *serviceHttp.Handler
}

func Get() *Service {
	once.Do(func() {
		instance = &Service{
			findServiceIdByTokenAction: findServiceByTokenAction.Get(),
			httpHandler: serviceHttp.NewHandler(
				findServicesByAdminUseCase.Get(),
				findServiceByAdminUseCase.Get(),
				createServiceByAdminUseCase.Get(),
				updateServiceByAdminUseCase.Get(),
				sortServicesByAdminUseCase.Get(),
			),
		}
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Service {
	dependencies := deps.New(conn)

	findServices := findServicesAction.New(dependencies.RawServiceRepository)
	findService := findServiceAction.New(dependencies.RawServiceRepository)
	createService := createServiceAction.New(dependencies.ServiceRepository, dependencies.RawServiceRepository)
	updateService := updateServiceAction.New(dependencies.ServiceRepository)
	sortServices := sortServicesAction.New(dependencies.ServiceRepository, dependencies.RawServiceRepository)

	return &Service{
		findServiceIdByTokenAction: findServiceByTokenAction.New(dependencies.RawServiceRepository, nil),
		httpHandler: serviceHttp.NewHandler(
			findServicesByAdminUseCase.New(findServices),
			findServiceByAdminUseCase.New(findService),
			createServiceByAdminUseCase.New(createService, findService),
			updateServiceByAdminUseCase.New(updateService, findService),
			sortServicesByAdminUseCase.New(sortServices),
		),
	}
}

func (s *Service) FindIdByToken(ctx context.Context, token string) (int, error) {
	serviceId, err := s.findServiceIdByTokenAction.Handle(ctx, token)

	if err != nil {
		return 0, err
	}

	return serviceId, nil
}

func (s *Service) MountAdminRoutes(r chi.Router) {
	s.httpHandler.Mount(r)
}
