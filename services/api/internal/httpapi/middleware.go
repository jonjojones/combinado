package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"time"
)

type requestIDKey struct{}

func requestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// wrap never logs a raw path, query, header, body, panic value or error text:
// any of them can carry an invitation token, a code or agreement content.
func wrap(next http.Handler, logs Logs) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		var b [16]byte
		_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error
		id := hex.EncodeToString(b[:])
		// The request ID is always ours: a caller-supplied one could smuggle data into logs.
		r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id))

		h := w.Header()
		h.Set("X-Request-Id", id)
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")

		rec := &recorder{ResponseWriter: w}
		defer func() {
			if recover() != nil {
				logs.App.Error("panic recovered", "request_id", id)
				if rec.status == 0 {
					writeError(rec, r, http.StatusInternalServerError, "internal", "Something went wrong.")
				}
			}
			route := r.Pattern // the registered pattern, never the raw path
			if route == "" {
				route = "unmatched"
			}
			logs.App.Info("request", "request_id", id, "route", route, "status", rec.status,
				"duration_ms", time.Since(start).Milliseconds())

			// Forwarding headers are untrusted until a hosting edge is chosen.
			if ip, port, err := net.SplitHostPort(r.RemoteAddr); err == nil {
				logs.Access.Info("access", "ip", ip, "port", port)
			}
		}()
		next.ServeHTTP(rec, r)
	})
}
