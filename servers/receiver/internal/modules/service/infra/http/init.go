package serviceHttp

import (
	"sync"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/domain/actions/mutations/createServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/mutations/sortServicesAction"
	"slogger/internal/modules/service/internal/domain/actions/mutations/updateServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServicesAction"
	"slogger/internal/modules/service/internal/domain/usecases/createServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServiceByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/findServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/sortServicesByAdminUseCase"
	"slogger/internal/modules/service/internal/domain/usecases/updateServiceByAdminUseCase"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Handler

func Init() *Handler {
	once.Do(func() {
		instance = NewHandler(
			findServicesByAdminUseCase.Get(),
			findServiceByAdminUseCase.Get(),
			createServiceByAdminUseCase.Get(),
			updateServiceByAdminUseCase.Get(),
			sortServicesByAdminUseCase.Get(),
		)
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Handler {
	dependencies := deps.New(conn)

	findServices := findServicesAction.New(dependencies.RawServiceRepository)
	findService := findServiceAction.New(dependencies.RawServiceRepository)
	createService := createServiceAction.New(dependencies.ServiceRepository, dependencies.RawServiceRepository)
	updateService := updateServiceAction.New(dependencies.ServiceRepository)
	sortServices := sortServicesAction.New(dependencies.ServiceRepository, dependencies.RawServiceRepository)

	return NewHandler(
		findServicesByAdminUseCase.New(findServices),
		findServiceByAdminUseCase.New(findService),
		createServiceByAdminUseCase.New(createService, findService),
		updateServiceByAdminUseCase.New(updateService, findService),
		sortServicesByAdminUseCase.New(sortServices),
	)
}
