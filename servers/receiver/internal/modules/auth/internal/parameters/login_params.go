package parameters

type LoginParams struct {
	email    string
	password string
}

func NewLoginParams(email string, password string) *LoginParams {
	return &LoginParams{
		email:    email,
		password: password,
	}
}

func (p *LoginParams) Email() string {
	return p.email
}

func (p *LoginParams) Password() string {
	return p.password
}
