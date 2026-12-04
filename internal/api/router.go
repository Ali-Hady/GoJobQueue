package api

import (
	"net/http"
)

func NewRouter(handler *APIHandler) *http.ServeMux {
	router := http.NewServeMux()
	router.HandleFunc("POST /jobs", handler.Enqueue)
	router.HandleFunc("GET /health", handler.HealthCheck)
	router.HandleFunc("POST /jobs/{job_id}/attempts/{attempt_number}/result", handler.UpdateJob)

	return router
}
