package api

import "encoding/json"

type ValidationError struct {
	Field   string
	Message string
}

func (err *ValidationError) Error() string {
	return err.Field + ": " + err.Message
}

type EnqueueRequest struct {
	Priority           int             `json:"priority"`
	MaxAttempts        *int            `json:"max_attempts"`
	Endpoint           string          `json:"endpoint"`
	IdempotencyKey     string          `json:"idempotency_key"`
	Payload            json.RawMessage `json:"payload"`
	defaultMaxAttempts int
}
