package errors

type Error interface {
	error
	IsAuthenticationFailed() bool
	GetInternalError() error
}

type authErrorImpl struct {
	authenticationFailed bool
	message              string
	internal             error
}

func AuthenticationFailed() Error {
	return &authErrorImpl{
		authenticationFailed: true,
		message:              "Authentication failed",
	}
}

func Internal(err error) Error {
	if err == nil {
		return nil
	}

	return &authErrorImpl{internal: err}
}

func (e *authErrorImpl) IsAuthenticationFailed() bool {
	return e.authenticationFailed
}

func (e *authErrorImpl) GetInternalError() error {
	return e.internal
}

func (e *authErrorImpl) Error() string {
	if e.message != "" {
		return e.message
	}

	if e.internal != nil {
		return "auth: internal error: " + e.internal.Error()
	}

	return "auth: unknown error"
}
