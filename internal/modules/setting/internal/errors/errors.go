package errors

import "fmt"

type Error interface {
	error
	IsUnknownKey() bool
	IsOutOfRange() bool
	GetInternalError() error
}

type settingErrorImpl struct {
	unknownKey bool
	outOfRange bool
	message    string
	internal   error
}

func UnknownKey(key string) Error {
	return &settingErrorImpl{
		unknownKey: true,
		message:    fmt.Sprintf("Setting [%s] not found", key),
	}
}

func OutOfRange(envName string, min int, max int, value int) Error {
	return &settingErrorImpl{
		outOfRange: true,
		message:    fmt.Sprintf("%s must be from %d to %d, got %d", envName, min, max, value),
	}
}

func Internal(err error) Error {
	if err == nil {
		return nil
	}

	return &settingErrorImpl{internal: err}
}

func (e *settingErrorImpl) IsUnknownKey() bool {
	return e.unknownKey
}

func (e *settingErrorImpl) IsOutOfRange() bool {
	return e.outOfRange
}

func (e *settingErrorImpl) GetInternalError() error {
	return e.internal
}

func (e *settingErrorImpl) Error() string {
	if e.message != "" {
		return e.message
	}

	if e.internal != nil {
		return "setting: internal error: " + e.internal.Error()
	}

	return "setting: unknown error"
}
