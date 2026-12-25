package parameters

type UpdateServiceParams struct {
	id        int
	name      string
	uniqueKey string
}

func NewUpdateServiceParams(id int, name string, uniqueKey string) *UpdateServiceParams {
	return &UpdateServiceParams{
		id:        id,
		name:      name,
		uniqueKey: uniqueKey,
	}
}

func (p *UpdateServiceParams) Id() int {
	return p.id
}

func (p *UpdateServiceParams) Name() string {
	return p.name
}

func (p *UpdateServiceParams) UniqueKey() string {
	return p.uniqueKey
}
