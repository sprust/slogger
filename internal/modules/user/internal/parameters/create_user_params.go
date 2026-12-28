package parameters

type CreateUserParams struct {
	firstName string
	lastName  *string
	email     string
	password  string
}

func NewCreateUserParams(
	firstName string,
	lastName *string,
	email string,
	password string,
) *CreateUserParams {
	return &CreateUserParams{
		firstName: firstName,
		lastName:  lastName,
		email:     email,
		password:  password,
	}
}

func (p *CreateUserParams) FirstName() string {
	return p.firstName
}

func (p *CreateUserParams) LastName() *string {
	return p.lastName
}

func (p *CreateUserParams) Email() string {
	return p.email
}

func (p *CreateUserParams) Password() string {
	return p.password
}
