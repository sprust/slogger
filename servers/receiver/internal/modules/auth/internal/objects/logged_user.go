package objects

type LoggedUser struct {
	id        int
	firstName string
	lastName  *string
	email     string
	apiToken  string
}

func NewLoggedUser(
	id int,
	firstName string,
	lastName *string,
	email string,
	apiToken string,
) *LoggedUser {
	return &LoggedUser{
		id:        id,
		firstName: firstName,
		lastName:  lastName,
		email:     email,
		apiToken:  apiToken,
	}
}

func (u *LoggedUser) Id() int {
	return u.id
}

func (u *LoggedUser) FirstName() string {
	return u.firstName
}

func (u *LoggedUser) LastName() *string {
	return u.lastName
}

func (u *LoggedUser) Email() string {
	return u.email
}

func (u *LoggedUser) ApiToken() string {
	return u.apiToken
}
