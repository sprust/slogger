package dispatcher

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// DefaultBackoff returns the default stepped retry backoff schedule (10s, 60s, 300s).
func DefaultBackoff() []time.Duration {
	return []time.Duration{
		10 * time.Second,
		60 * time.Second,
		300 * time.Second,
	}
}

// FixedBackoff builds a constant single-step retry delay schedule.
func FixedBackoff(delay time.Duration) []time.Duration {
	if delay < 0 {
		delay = 0
	}

	return []time.Duration{delay}
}

// ExponentialBackoff builds an exponential retry schedule (initial, initial*2, ...)
// of length steps, optionally capped at maxDelay when maxDelay > 0.
func ExponentialBackoff(initial time.Duration, steps int, maxDelay time.Duration) []time.Duration {
	if steps <= 0 || initial <= 0 {
		return []time.Duration{}
	}

	result := make([]time.Duration, 0, steps)
	current := initial

	for range steps {
		if maxDelay > 0 && current > maxDelay {
			current = maxDelay
		}

		result = append(result, current)

		if current > math.MaxInt64/2 {
			if maxDelay > 0 {
				current = maxDelay
			} else {
				current = time.Duration(math.MaxInt64)
			}

			continue
		}

		current *= 2
	}

	return result
}

// ComputeRetryDelay returns the delay before the next attempt after a 1-based failed attempt.
// When attempt exceeds len(backoff), the last step is reused (matching Laravel's backoff array).
func ComputeRetryDelay(attempt int, backoff []time.Duration) time.Duration {
	if len(backoff) == 0 {
		return 0
	}

	idx := attempt - 1
	if idx < 0 {
		idx = 0
	}

	if idx >= len(backoff) {
		idx = len(backoff) - 1
	}

	if backoff[idx] < 0 {
		return 0
	}

	return backoff[idx]
}

func cloneBackoff(delays []time.Duration) []time.Duration {
	if delays == nil {
		return nil
	}

	copied := make([]time.Duration, len(delays))
	for i, d := range delays {
		if d < 0 {
			copied[i] = 0
		} else {
			copied[i] = d
		}
	}

	return copied
}

type retryAfterError struct {
	delay time.Duration
	err   error
}

func (e *retryAfterError) Error() string {
	return e.err.Error()
}

func (e *retryAfterError) Unwrap() error {
	return e.err
}

// RetryAfter marks an error as retriable with an explicit delay (e.g. HTTP 429 Retry-After),
// overriding the static backoff schedule while still respecting max_attempts.
func RetryAfter(delay time.Duration, err error) error {
	if delay < 0 {
		delay = 0
	}

	if err == nil {
		err = fmt.Errorf("retry requested after %s", delay)
	}

	return &retryAfterError{
		delay: delay,
		err:   err,
	}
}

// RetryAfterDelay extracts the explicit retry delay when err (or a wrapped cause) came from RetryAfter.
func RetryAfterDelay(err error) (time.Duration, bool) {
	if err == nil {
		return 0, false
	}

	var target *retryAfterError
	if !errors.As(err, &target) {
		return 0, false
	}

	return target.delay, true
}

// FailureDecision tells the queue worker how to handle a failed job execution.
type FailureDecision struct {
	permanent  bool
	retryAfter time.Duration
}

// FailPermanently routes the message straight to the dead-letter queue without retries.
func FailPermanently() *FailureDecision {
	return &FailureDecision{permanent: true}
}

// FailWithRetryAfter schedules the next retry after delay (still bounded by max_attempts).
func FailWithRetryAfter(delay time.Duration) *FailureDecision {
	if delay < 0 {
		delay = 0
	}

	return &FailureDecision{retryAfter: delay}
}

func (d *FailureDecision) IsPermanent() bool {
	return d.permanent
}

func (d *FailureDecision) RetryAfter() time.Duration {
	return d.retryAfter
}

// ErrorClassifier maps module-specific domain errors into worker retry/DLQ decisions
// (analogous to httpserver.ErrorMapper for HTTP handlers).
type ErrorClassifier func(err error) (*FailureDecision, bool)
