package mcpHttp

import (
	"sync"

	"slogger/internal/modules/mcp/internal/deps"
	"slogger/internal/modules/mcp/internal/domain/actions/mutations/createMcpAction"
	"slogger/internal/modules/mcp/internal/domain/actions/mutations/deleteMcpAction"
	"slogger/internal/modules/mcp/internal/domain/actions/mutations/regenerateMcpTokenAction"
	"slogger/internal/modules/mcp/internal/domain/actions/mutations/updateMcpAction"
	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpAction"
	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpSettingsAction"
	"slogger/internal/modules/mcp/internal/domain/actions/queries/findMcpsAction"
	"slogger/internal/modules/mcp/internal/domain/usecases/createMcpByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/deleteMcpByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/findMcpByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/findMcpSettingsByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/findMcpsByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/regenerateMcpTokenByAdminUseCase"
	"slogger/internal/modules/mcp/internal/domain/usecases/updateMcpByAdminUseCase"
	"slogger/internal/platform/mysql"
)

var once sync.Once
var instance *Handler

func Init() *Handler {
	once.Do(func() {
		instance = NewHandler(
			findMcpsByAdminUseCase.Get(),
			findMcpByAdminUseCase.Get(),
			findMcpSettingsByAdminUseCase.Get(),
			createMcpByAdminUseCase.Get(),
			updateMcpByAdminUseCase.Get(),
			regenerateMcpTokenByAdminUseCase.Get(),
			deleteMcpByAdminUseCase.Get(),
		)
	})

	return instance
}

func NewWithConnection(conn *mysql.Connection, serverName string, appUrl string) *Handler {
	dependencies := deps.New(conn)

	findMcps := findMcpsAction.New(dependencies.RawMcpRepository)
	findMcp := findMcpAction.New(dependencies.RawMcpRepository)
	findSettings := findMcpSettingsAction.New(serverName, appUrl)
	createMcp := createMcpAction.New(dependencies.McpRepository)
	updateMcp := updateMcpAction.New(dependencies.McpRepository)
	regenerateToken := regenerateMcpTokenAction.New(dependencies.McpRepository)
	deleteMcp := deleteMcpAction.New(dependencies.McpRepository)

	return NewHandler(
		findMcpsByAdminUseCase.New(findMcps),
		findMcpByAdminUseCase.New(findMcp),
		findMcpSettingsByAdminUseCase.New(findSettings),
		createMcpByAdminUseCase.New(createMcp, findMcp),
		updateMcpByAdminUseCase.New(updateMcp, findMcp),
		regenerateMcpTokenByAdminUseCase.New(regenerateToken, findMcp),
		deleteMcpByAdminUseCase.New(deleteMcp),
	)
}
