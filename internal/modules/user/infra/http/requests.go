package userHttp

import "strings"

type createUserRequest struct {
	FirstName string  `json:"first_name" validate:"required,min=1,max=255"`
	LastName  *string `json:"last_name" validate:"omitempty,max=255"`
	Email     string  `json:"email" validate:"required,email,max=255"`
	Password  string  `json:"password" validate:"required,min=8,max=10"`
}

type updateUserRequest struct {
	Id        int     `path:"id" json:"-"`
	FirstName string  `json:"first_name" validate:"required,min=1,max=255"`
	LastName  *string `json:"last_name" validate:"omitempty,max=255"`
}

func normalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
