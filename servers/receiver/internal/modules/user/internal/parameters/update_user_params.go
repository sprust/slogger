package parameters

type UpdateUserParams struct {
	id        int
	firstName string
	lastName  *string
}

func NewUpdateUserParams(
	id int,
	firstName string,
	lastName *string,
) *UpdateUserParams {
	return &UpdateUserParams{
		id:        id,
		firstName: firstName,
		lastName:  lastName,
	}
}

func (p *UpdateUserParams) Id() int {
	return p.id
}

func (p *UpdateUserParams) FirstName() string {
	return p.firstName
}

func (p *UpdateUserParams) LastName() *string {
	return p.lastName
}
