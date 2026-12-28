package toolsHttp

import (
	"sync"

	"slogger/internal/modules/tools/internal/domain/actions/queries/findToolLinksAction"
	"slogger/internal/modules/tools/internal/domain/usecases/findToolLinksByAdminUseCase"
)

var once sync.Once
var instance *Handler

func Init() *Handler {
	once.Do(func() {
		instance = NewHandler(findToolLinksByAdminUseCase.Get())
	})

	return instance
}

func New(rabbitmqAdminUrl string) *Handler {
	return NewHandler(
		findToolLinksByAdminUseCase.New(
			findToolLinksAction.New(rabbitmqAdminUrl),
		),
	)
}
