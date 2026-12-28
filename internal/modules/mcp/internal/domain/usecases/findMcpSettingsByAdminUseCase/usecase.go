package findMcpSettingsByAdminUseCase

import (
	"sync"

	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpSettingsAction"
	"slogger/internal/modules/mcp/internal/errors"
	"slogger/internal/modules/mcp/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findMcpSettingsAction *findMcpSettingsAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findMcpSettingsAction.Get())
	})

	return instance
}

func New(findMcpSettings *findMcpSettingsAction.Action) *UseCase {
	return &UseCase{
		findMcpSettingsAction: findMcpSettings,
	}
}

func (u *UseCase) Handle() (*objects.McpSettings, errors.Error) {
	return u.findMcpSettingsAction.Handle()
}
