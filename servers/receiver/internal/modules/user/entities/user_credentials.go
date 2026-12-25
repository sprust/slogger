package entities

type UserCredentials struct {
	id           int
	firstName    string
	lastName     *string
	email        string
	passwordHash string
}

func NewUserCredentials(
	id int,
	firstName string,
	lastName *string,
	email string,
	passwordHash string,
) *UserCredentials {
	return &UserCredentials{
		id:           id,
		firstName:    firstName,
		lastName:     lastName,
		email:        email,
		passwordHash: passwordHash,
	}
}

func (u *UserCredentials) Id() int {
	return u.id
}

func (u *UserCredentials) FirstName() string {
	return u.firstName
}

func (u *UserCredentials) LastName() *string {
	return u.lastName
}

func (u *UserCredentials) Email() string {
	return u.email
}

func (u *UserCredentials) PasswordHash() string {
	return u.passwordHash
}
