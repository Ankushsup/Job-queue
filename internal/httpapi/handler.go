package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"jobqueue/internal/job"
)

// Handler serves the JobQueue HTTP endpoints.
type Handler struct{}

// NewHandler creates an HTTP Handler for the JobQueue API.
func NewHandler() *Handler {
	return &Handler{}
}

// Routes registers all JobQueue HTTP endpoints and wraps them with request logging.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.handleHealthz)
	mux.HandleFunc("POST /jobs", h.handleCreateJob)

	return loggingMiddleware(mux)
}

func (h *Handler) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleCreateJob handles POST /jobs:
//   - Decodes JSON body into job.CreateRequest and validates Type != "".
//   - Builds a pending job.Job and returns 202 Accepted with the created job.
func (h *Handler) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var req job.CreateRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Type == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid type is required"})
		return
	}

	created := job.Job{
		ID:        "job-1",
		Type:      req.Type,
		Payload:   req.Payload,
		Status:    job.StatusPending,
		CreatedAt: time.Now().UTC(),
	}
	writeJSON(w, http.StatusAccepted, created)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"took", time.Since(start).Round(time.Millisecond),
		)
	})
}
