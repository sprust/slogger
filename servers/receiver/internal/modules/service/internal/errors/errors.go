package errors

import "fmt"

type Error interface {
	error
	IsNotFound() bool
	IsAlreadyExists() bool
	IsSortMismatch() bool
	GetNotFoundToken() string
	GetInternalError() error
}

type serviceErrorImpl struct {
	notFound        bool
	notFoundByToken string
	alreadyExists   bool
	sortMismatch    bool
	message         string
	internal        error
}

func NotFoundByToken(token string) Error {
	message := "service: not found by token"
	if token == "" {
		message = "service: not found by empty token"
	}

	return &serviceErrorImpl{
		notFound:        true,
		notFoundByToken: token,
		message:         message,
	}
}

func NotFoundById(serviceId int) Error {
	return &serviceErrorImpl{
		notFound: true,
		message:  fmt.Sprintf("Service [%d] not found", serviceId),
	}
}

func AlreadyExists(name string) Error {
	return &serviceErrorImpl{
		alreadyExists: true,
		message:       fmt.Sprintf("Service with name [%s] already exists", name),
	}
}

func SortMismatch() Error {
	return &serviceErrorImpl{
		sortMismatch: true,
		message:      "The sorted ids must be the ids of all services, each once",
	}
}

func Internal(err error) Error {
	if err == nil {
		return nil
	}

	return &serviceErrorImpl{internal: err}
}

func (s *serviceErrorImpl) IsNotFound() bool {
	return s.notFound
}

func (s *serviceErrorImpl) IsAlreadyExists() bool {
	return s.alreadyExists
}

func (s *serviceErrorImpl) IsSortMismatch() bool {
	return s.sortMismatch
}

func (s *serviceErrorImpl) GetNotFoundToken() string {
	return s.notFoundByToken
}

func (s *serviceErrorImpl) GetInternalError() error {
	return s.internal
}

func (s *serviceErrorImpl) Error() string {
	if s.message != "" {
		return s.message
	}

	if s.internal != nil {
		return "service: internal error: " + s.internal.Error()
	}

	return "service: unknown error"
}
