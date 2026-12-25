package userHttp

import (
	"strings"
	"time"

	"slogger/internal/modules/user/internal/objects"
)

const dateTimeFormat = "2006-01-02 15:04:05"

type userResource struct {
	Id        int     `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     string  `json:"email"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func makeUserResource(raw *objects.RawUser) userResource {
	return userResource{
		Id:        raw.Id(),
		FirstName: raw.FirstName(),
		LastName:  raw.LastName(),
		Email:     maskEmail(raw.Email()),
		CreatedAt: formatDateTime(raw.CreatedAt()),
		UpdatedAt: formatDateTime(raw.UpdatedAt()),
	}
}

func makeUserResources(items []*objects.RawUser) []userResource {
	resources := make([]userResource, 0, len(items))

	for _, item := range items {
		resources = append(resources, makeUserResource(item))
	}

	return resources
}

func formatDateTime(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.UTC().Format(dateTimeFormat)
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
