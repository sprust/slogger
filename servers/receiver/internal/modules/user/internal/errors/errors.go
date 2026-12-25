package errors

import "fmt"

type Error interface {
	error
	IsNotFound() bool
	IsAlreadyExists() bool
	GetInternalError() error
}

type userErrorImpl struct {
	notFound      bool
	alreadyExists bool
	message       string
	internal      error
}

func NotFoundById(userId int) Error {
	return &userErrorImpl{
		notFound: true,
		message:  fmt.Sprintf("User [%d] not found", userId),
	}
}

func AlreadyExists(email string) Error {
	return &userErrorImpl{
		alreadyExists: true,
		message:       fmt.Sprintf("User with email [%s] already exists", email),
	}
}

func Internal(err error) Error {
	if err == nil {
		return nil
	}

	return &userErrorImpl{internal: err}
}

func (e *userErrorImpl) IsNotFound() bool {
	return e.notFound
}

func (e *userErrorImpl) IsAlreadyExists() bool {
	return e.alreadyExists
}

func (e *userErrorImpl) GetInternalError() error {
	return e.internal
}

func (e *userErrorImpl) Error() string {
	if e.message != "" {
		return e.message
	}

	if e.internal != nil {
		return "user: internal error: " + e.internal.Error()
	}

	return "user: unknown error"
}
