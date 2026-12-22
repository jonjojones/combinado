// Package httpapi is the HTTP edge of the API.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"agreements/api/internal/account"
	"agreements/api/internal/agreement"
	"agreements/api/internal/apigen"
	"agreements/api/internal/postgres"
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
	db         Pinger
	accounts   *account.Service
	app        *slog.Logger
	agreements *postgres.Agreements
	key        agreement.Key
}

// Option adds an optional part of the API.
type Option func(*server)

// New returns the complete handler, middleware included.
func New(db Pinger, accounts *account.Service, logs Logs, options ...Option) http.Handler {
	s := &server{db: db, accounts: accounts, app: logs.App}
	for _, o := range options {
		o(s)
	}
	return wrap(routes(s), logs)
}

func routes(s *server) *http.ServeMux {
	mux := http.NewServeMux()
	apigen.HandlerFromMux(s, mux)
	for path, allow := range map[string]string{
		"/v1/health":                          "GET, HEAD",
		"/v1/auth/email/challenges":           "POST",
		"/v1/auth/email/sessions":             "POST",
		"/v1/session":                         "GET, HEAD, DELETE",
		"/v1/agreements":                      "GET, HEAD, POST",
		"/v1/agreements/{agreementId}":        "GET, HEAD",
		"/v1/agreements/{agreementId}/drafts": "POST",
		"/v1/agreements/{agreementId}/versions/{versionId}/terms":    "PUT",
		"/v1/agreements/{agreementId}/versions/{versionId}/send":     "POST",
		"/v1/agreements/{agreementId}/versions/{versionId}/accept":   "POST",
		"/v1/agreements/{agreementId}/versions/{versionId}/decline":  "POST",
		"/v1/agreements/{agreementId}/versions/{versionId}/withdraw": "POST",
		"/v1/agreements/{agreementId}/invitation":                    "POST",
		"/v1/agreements/{agreementId}/block":                         "PUT, DELETE",
		"/v1/agreements/{agreementId}/reports":                       "POST",
		"/v1/invitations/{token}":                                    "GET, HEAD",
		"/v1/invitations/{token}/challenges":                         "POST",
		"/v1/invitations/{token}/reports":                            "POST",
	} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", allow)
			writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed.")
		})
	}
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
