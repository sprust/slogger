package authHttp

import (
	"slogger/internal/modules/auth/internal/objects"
	"slogger/pkg/foundation/httpserver/resource"
)

type LoggedUserResource struct {
	resource.Base

	Id        int     `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     string  `json:"email"`
	ApiToken  string  `json:"api_token"`
}

func NewLoggedUserResource(user *objects.LoggedUser) *LoggedUserResource {
	return &LoggedUserResource{
		Id:        user.Id(),
		FirstName: user.FirstName(),
		LastName:  user.LastName(),
		Email:     user.Email(),
		ApiToken:  user.ApiToken(),
	}
}
