package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

type Dispatcher struct {
	job    queue.Job
	client *http.Client
}

type DispatcherError struct {
	JobID      string
	StatusCode int
	Body       string
	Err        error
}

type DispatchableJob struct {
	Priority       int             `json:"priority"`
	MaxAttempts    *int            `json:"max_attempts"` // Pointer to int to allow detection of whether it was set or not
	Endpoint       string          `json:"endpoint"`
	IdempotencyKey string          `json:"idempotency_key"`
	Payload        json.RawMessage `json:"payload"`
}

func (d *Dispatcher) Dispatch(ctx context.Context) error {
	djob := DispatchableJob{
		Priority:       d.job.Priority,
		MaxAttempts:    &d.job.MaxAttempts,
		Endpoint:       d.job.Endpoint,
		IdempotencyKey: d.job.IdempotencyKey,
		Payload:        d.job.Payload,
	}

	data, err := json.Marshal(djob)
	if err != nil {
		return &DispatcherError{
			JobID: d.job.ID.String(),
			Err:   err,
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.job.Endpoint, bytes.NewReader(json.RawMessage(data)))
	if err != nil {
		return &DispatcherError{
			JobID: d.job.ID.String(),
			Err:   err,
		}
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Job-ID", d.job.ID.String())
	req.Header.Set("Job-Idempotency-Key", d.job.IdempotencyKey)
	req.Header.Set("Job-Endpoint", d.job.Endpoint)

	resp, err := d.client.Do(req)
	if err != nil {
		return &DispatcherError{
			JobID: d.job.ID.String(),
			Err:   err,
		}
	}
	defer resp.Body.Close()
	// Ensure the body is consumed up to 60KB to allow connection reuse
	// the server shouldn't send more than 60KB of data for an error response, but we limit it just in case
	defer io.Copy(io.Discard, io.LimitReader(resp.Body, 60*1024))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		trBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096)) // Limit to 4KB for error message
		return &DispatcherError{
			JobID:      d.job.ID.String(),
			StatusCode: resp.StatusCode,
			Body:       string(trBody),
		}
	}

	return nil
}

func (e *DispatcherError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("Failed to dispatch job %s: %v", e.JobID, e.Err)
	}
	return fmt.Sprintf("Failed to dispatch job %s: %d - %s", e.JobID, e.StatusCode, e.Body)
}

func (e *DispatcherError) Unwrap() error {
	return e.Err
}

func NewDispatcher(job queue.Job, client *http.Client) *Dispatcher {
	return &Dispatcher{
		job:    job,
		client: client,
	}
}
