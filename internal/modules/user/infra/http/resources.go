package userHttp

import (
	"strings"

	"slogger/internal/modules/user/internal/objects"
	"slogger/pkg/foundation/httpserver/resource"
)

type UserResource struct {
	resource.Base

	Id        int     `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     string  `json:"email"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func NewUserResource(raw *objects.RawUser) *UserResource {
	return &UserResource{
		Id:        raw.Id(),
		FirstName: raw.FirstName(),
		LastName:  raw.LastName(),
		Email:     maskEmail(raw.Email()),
		CreatedAt: resource.FormatDateTime(raw.CreatedAt()),
		UpdatedAt: resource.FormatDateTime(raw.UpdatedAt()),
	}
}

func maskEmail(email string) string {
	atPosition := strings.LastIndex(email, "@")

	local := email
	domain := ""
	if atPosition >= 0 {
		local = email[:atPosition]
		domain = email[atPosition:]
	}

	runes := []rune(local)
	visibleLength := 1
	if len(runes) > 2 {
		visibleLength = 2
	}
	if visibleLength > len(runes) {
		visibleLength = len(runes)
	}

	return string(runes[:visibleLength]) + "****" + domain
}
