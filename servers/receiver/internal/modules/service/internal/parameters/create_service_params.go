package parameters

type CreateServiceParams struct {
	name      string
	uniqueKey string
	apiToken  string
	position  int
}

func NewCreateServiceParams(
	name string,
	uniqueKey string,
	apiToken string,
	position int,
) *CreateServiceParams {
	return &CreateServiceParams{
		name:      name,
		uniqueKey: uniqueKey,
		apiToken:  apiToken,
		position:  position,
	}
}

func (p *CreateServiceParams) Name() string {
	return p.name
}

func (p *CreateServiceParams) UniqueKey() string {
	return p.uniqueKey
}

func (p *CreateServiceParams) ApiToken() string {
	return p.apiToken
}

func (p *CreateServiceParams) Position() int {
	return p.position
}
