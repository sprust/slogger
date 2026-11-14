package contracts

import "context"

type Command interface {
	Name() string
	Description() string
	Arguments() []Argument
	Options() []Option
	Handle(ctx context.Context, args, options map[string]string) error
}

type Argument struct {
	Name        string
	Description string
	Required    bool
}

type Option struct {
	Name        string
	Description string
	Valueable   bool
	Required    bool
}
