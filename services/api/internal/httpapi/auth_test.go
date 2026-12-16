package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"agreements/api/internal/account"
	"agreements/api/internal/apigen"
)

func disabledAuth(t *testing.T) *account.Service {
	t.Helper()
	s, err := account.NewService(nil, nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAuthRefusesWithoutEchoing(t *testing.T) {
	const challenges, sessions = "/v1/auth/email/challenges", "/v1/auth/email/sessions"
	const jsonType = "application/json"
	for _, tc := range []struct {
		method, path, media, body string
		status                    int
		code                      string
	}{
		{"POST", challenges, "text/plain", `{"email":"PRIVATE@example.com"}`, 400, "invalid_request"},
		{"POST", challenges, "application/x-www-form-urlencoded", "email=PRIVATE", 400, "invalid_request"},
		{"POST", challenges, jsonType, `{"email":"PRIVATE","cpf":"PRIVATE"}`, 400, "invalid_request"},
		{"POST", challenges, jsonType, `{"email":"PRIVATE"} {"email":"PRIVATE"}`, 400, "invalid_request"},
		{"POST", challenges, jsonType, `{"email":"` + strings.Repeat("PRIVATE", 1000) + `"}`, 400, "invalid_request"},
		{"POST", challenges, jsonType, `{"email":"PRIVATE@example.com"}`, 503, "sign_in_unavailable"},
		{"POST", sessions, jsonType, `{"challenge_id":"PRIVATE","code":"PRIVATE"}`, 503, "sign_in_unavailable"},
		{"GET", "/v1/session", "", "", 401, "unauthenticated"},
		{"DELETE", "/v1/session", "", "", 401, "unauthenticated"},
		{"GET", challenges, "", "", 405, "method_not_allowed"},
		{"GET", sessions, "", "", 405, "method_not_allowed"},
		{"POST", "/v1/session", "", "", 405, "method_not_allowed"},
	} {
		logs, app, access := testLogs()
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.media)
		r.Header.Set("Authorization", "Bearer PRIVATE")
		w := httptest.NewRecorder()
		New(fakeDB{}, disabledAuth(t), logs).ServeHTTP(w, r)

		var got apigen.Error
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || got.Code != tc.code {
			t.Errorf("%s %s: got %d %s, want %d %s", tc.method, tc.path, w.Code, got.Code, tc.status, tc.code)
		}
		if strings.Contains(w.Body.String()+app.String()+access.String(), "PRIVATE") {
			t.Errorf("%s %s echoed the input", tc.method, tc.path)
		}
	}
}

func TestAuthFixturesDecode(t *testing.T) {
	if c := fixture[apigen.Challenge](t, "auth.challenge.json"); c.ExpiresInSeconds != int(account.CodeTTL.Seconds()) {
		t.Fatal("fixture disagrees with the code lifetime")
	}
	if fixture[apigen.CreatedSession](t, "auth.created_session.json").Session != fixture[apigen.Session](t, "auth.session.json") {
		t.Fatal("fixtures disagree")
	}
}
