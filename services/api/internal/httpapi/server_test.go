package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"agreements/api/internal/apigen"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func testLogs() (Logs, *bytes.Buffer, *bytes.Buffer) {
	app, access := &bytes.Buffer{}, &bytes.Buffer{}
	return Logs{
		App:    slog.New(slog.NewJSONHandler(app, nil)),
		Access: slog.New(slog.NewJSONHandler(access, nil)),
	}, app, access
}

func fixture[T any](t *testing.T, name string) T {
	t.Helper()
	f, err := os.Open("../../../../packages/shared/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var v T
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if err := d.Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestHealthMatchesSharedFixtures(t *testing.T) {
	for _, tc := range []struct {
		file   string
		err    error
		status int
	}{
		{"health.ok.json", nil, 200},
		{"health.degraded.json", errors.New("password=SECRET"), 503},
	} {
		logs, app, _ := testLogs()
		w := httptest.NewRecorder()
		New(fakeDB{tc.err}, disabledAuth(t), logs).ServeHTTP(w, httptest.NewRequest("GET", "/v1/health", nil))

		var got apigen.Health
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if want := fixture[apigen.Health](t, tc.file); w.Code != tc.status || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %d %+v, want %d %+v", w.Code, got, tc.status, want)
		}
		if strings.Contains(w.Body.String()+app.String(), "SECRET") {
			t.Fatal("dependency error leaked")
		}
	}
}

func TestErrorsFollowTheContract(t *testing.T) {
	logs, _, _ := testLogs()
	h := New(fakeDB{}, disabledAuth(t), logs)
	want := fixture[apigen.Error](t, "error.not_found.json")
	for _, tc := range []struct {
		method, path, code string
		status             int
	}{
		{"GET", "/missing", want.Code, 404},
		{"POST", "/v1/health", "method_not_allowed", 405},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		var got apigen.Error
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || got.Code != tc.code || len(got.RequestId) != 32 || got.RequestId != w.Header().Get("X-Request-Id") {
			t.Fatalf("%s %s: got %d %+v", tc.method, tc.path, w.Code, got)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("responses must not be cacheable")
		}
	}
}

func TestSecretsNeverReachLogs(t *testing.T) {
	logs, app, access := testLogs()
	secrets := []string{"INVITE-TOKEN-abc", "OTP-493817", "BEARER-xyz", "AGREEMENT-TEXT", "REQUEST-ID-INJECT"}
	r := httptest.NewRequest("POST", "/i/"+secrets[0]+"?code="+secrets[1], strings.NewReader(secrets[3]))
	r.Header.Set("Authorization", "Bearer "+secrets[2])
	r.Header.Set("X-Request-Id", secrets[4])
	New(fakeDB{}, disabledAuth(t), logs).ServeHTTP(httptest.NewRecorder(), r)
	for _, s := range secrets {
		if strings.Contains(app.String()+access.String(), s) {
			t.Errorf("%s leaked into logs", s)
		}
	}
}

func TestAccessLogIsSeparate(t *testing.T) {
	logs, app, access := testLogs()
	r := httptest.NewRequest("GET", "/v1/health", nil)
	r.RemoteAddr = "203.0.113.9:51423"
	r.Header.Set("X-Forwarded-For", "198.51.100.1")
	New(fakeDB{}, disabledAuth(t), logs).ServeHTTP(httptest.NewRecorder(), r)
	if !strings.Contains(access.String(), "203.0.113.9") || !strings.Contains(access.String(), "51423") {
		t.Fatal("access log lacks IP and source port")
	}
	if strings.Contains(app.String(), "203.0.113.9") {
		t.Fatal("IP leaked into the application log")
	}
	if strings.Contains(access.String(), "198.51.100.1") {
		t.Fatal("untrusted forwarding header was believed")
	}
}

func TestPanicIsRedacted(t *testing.T) {
	logs, app, _ := testLogs()
	w := httptest.NewRecorder()
	h := wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("AGREEMENT-TEXT") }), logs)
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 || strings.Contains(app.String()+w.Body.String(), "AGREEMENT-TEXT") {
		t.Fatal("panic was not redacted")
	}
}

// The agreement fixtures are what every client decodes; they must match the contract exactly.
func TestAgreementFixturesMatchTheContract(t *testing.T) {
	a := fixture[apigen.Agreement](t, "agreement.json")
	if len(a.Versions) != 2 || a.Versions[1].BaseId == nil || a.Events[0].Actor == nil {
		t.Fatalf("got %+v", a)
	}
	if list := fixture[apigen.AgreementList](t, "agreement.list.json"); len(list.Items) != 2 {
		t.Fatalf("got %+v", list)
	}
	if sent := fixture[apigen.SentAgreement](t, "agreement.sent.json"); sent.Invitation == nil {
		t.Fatalf("got %+v", sent)
	}
	if e := fixture[apigen.Error](t, "error.invalid_terms.json"); e.Fields == nil || len(*e.Fields) != 2 {
		t.Fatalf("got %+v", e)
	}
}
