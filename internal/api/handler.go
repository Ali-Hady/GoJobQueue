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
	config config.Engine
}

func NewAPIHandler(q queue.JobQueue, logger *slog.Logger, config config.Engine) *APIHandler {
	return &APIHandler{
		queue:  q,
		logger: logger,
		config: config,
	}
}

func (h *APIHandler) Enqueue(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1*1024*1024) // Limit request body to 1MB
	var job EnqueueRequest

	h.logger.Info("Service Recieved an Enqueue Request", "src", r.RemoteAddr)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // Disallow unknown fields in the JSON payload

	if err := dec.Decode(&job); err != nil {
		var mxErr *http.MaxBytesError
		if errors.Is(err, io.EOF) {
			h.logger.Error("Error on decoding json: empty req", "error", err)
			http.Error(w, "Request body must not be empty", http.StatusBadRequest)
			return
		} else if errors.As(err, &mxErr) {
			h.logger.Error("Error on decoding json: req too large", "error", err)
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}

		h.logger.Error("Error on decoding json: request payload invalid", "error", err)
		http.Error(w, "Invalid request payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		var mxErr *http.MaxBytesError
		if errors.As(err, &mxErr) {
			h.logger.Error("Error on decoding json: req too large", "error", err)
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}

		h.logger.Error("Error on decoding json: multiple json objects", "error", err)
		http.Error(w, "Request body must contain only one JSON value", http.StatusBadRequest)
		return
	}

	job.defaultMaxAttempts = h.config.DefaultMaxAttempts

	job.SetDefaultValues()

	if err := job.Validate(); err != nil {
		h.logger.Error("Validation error", "error", err)
		http.Error(w, "Validation error: "+err.Error(), http.StatusBadRequest)
		return
	} else {
		h.logger.Info("Job is valid",
			"src", r.RemoteAddr, "idempotency-key", job.IdempotencyKey, "endpoint", job.Endpoint,
			"payload", job.Payload)
	}

	id, err := h.queue.Enqueue(r.Context(), job.ToJob())
	if err != nil {
		h.logger.Error("Failed to enqueue job", "error", err)
		http.Error(w, "Failed to enqueue job", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"job_id": id.String(),
	})
}

func (h *APIHandler) UpdateJob(w http.ResponseWriter, r *http.Request) {
	var req JobUpdateRequest

	jobID, err := uuid.Parse(r.PathValue("job_id"))
	if err != nil {
		http.Error(w, "Invalid job_id in URL", http.StatusBadRequest)
		return
	}

	attemptNumber, err := strconv.Atoi(r.PathValue("attempt_number"))
	if err != nil {
		http.Error(w, "Invalid attempt_number in URL", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1*1024*1024)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}

		h.logger.Error("Failed to decode request body", "error", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "Request must contain exactly one JSON value", http.StatusBadRequest)
		return
	}

	if err := req.Validate(jobID); err != nil {
		http.Error(w, "Validation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.queue.WriteBack(r.Context(), req.ToWBArgs(jobID, attemptNumber)); err != nil {
		if errors.Is(err, queue.StaleWriteBackErr) {
			h.logger.Warn("Stale write-back attempt", "error", err)
			http.Error(w, "Stale write-back attempt", http.StatusConflict)
			return
		}

		h.logger.Error("Failed to update job", "error", err)
		http.Error(w, "Failed to update job", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *APIHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}
