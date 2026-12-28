package parameters

type UpdateMcpParams struct {
	id      int
	name    string
	enabled bool
}

func NewUpdateMcpParams(id int, name string, enabled bool) *UpdateMcpParams {
	return &UpdateMcpParams{
		id:      id,
		name:    name,
		enabled: enabled,
	}
}

func (p *UpdateMcpParams) Id() int {
	return p.id
}

func (p *UpdateMcpParams) Name() string {
	return p.name
}

func (p *UpdateMcpParams) Enabled() bool {
	return p.enabled
}
