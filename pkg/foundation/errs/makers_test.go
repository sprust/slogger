package errs

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTheWrappedErrorCanStillBeFound(t *testing.T) {
	wrapped := Err(Err(context.Canceled))

	if !errors.Is(wrapped, context.Canceled) {
		t.Fatalf("errors.Is lost context.Canceled through Err: %v", wrapped)
	}
}

func TestErrDoesNotPanicWhenSuffixPrecedesPrefix(t *testing.T) {
	weird := errors.New("before" + traceSuffix + "middle" + tracePrefix + "after")

	wrapped := Err(weird)
	if wrapped == nil || !strings.Contains(wrapped.Error(), tracePrefix) {
		t.Fatalf("unexpected wrapped error: %v", wrapped)
	}
}
