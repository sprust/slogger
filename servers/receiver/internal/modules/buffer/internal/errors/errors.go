package errors

type Error interface {
	error
	GetInternalError() error
}

type bufferErrorImpl struct {
	internal error
}

func Internal(err error) Error {
	if err == nil {
		return nil
	}

	return &bufferErrorImpl{internal: err}
}

func (b *bufferErrorImpl) GetInternalError() error {
	return b.internal
}

func (b *bufferErrorImpl) Error() string {
	if b.internal == nil {
		return "buffer: unknown error"
	}

	return "buffer: internal error: " + b.internal.Error()
}
