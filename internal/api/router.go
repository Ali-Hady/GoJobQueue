package api

import (
	"net/http"
)

func NewRouter(handler *APIHandler) *http.ServeMux {
	router := http.NewServeMux()
	router.HandleFunc("POST /jobs", MakeHandler(handler.Enqueue, handler.logger))
	router.HandleFunc("GET /health", handler.HealthCheck)
	router.HandleFunc("POST /jobs/{job_id}/attempts/{attempt_number}/result", MakeHandler(handler.UpdateJob, handler.logger))

	return router
}
