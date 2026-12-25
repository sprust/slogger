package parameters

type CreateServiceByAdminParams struct {
	name string
}

func NewCreateServiceByAdminParams(name string) *CreateServiceByAdminParams {
	return &CreateServiceByAdminParams{
		name: name,
	}
}

func (p *CreateServiceByAdminParams) Name() string {
	return p.name
}
