// Package httpapi is the HTTP edge of the API.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"agreements/api/internal/apigen"
)

// Version is the version reported by the health endpoint.
const Version = "0.1.0"

const readyTimeout = 2 * time.Second

// Pinger is the part of the database pool that health needs.
type Pinger interface {
	Ping(context.Context) error
}

// Logs keeps access records (IP and port) apart from application logs (decision D9).
type Logs struct {
	App    *slog.Logger
	Access *slog.Logger
}

type server struct {
	db Pinger
}

// New returns the complete handler, middleware included.
func New(db Pinger, logs Logs) http.Handler {
	return wrap(routes(db), logs)
}

func routes(db Pinger) *http.ServeMux {
	mux := http.NewServeMux()
	apigen.HandlerFromMux(&server{db: db}, mux)
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed.")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusNotFound, "not_found", "Resource not found.")
	})
	return mux
}

func (s *server) GetHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()

	body, code := apigen.Health{Status: "ok", Database: "up", Version: Version}, http.StatusOK
	if s.db.Ping(ctx) != nil {
		body.Status, body.Database, code = "degraded", "down", http.StatusServiceUnavailable
	}
	writeJSON(w, code, body)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is already sent, so a failed write only means the client went away.
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeJSON(w, status, apigen.Error{Code: code, Message: message, RequestId: requestID(r.Context())})
}
