package serviceConsole

import (
	"sync"

	"github.com/spf13/cobra"

	"slogger/internal/modules/service/internal/deps"
	"slogger/internal/modules/service/internal/domain/actions/mutations/createServiceAction"
	"slogger/internal/modules/service/internal/domain/actions/queries/findServiceAction"
	"slogger/internal/modules/service/internal/domain/usecases/createServiceByAdminUseCase"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Commands

type Commands struct {
	createServiceByAdminUseCase *createServiceByAdminUseCase.UseCase
}

func Init() *Commands {
	once.Do(func() {
		instance = NewCommands(createServiceByAdminUseCase.Get())
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection) *Commands {
	dependencies := deps.New(conn)

	createService := createServiceAction.New(dependencies.ServiceRepository, dependencies.RawServiceRepository)
	findService := findServiceAction.New(dependencies.RawServiceRepository)

	return NewCommands(createServiceByAdminUseCase.New(createService, findService))
}

func NewCommands(createService *createServiceByAdminUseCase.UseCase) *Commands {
	return &Commands{
		createServiceByAdminUseCase: createService,
	}
}

func (c *Commands) Register(root *cobra.Command) {
	root.AddCommand(c.newCreateServiceCommand())
}
