package errors

type Error interface {
	error
	IsNotFound() bool
	GetNotFoundToken() string
	GetInternalError() error
}

type serviceErrorImpl struct {
	notFound        bool
	notFoundByToken string
	internal        error
}

func NotFoundByToken(token string) Error {
	return &serviceErrorImpl{
		notFound:        true,
		notFoundByToken: token,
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

func (s *serviceErrorImpl) GetNotFoundToken() string {
	return s.notFoundByToken
}

func (s *serviceErrorImpl) GetInternalError() error {
	return s.internal
}

func (s *serviceErrorImpl) Error() string {
	if s.notFound {
		if s.notFoundByToken == "" {
			return "service: not found by empty token"
		}

		return "service: not found by token"
	}

	if s.internal != nil {
		return "service: internal error: " + s.internal.Error()
	}

	return "service: unknown error"
}
