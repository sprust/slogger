package errors

type Error interface {
	error
	GetInternalError() error
}

type moduleError struct {
	internal error
}

func Internal(err error) Error {
	if err == nil {
		return nil
	}

	return &moduleError{internal: err}
}

func (e *moduleError) GetInternalError() error {
	return e.internal
}

func (e *moduleError) Error() string {
	if e.internal == nil {
		return "trace_metric: unknown error"
	}

	return "trace_metric: internal error: " + e.internal.Error()
}
