package findToolLinksByAdminUseCase

import (
	"sync"

	"slogger/internal/modules/tools/internal/domain/actions/queries/findToolLinksAction"
	"slogger/internal/modules/tools/internal/objects"
)

var once sync.Once
var instance *UseCase

type UseCase struct {
	findToolLinksAction *findToolLinksAction.Action
}

func Get() *UseCase {
	once.Do(func() {
		instance = New(findToolLinksAction.Get())
	})

	return instance
}

func New(findToolLinks *findToolLinksAction.Action) *UseCase {
	return &UseCase{
		findToolLinksAction: findToolLinks,
	}
}

func (u *UseCase) Handle() []*objects.ToolLink {
	return u.findToolLinksAction.Handle()
}
