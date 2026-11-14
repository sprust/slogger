package contracts

type Module interface {
	Name() string
	SetCronTasks(schedule Schedule)
	GetCommands() []Command
}

type Modules struct {
	modules []Module
}

func (m *Modules) AddModule(module Module) {
	m.modules = append(m.modules, module)
}

func (m *Modules) GetModules() []Module {
	return m.modules
}

func (m *Modules) GetCommands() []Command {
	var commands []Command

	for _, module := range m.modules {
		commands = append(commands, module.GetCommands()...)
	}

	return commands
}
