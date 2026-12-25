package authHttp

import "slogger/internal/modules/auth/internal/objects"

type loggedUserResource struct {
	Id        int     `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     string  `json:"email"`
	ApiToken  string  `json:"api_token"`
}

func makeLoggedUserResource(user *objects.LoggedUser) loggedUserResource {
	return loggedUserResource{
		Id:        user.Id(),
		FirstName: user.FirstName(),
		LastName:  user.LastName(),
		Email:     user.Email(),
		ApiToken:  user.ApiToken(),
	}
}
