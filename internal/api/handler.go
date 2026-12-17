package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"uuid"

	"github.com/Ali-Hady/GoJobQueue/internal/config"
	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

type APIHandler struct {
	queue  queue.JobQueue
	logger *slog.Logger
	config config.APIHandlerConfig
}

func NewAPIHandler(q queue.JobQueue, logger *slog.Logger, config config.APIHandlerConfig) *APIHandler {
	return &APIHandler{
		queue:  q,
		logger: logger,
		config: config,
	}
}

func MakeHandler(h AppHandler, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			var e *APIError
			if errors.As(err, &e) {
				logger.Error(e.LoggerMessage, "Status Code", e.Status, "Error", e.Err)
				if err := writeJSON(w, e.Status, e); err != nil {
					logger.Error("Error writing or marshalling json", "error", err)
					http.Error(w, "Error Occurred", http.StatusInternalServerError)
				}
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if _, err := w.Write(data); err != nil {
		return err
	}

	return nil
}

func decodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var dst T
	r.Body = http.MaxBytesReader(w, r.Body, 1*1024*1024) // Limit request body to 1MB

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // Disallow unknown fields in the JSON payload

	if err := dec.Decode(&dst); err != nil {
		var mxErr *http.MaxBytesError
		if errors.Is(err, io.EOF) {
			return dst, &APIError{
				Status:        http.StatusBadRequest,
				Message:       "Request body must not be empty",
				LoggerMessage: "Error on decoding json: empty req",
				Err:           err,
			}
		} else if errors.As(err, &mxErr) {
			return dst, &APIError{
				Status:        http.StatusRequestEntityTooLarge,
				Message:       "Request body too large",
				LoggerMessage: "Error on decoding json: req too large",
				Err:           err,
			}
		}

		return dst, &APIError{
			Status:        http.StatusBadRequest,
			Message:       "Invalid request payload: " + err.Error(),
			LoggerMessage: "Error on decoding json: request payload invalid",
			Err:           err,
		}
	}

	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		var mxErr *http.MaxBytesError
		if errors.As(err, &mxErr) {
			return dst, &APIError{
				Status:        http.StatusRequestEntityTooLarge,
				Message:       "Request body too large",
				LoggerMessage: "Error on decoding json: req too large",
				Err:           err,
			}
		}

		return dst, &APIError{
			Status:        http.StatusBadRequest,
			Message:       "Request body must contain only one JSON value",
			LoggerMessage: "Error on decoding json: multiple json objects",
			Err:           err,
		}
	}

	return dst, nil
}

func (h *APIHandler) Enqueue(w http.ResponseWriter, r *http.Request) error {
	h.logger.Info("Service Recieved an Enqueue Request", "src", r.RemoteAddr)
	job, err := decodeJSON[EnqueueRequest](w, r)
	if err != nil {
		return err
	}

	job.defaultMaxAttempts = h.config.DefaultMaxAttempts

	job.SetDefaultValues()
	if err := job.Validate(h.config.AllowLocalHosts, h.config.AllowAllPorts); err != nil {
		return &APIError{
			Status:        http.StatusBadRequest,
			Message:       "Validation error: " + err.Error(),
			LoggerMessage: "Validation error",
			Err:           err,
		}
	} else {
		h.logger.Info("Job is valid",
			"src", r.RemoteAddr, "idempotency-key", job.IdempotencyKey, "endpoint", job.Endpoint,
			"payload", job.Payload)
	}

	id, err := h.queue.Enqueue(r.Context(), job.ToJob())
	if err != nil {
		return &APIError{
			Status:        http.StatusInternalServerError,
			Message:       "Failed to enqueue job",
			LoggerMessage: "Failed to enqueue job",
			Err:           err,
		}
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"job_id": id.String(),
	})

	return nil
}

func (h *APIHandler) UpdateJob(w http.ResponseWriter, r *http.Request) error {
	jobID, err := uuid.Parse(r.PathValue("job_id"))
	if err != nil {
		return &APIError{
			Status:        http.StatusBadRequest,
			Message:       "Invalid job_id in URL",
			LoggerMessage: "Invalid job_id in URL",
			Err:           err,
		}
	}

	attemptNumber, err := strconv.Atoi(r.PathValue("attempt_number"))
	if err != nil {
		return &APIError{
			Status:        http.StatusBadRequest,
			Message:       "Invalid attempt_number in URL",
			LoggerMessage: "Invalid attempt_number in URL",
			Err:           err,
		}
	}

	req, derr := decodeJSON[JobUpdateRequest](w, r)
	if derr != nil {
		return derr
	}

	if err := req.Validate(jobID); err != nil {
		return &APIError{
			Status:        http.StatusBadRequest,
			Message:       "Validation error: " + err.Error(),
			LoggerMessage: "Validation error: " + err.Error(),
			Err:           err,
		}
	}

	if err := h.queue.WriteBack(r.Context(), req.ToWBArgs(jobID, attemptNumber)); err != nil {
		if errors.Is(err, queue.StaleWriteBackErr) {
			return &APIError{
				Status:        http.StatusConflict,
				Message:       "Stale write-back attempt",
				LoggerMessage: "Stale write-back attempt",
				Err:           err,
			}
		}

		return &APIError{
			Status:        http.StatusInternalServerError,
			Message:       "Failed to update job",
			LoggerMessage: "Failed to update job",
			Err:           err,
		}
	}

	writeJSON(w, http.StatusNoContent, nil)

	return nil
}

func (h *APIHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}
