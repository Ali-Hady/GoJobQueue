package api

import (
	"encoding/json"

	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

func (req *EnqueueRequest) SetDefaultValues() {
	if req.Payload == nil {
		req.Payload = json.RawMessage("{}") // Set to empty JSON object if not provided
	}

	if req.MaxAttempts == nil {
		req.MaxAttempts = &req.defaultMaxAttempts
	}
}

func (req *EnqueueRequest) Validate() error {
	if req == nil {
		return &ValidationError{
			Field:   "request",
			Message: "must not be nil",
		}
	}

	if req.Priority <= 0 || req.Priority > 3 {
		return &ValidationError{Field: "priority", Message: "must be a non-negative integer between 1 and 3"}
	}
	if *req.MaxAttempts <= 0 || *req.MaxAttempts > 20 {
		return &ValidationError{Field: "max_attempts", Message: "must be a positive integer between 1 and 20"}
	}
	if req.Endpoint == "" {
		return &ValidationError{Field: "endpoint", Message: "must not be empty"}
	}
	if req.IdempotencyKey == "" {
		return &ValidationError{Field: "idempotency_key", Message: "must not be empty"}
	}
	if !json.Valid(req.Payload) {
		return &ValidationError{Field: "payload", Message: "must be valid JSON"}
	}

	return nil
}

func (req *EnqueueRequest) ToJob() queue.Job {
	return queue.Job{
		Priority:       req.Priority,
		MaxAttempts:    *req.MaxAttempts, // ptr to int
		Endpoint:       req.Endpoint,
		IdempotencyKey: req.IdempotencyKey,
		Payload:        req.Payload,
	}
}
