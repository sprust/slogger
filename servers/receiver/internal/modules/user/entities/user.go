package entities

type User struct {
	id        int
	firstName string
	lastName  *string
	email     string
}

func NewUser(id int, firstName string, lastName *string, email string) *User {
	return &User{
		id:        id,
		firstName: firstName,
		lastName:  lastName,
		email:     email,
	}
}

func (u *User) Id() int {
	return u.id
}

func (u *User) FirstName() string {
	return u.firstName
}

func (u *User) LastName() *string {
	return u.lastName
}

func (u *User) Email() string {
	return u.email
}
