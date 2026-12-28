package parameters

type CreateMcpParams struct {
	name    string
	token   string
	enabled bool
}

func NewCreateMcpParams(name string, token string, enabled bool) *CreateMcpParams {
	return &CreateMcpParams{
		name:    name,
		token:   token,
		enabled: enabled,
	}
}

func (p *CreateMcpParams) Name() string {
	return p.name
}

func (p *CreateMcpParams) Token() string {
	return p.token
}

func (p *CreateMcpParams) Enabled() bool {
	return p.enabled
}

type CreateMcpByAdminParams struct {
	name string
}

func NewCreateMcpByAdminParams(name string) *CreateMcpByAdminParams {
	return &CreateMcpByAdminParams{
		name: name,
	}
}

func (p *CreateMcpByAdminParams) Name() string {
	return p.name
}
