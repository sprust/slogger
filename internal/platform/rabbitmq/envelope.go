package rabbitmq

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	"slogger/pkg/foundation/dispatcher"
)

type Envelope struct {
	Id            string          `json:"id"`
	Name          string          `json:"name"`
	Version       int             `json:"version"`
	Queue         string          `json:"queue"`
	Attempt       int             `json:"attempt"`
	MaxAttempts   int             `json:"max_attempts"`
	BackoffMillis []int64         `json:"backoff_ms,omitempty"`
	CreatedAt     string          `json:"created_at"`
	Payload       json.RawMessage `json:"payload"`
}

func NewEnvelopeFromPublishRequest(req *dispatcher.PublishRequest) *Envelope {
	version := req.Version()
	if version <= 0 {
		version = dispatcher.DefaultJobVersion
	}

	maxAttempts := req.MaxAttempts()
	if maxAttempts <= 0 {
		maxAttempts = dispatcher.DefaultMaxAttempts
	}

	rawBackoff := req.Backoff()
	backoffMs := make([]int64, 0, len(rawBackoff))
	for _, d := range rawBackoff {
		backoffMs = append(backoffMs, d.Milliseconds())
	}

	payload := req.Payload()
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}

	return &Envelope{
		Id:            generateEnvelopeId(),
		Name:          req.JobName(),
		Version:       version,
		Queue:         req.QueueName(),
		Attempt:       1,
		MaxAttempts:   maxAttempts,
		BackoffMillis: backoffMs,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339Nano),
		Payload:       payload,
	}
}

func (e *Envelope) Backoff() []time.Duration {
	if len(e.BackoffMillis) == 0 {
		return nil
	}

	result := make([]time.Duration, len(e.BackoffMillis))
	for i, ms := range e.BackoffMillis {
		if ms > 0 {
			result[i] = time.Duration(ms) * time.Millisecond
		}
	}

	return result
}

func (e *Envelope) NextRetryDelay() time.Duration {
	return dispatcher.ComputeRetryDelay(e.Attempt, e.Backoff())
}

func (e *Envelope) NextAttempt() *Envelope {
	copied := *e
	copied.Attempt = e.Attempt + 1
	if len(e.BackoffMillis) > 0 {
		copied.BackoffMillis = append([]int64(nil), e.BackoffMillis...)
	}

	return &copied
}

func generateEnvelopeId() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])

	return hex.EncodeToString(raw[:])
}
