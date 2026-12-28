package console

import "github.com/spf13/cobra"

// Module is implemented by each business module's infra/console adapter.
type Module interface {
	Register(root *cobra.Command)
}

func RegisterModules(root *cobra.Command, modules ...Module) {
	for _, module := range modules {
		if module == nil {
			continue
		}

		module.Register(root)
	}
}
