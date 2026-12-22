package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"agreements/api/internal/account"
	"agreements/api/internal/apigen"
)

// Sign-in bodies are tiny. Anything larger is not one.
const maxAuthBody = 4 << 10

func (s *server) CreateEmailChallenge(w http.ResponseWriter, r *http.Request) {
	var body apigen.EmailChallengeRequest
	if !readJSON(w, r, &body) {
		return
	}
	id, err := s.accounts.Start(r.Context(), body.Email)
	if err != nil {
		s.authError(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, apigen.Challenge{
		ChallengeId:      string(id),
		ExpiresInSeconds: int(account.CodeTTL / time.Second),
		ResendInSeconds:  int(account.ResendAfter / time.Second),
	})
}

func (s *server) CreateSession(w http.ResponseWriter, r *http.Request) {
	var body apigen.CreateSessionRequest
	if !readJSON(w, r, &body) {
		return
	}
	token, session, err := s.accounts.Finish(r.Context(), account.ID(body.ChallengeId), body.Code)
	if err != nil {
		s.authError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, apigen.CreatedSession{Token: token, Session: sessionBody(session)})
}

func (s *server) GetSession(w http.ResponseWriter, r *http.Request) {
	session, err := s.accounts.Session(r.Context(), bearer(r))
	if err != nil {
		s.authError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionBody(session))
}

func (s *server) RevokeSession(w http.ResponseWriter, r *http.Request) {
	if err := s.accounts.SignOut(r.Context(), bearer(r)); err != nil {
		s.authError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Whole seconds: the Swift client's standard date decoder rejects fractions.
func sessionBody(s account.Session) apigen.Session {
	return apigen.Session{
		AccountId:       string(s.AccountID),
		VerifiedChannel: apigen.ChannelKind(s.Channel),
		VerifiedAt:      s.VerifiedAt.UTC().Truncate(time.Second),
		ExpiresAt:       s.ExpiresAt.UTC().Truncate(time.Second),
	}
}

func bearer(r *http.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return token
}

// readJSON takes one small JSON object of known fields. Its errors never echo the input.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	return readJSONLimit(w, r, v, maxAuthBody)
}

func readJSONLimit(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err == nil && media == "application/json" {
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
		d.DisallowUnknownFields()
		if d.Decode(v) == nil && errors.Is(d.Decode(&struct{}{}), io.EOF) {
			return true
		}
	}
	writeError(w, r, http.StatusBadRequest, "invalid_request", "The request is invalid.")
	return false
}

func (s *server) authError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, account.ErrInvalidEmail):
		writeError(w, r, http.StatusBadRequest, "invalid_email", "The email address is invalid.")
	case errors.Is(err, account.ErrInvalidCode):
		writeError(w, r, http.StatusUnauthorized, "invalid_code", "The code is incorrect or expired.")
	case errors.Is(err, account.ErrUnauthenticated):
		writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
	case errors.Is(err, account.ErrTooManyRequests):
		writeError(w, r, http.StatusTooManyRequests, "too_many_requests", "Too many requests.")
	case errors.Is(err, account.ErrUnavailable):
		writeError(w, r, http.StatusServiceUnavailable, "sign_in_unavailable", "Sign-in is unavailable.")
	default:
		// The request ID is enough to correlate. The error text stays out of the log.
		s.app.Error("auth failed", "request_id", requestID(r.Context()))
		writeError(w, r, http.StatusInternalServerError, "internal", "Something went wrong.")
	}
}
