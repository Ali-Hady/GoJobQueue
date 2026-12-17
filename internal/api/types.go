package api

import (
	"encoding/json"
	"net/http"

	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

type ValidationError struct {
	Field   string
	Message string
}

func (err *ValidationError) Error() string {
	return err.Field + ": " + err.Message
}

type EnqueueRequest struct {
	Priority           int             `json:"priority" validate:"required,min=1,max=3"`
	MaxAttempts        *int            `json:"max_attempts" validate:"min=1,max=20"` // Pointer to int to allow detection of whether it was set or not
	Endpoint           string          `json:"endpoint" validate:"required"`
	IdempotencyKey     string          `json:"idempotency_key" validate:"required"`
	Payload            json.RawMessage `json:"payload"`
	defaultMaxAttempts int
}

type JobUpdateRequest struct {
	ResultState     queue.JobState `json:"result_state" validate:"required,oneof=succeeded failed"`
	Outcome         queue.Outcome  `json:"outcome" validate:"required,oneof=succeeded failed"`
	HandlerResponse *string        `json:"handler_response" validate:"required"`
}

type APIError struct {
	Status        int    `json:"-"`
	Message       string `json:"error"`
	LoggerMessage string `json:"-"`
	Err           error  `json:"-"`
}

func (e *APIError) Error() string {
	return e.Message
}

type AppHandler func(w http.ResponseWriter, r *http.Request) error
