package parameters

type UpdateServiceByAdminParams struct {
	id   int
	name string
}

func NewUpdateServiceByAdminParams(id int, name string) *UpdateServiceByAdminParams {
	return &UpdateServiceByAdminParams{
		id:   id,
		name: name,
	}
}

func (p *UpdateServiceByAdminParams) Id() int {
	return p.id
}

func (p *UpdateServiceByAdminParams) Name() string {
	return p.name
}
