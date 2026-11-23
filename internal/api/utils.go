package api

import (
	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

func (req *EnqueueRequest) Validate() error {
	if req == nil {
		return &ValidationError{
			Field:   "request",
			Message: "must not be nil",
		}
	}

	var mxAttempts int
	if req.MaxAttempts == nil {
		mxAttempts = req.defaultMaxAttempts
	} else {
		mxAttempts = *req.MaxAttempts
	}

	if req.Priority <= 0 || req.Priority > 3 {
		return &ValidationError{Field: "priority", Message: "must be a non-negative integer between 1 and 3"}
	}
	if mxAttempts <= 0 || mxAttempts > 20 {
		return &ValidationError{Field: "max_attempts", Message: "must be a positive integer between 1 and 20"}
	}
	if req.Endpoint == "" {
		return &ValidationError{Field: "endpoint", Message: "must not be empty"}
	}
	if req.IdempotencyKey == "" {
		return &ValidationError{Field: "idempotency_key", Message: "must not be empty"}
	}
	if req.Payload == nil {
		return &ValidationError{Field: "payload", Message: "must not be nil"}
	}
	return nil
}

func (req *EnqueueRequest) ToJob() queue.Job {
	return queue.Job{
		Priority:       req.Priority,
		MaxAttempts:    *req.MaxAttempts,
		Endpoint:       req.Endpoint,
		IdempotencyKey: req.IdempotencyKey,
		Payload:        req.Payload,
	}
}
