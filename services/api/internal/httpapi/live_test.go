package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"agreements/api/internal/account"
	"agreements/api/internal/agreement"
	"agreements/api/internal/apigen"
	"agreements/api/internal/postgres"
)

// These tests need PostgreSQL: make db db-test-create db-test. They add synthetic rows.

type mailbox struct{ code string }

func (m *mailbox) Accepts(e account.Email) bool { return strings.HasSuffix(e.Reveal(), "@example.com") }
func (m *mailbox) NewCode() (string, error) {
	code, err := account.RandomCode()
	m.code = code
	return code, err
}
func (m *mailbox) Send(context.Context, account.Email, string) error { return nil }

type live struct {
	t        *testing.T
	ctx      context.Context
	pool     *pgxpool.Pool
	mail     *mailbox
	auth     *account.Service
	h        http.Handler
	app, acc bytes.Buffer
}

func newLive(t *testing.T) *live {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; run make db-test")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil || !strings.HasSuffix(cfg.ConnConfig.Database, "_test") {
		t.Fatal("TEST_DATABASE_URL must name a database ending in _test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	l := &live{t: t, ctx: ctx, pool: pool, mail: &mailbox{}}
	l.auth, err = account.NewService(postgres.NewAccounts(pool), l.mail, "test", []byte(strings.Repeat("a", 32)))
	if err != nil {
		t.Fatal(err)
	}
	l.auth.Limits.TotalPerHour = 1_000_000 // rows of earlier test runs stay in this database
	key, err := agreement.NewKey("test", []byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	l.h = New(pool, l.auth, Logs{
		App:    slog.New(slog.NewJSONHandler(&l.app, nil)),
		Access: slog.New(slog.NewJSONHandler(&l.acc, nil)),
	}, Agreements(postgres.NewAgreements(pool), key))
	return l
}

// call checks the status and decodes the answer into out, if given.
func (l *live) call(method, path, body, token string, want int, out any) {
	l.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	l.h.ServeHTTP(w, r)
	if w.Code != want {
		l.t.Fatalf("%s %s: got %d %s", method, path, w.Code, w.Body)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		l.t.Fatal("cacheable response")
	}
	if out != nil {
		// Decoding into a reused value would keep fields that this answer leaves out.
		reflect.ValueOf(out).Elem().SetZero()
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			l.t.Fatal(err)
		}
	}
}

// fails expects an error with the given code.
func (l *live) fails(method, path, body, token string, want int, code string) {
	l.t.Helper()
	var e apigen.Error
	l.call(method, path, body, token, want, &e)
	if e.Code != code {
		l.t.Fatalf("%s %s: got code %s, want %s", method, path, e.Code, code)
	}
}

func uniqueEmail(who string) string { return who + "-" + string(agreement.NewID()) + "@example.com" }

func (l *live) signIn(email string) string {
	l.t.Helper()
	var c apigen.Challenge
	l.call("POST", "/v1/auth/email/challenges", `{"email":"`+email+`"}`, "", 202, &c)
	var s apigen.CreatedSession
	l.call("POST", "/v1/auth/email/sessions", `{"challenge_id":"`+c.ChallengeId+`","code":"`+l.mail.code+`"}`, "", 201, &s)
	return s.Token
}

const (
	fullTerms = `{"creator_name":"Ana","invitee_name":"Bruno","what":"Bruno cuida do gato da Ana de 2 a 9 de janeiro.\nRação duas vezes por dia.","done_when":"Ana volta e o gato está bem.","due":"date","due_date":"2027-01-09","amount_cents":15000,"currency":"BRL"}`
	affirmed  = `{"adult_affirmed":true,"method_affirmed":true}`
)

func sendBody(email string) string {
	return `{"adult_affirmed":true,"method_affirmed":true,"invitee_email":"` + email + `"}`
}

func own(a apigen.Agreement, state apigen.VersionState) apigen.Version {
	for _, v := range a.Versions {
		if v.State == state && v.Author == a.Role {
			return v
		}
	}
	return apigen.Version{}
}

func find(a apigen.Agreement, state apigen.VersionState) apigen.Version {
	for _, v := range a.Versions {
		if v.State == state {
			return v
		}
	}
	return apigen.Version{}
}

func TestSignInOverHTTP(t *testing.T) {
	l := newLive(t)
	email := uniqueEmail("pessoa")
	var challenge apigen.Challenge
	l.call("POST", "/v1/auth/email/challenges", `{"email":"`+email+`"}`, "", 202, &challenge)
	code := l.mail.code
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	l.fails("POST", "/v1/auth/email/sessions", `{"challenge_id":"`+challenge.ChallengeId+`","code":"`+wrong+`"}`, "", 401, "invalid_code")
	var created apigen.CreatedSession
	l.call("POST", "/v1/auth/email/sessions", `{"challenge_id":"`+challenge.ChallengeId+`","code":"`+code+`"}`, "", 201, &created)
	var session apigen.Session
	l.call("GET", "/v1/session", "", created.Token, 200, &session)
	if session != created.Session || session.VerifiedAt.Nanosecond() != 0 {
		t.Fatalf("got %+v", session)
	}
	l.call("DELETE", "/v1/session", "", created.Token, 204, nil)
	l.fails("GET", "/v1/session", "", created.Token, 401, "unauthenticated")

	logs := l.app.String() + l.acc.String()
	for _, private := range []string{email, created.Token, challenge.ChallengeId, `"` + code + `"`} {
		if strings.Contains(logs, private) {
			t.Fatalf("logged %q", private)
		}
	}
}

// TestAgreementLifeOverHTTP follows one agreement from draft to an accepted amendment,
// checking at each step that nobody else can see or change it.
func TestAgreementLifeOverHTTP(t *testing.T) {
	l := newLive(t)
	inviteeEmail := uniqueEmail("bruno")
	ana := l.signIn(uniqueEmail("ana"))
	stranger := l.signIn(uniqueEmail("estranho"))

	// A draft may have gaps.
	var a apigen.Agreement
	l.call("POST", "/v1/agreements", `{"terms":{"creator_name":"Ana","invitee_name":"","what":"Cuidar do gato","done_when":"","due":"","due_date":"","amount_cents":0,"currency":""}}`, ana, 201, &a)
	if a.Role != "creator" || a.State != "draft" || len(a.Versions) != 1 || a.InviteeJoined {
		t.Fatalf("got %+v", a)
	}
	base := "/v1/agreements/" + a.Id
	draft := a.Versions[0].Id
	vpath := base + "/versions/" + draft

	l.fails("POST", "/v1/agreements", `{"terms":{"creator_name":"`+strings.Repeat("x", 81)+`","invitee_name":"","what":"","done_when":"","due":"","due_date":"","amount_cents":0,"currency":""}}`, ana, 400, "invalid_terms")
	l.fails("POST", "/v1/agreements", `{"terms":{}}`, "", 401, "unauthenticated")

	// Only its author can see or touch a draft.
	for _, c := range []struct{ method, path, body string }{
		{"GET", base, ""},
		{"PUT", vpath + "/terms", fullTerms},
		{"POST", vpath + "/send", sendBody(inviteeEmail)},
		{"POST", vpath + "/accept", affirmed},
		{"POST", vpath + "/decline", ""},
		{"POST", vpath + "/withdraw", ""},
		{"POST", base + "/drafts", ""},
		{"POST", base + "/invitation", ""},
		{"PUT", base + "/block", ""},
		{"POST", base + "/reports", `{"reason":"spam"}`},
	} {
		l.fails(c.method, c.path, c.body, stranger, 404, "not_found")
	}
	l.fails("GET", "/v1/agreements/not-a-uuid", "", ana, 404, "not_found")

	l.call("PUT", vpath+"/terms", fullTerms, ana, 200, &a)
	if v := own(a, "draft"); v.Terms == nil || v.Terms.AmountCents != 15000 {
		t.Fatalf("got %+v", a)
	}
	var list apigen.AgreementList
	l.call("GET", "/v1/agreements", "", ana, 200, &list)
	if len(list.Items) != 1 || list.Items[0].Title != "Bruno cuida do gato da Ana de 2 a 9 de janeiro." || list.Items[0].OtherName != "Bruno" {
		t.Fatalf("got %+v", list)
	}
	l.call("GET", "/v1/agreements", "", stranger, 200, &list)
	if len(list.Items) != 0 {
		t.Fatal("a stranger lists someone else's agreement")
	}

	// Sending needs an invitee and both affirmations, and records the sender's acceptance.
	l.fails("POST", vpath+"/send", affirmed, ana, 400, "invitee_email_required")
	l.fails("POST", vpath+"/send", `{"adult_affirmed":false,"method_affirmed":true,"invitee_email":"`+inviteeEmail+`"}`, ana, 400, "adult_required")
	l.fails("POST", vpath+"/send", `{"adult_affirmed":true,"method_affirmed":false,"invitee_email":"`+inviteeEmail+`"}`, ana, 400, "method_required")
	l.fails("POST", vpath+"/send", sendBody("bruno@gmail.com"), ana, 400, "invalid_email")
	var sent apigen.SentAgreement
	l.call("POST", vpath+"/send", sendBody(inviteeEmail), ana, 200, &sent)
	if sent.Invitation == nil || sent.Agreement.State != "awaiting_acceptance" {
		t.Fatalf("got %+v", sent)
	}
	offer := find(sent.Agreement, "sent")
	if offer.Number != 1 || len(offer.AcceptedBy) != 1 || offer.AcceptedBy[0] != "creator" {
		t.Fatalf("got %+v", offer)
	}
	l.fails("PUT", vpath+"/terms", fullTerms, ana, 409, "not_draft")
	l.fails("POST", vpath+"/decline", "", ana, 403, "not_allowed")

	// A link shows a notice without terms. Only a code to the invited email opens it.
	token := sent.Invitation.Token
	inv := "/v1/invitations/" + token
	var notice apigen.InvitationNotice
	l.call("GET", inv, "", "", 200, &notice)
	if notice.State != "open" || notice.AgreementId != nil || !strings.HasPrefix(notice.EmailHint, "b•••@example.com") {
		t.Fatalf("got %+v", notice)
	}
	l.call("GET", inv, "", stranger, 200, &notice)
	if notice.AgreementId != nil {
		t.Fatal("a forwarded link opened the agreement for someone else")
	}
	l.fails("GET", "/v1/invitations/"+strings.Repeat("A", 43), "", "", 404, "not_found")
	l.fails("GET", "/v1/invitations/short", "", "", 404, "not_found")
	l.call("POST", inv+"/reports", `{"reason":"spam"}`, "", 204, nil)
	l.fails("POST", inv+"/reports", `{"reason":"anything"}`, "", 400, "invalid_request")

	var challenge apigen.Challenge
	l.call("POST", inv+"/challenges", "", "", 202, &challenge)
	var created apigen.CreatedSession
	l.call("POST", "/v1/auth/email/sessions", `{"challenge_id":"`+challenge.ChallengeId+`","code":"`+l.mail.code+`"}`, "", 201, &created)
	bruno := created.Token
	l.call("GET", inv, "", bruno, 200, &notice)
	if notice.AgreementId == nil || *notice.AgreementId != a.Id {
		t.Fatalf("got %+v", notice)
	}

	// The invitee sees the offer, never the creator's drafting.
	var b apigen.Agreement
	l.call("GET", base, "", bruno, 200, &b)
	if b.Role != "invitee" || !b.InviteeJoined || len(b.Versions) != 1 || b.Versions[0].CreatedAt != nil {
		t.Fatalf("got %+v", b)
	}
	for _, e := range b.Events {
		if e.Type == "agreement_created" || e.Type == "draft_started" {
			t.Fatalf("drafting leaked: %+v", b.Events)
		}
	}
	l.fails("POST", vpath+"/withdraw", "", bruno, 403, "not_allowed")
	l.fails("POST", vpath+"/accept", `{"adult_affirmed":true,"method_affirmed":false}`, bruno, 400, "method_required")
	l.fails("POST", base+"/invitation", "", bruno, 403, "not_allowed")
	l.call("POST", vpath+"/accept", affirmed, bruno, 200, &b)
	if b.State != "active" || len(find(b, "active").AcceptedBy) != 2 {
		t.Fatalf("got %+v", b)
	}
	l.call("POST", vpath+"/accept", affirmed, bruno, 200, &b) // a retry is harmless
	l.fails("POST", base+"/invitation", "", ana, 409, "not_open")

	// An amendment changes nothing until both accept it.
	l.call("POST", base+"/drafts", "", bruno, 200, &b)
	change := own(b, "draft")
	if change.Id == "" || change.BaseId == nil || *change.BaseId != draft {
		t.Fatalf("got %+v", b)
	}
	cpath := base + "/versions/" + change.Id
	l.call("GET", base, "", ana, 200, &a)
	if len(a.Versions) != 1 {
		t.Fatal("the creator sees the invitee's private draft")
	}
	l.fails("PUT", cpath+"/terms", fullTerms, ana, 404, "not_found")
	l.fails("POST", cpath+"/send", affirmed, bruno, 409, "no_change")
	l.call("PUT", cpath+"/terms", strings.Replace(fullTerms, "9 de janeiro", "10 de janeiro", 1), bruno, 200, &b)
	l.call("POST", cpath+"/send", affirmed, bruno, 200, &sent)
	if sent.Invitation != nil || !sent.Agreement.ChangePending || sent.Agreement.State != "active" {
		t.Fatalf("got %+v", sent)
	}
	l.call("GET", "/v1/agreements", "", ana, 200, &list)
	if len(list.Items) != 1 || !list.Items[0].NeedsResponse || !list.Items[0].ChangePending ||
		!strings.Contains(list.Items[0].Title, "10 de janeiro") {
		t.Fatalf("got %+v", list)
	}
	l.fails("POST", cpath+"/accept", affirmed, stranger, 404, "not_found")
	l.call("POST", cpath+"/accept", affirmed, ana, 200, &a)
	if a.ChangePending || find(a, "active").Id != change.Id || find(a, "replaced").Id != draft {
		t.Fatalf("got %+v", a)
	}

	// Nothing private reaches the logs.
	logs := l.app.String() + l.acc.String()
	for _, private := range []string{inviteeEmail, token, ana, bruno, "gato", "Bruno"} {
		if strings.Contains(logs, private) {
			t.Fatalf("logged %q", private)
		}
	}
}

func TestBlockStopsNewInvitations(t *testing.T) {
	l := newLive(t)
	anaEmail, brunoEmail := uniqueEmail("ana"), uniqueEmail("bruno")
	ana := l.signIn(anaEmail)
	bruno := l.signIn(brunoEmail)

	invite := func() (apigen.Agreement, *apigen.Invitation, int) {
		var a apigen.Agreement
		l.call("POST", "/v1/agreements", `{"terms":`+fullTerms+`}`, ana, 201, &a)
		r := httptest.NewRequest("POST", "/v1/agreements/"+a.Id+"/versions/"+a.Versions[0].Id+"/send", strings.NewReader(sendBody(brunoEmail)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+ana)
		w := httptest.NewRecorder()
		l.h.ServeHTTP(w, r)
		var sent apigen.SentAgreement
		_ = json.Unmarshal(w.Body.Bytes(), &sent)
		return a, sent.Invitation, w.Code
	}

	first, link, status := invite()
	if status != 200 || link == nil {
		t.Fatalf("got %d", status)
	}
	// Bruno already has an account for this email, so the agreement is simply in his list.
	var list apigen.AgreementList
	l.call("GET", "/v1/agreements", "", bruno, 200, &list)
	if len(list.Items) != 1 || list.Items[0].Id != first.Id || !list.Items[0].NeedsResponse {
		t.Fatalf("got %+v", list)
	}
	base := "/v1/agreements/" + first.Id
	l.fails("PUT", base+"/block", "", ana, 403, "not_allowed")
	l.call("PUT", base+"/block", "", bruno, 204, nil)
	l.call("PUT", base+"/block", "", bruno, 204, nil)
	var b apigen.Agreement
	l.call("GET", base, "", bruno, 200, &b)
	if !b.Blocked || b.State != "awaiting_acceptance" {
		t.Fatalf("a block must not change the agreement: %+v", b)
	}
	var a apigen.Agreement
	l.call("GET", base, "", ana, 200, &a)
	if a.Blocked {
		t.Fatal("the creator was told about the block")
	}
	if _, _, status := invite(); status != 409 {
		t.Fatalf("a blocked creator could invite again: %d", status)
	}
	l.call("DELETE", base+"/block", "", bruno, 204, nil)
	if _, _, status := invite(); status != 200 {
		t.Fatalf("unblocking did not allow invitations: %d", status)
	}

	// Nobody can invite themselves.
	var self apigen.Agreement
	l.call("POST", "/v1/agreements", `{"terms":`+fullTerms+`}`, ana, 201, &self)
	l.fails("POST", "/v1/agreements/"+self.Id+"/versions/"+self.Versions[0].Id+"/send", sendBody(anaEmail), ana, 409, "invitation_refused")

	// Declining needs the invited email, and leaves the agreement closed for both.
	l.call("POST", base+"/versions/"+find(b, "sent").Id+"/decline", "", bruno, 200, &b)
	if b.State != "declined" {
		t.Fatalf("got %+v", b)
	}
	var notice apigen.InvitationNotice
	l.call("GET", "/v1/invitations/"+link.Token, "", "", 200, &notice)
	if notice.State != "closed" {
		t.Fatalf("got %+v", notice)
	}
	l.fails("POST", "/v1/invitations/"+link.Token+"/challenges", "", "", 409, "invitation_closed")
}

func TestRenewedLinkReplacesTheOldOne(t *testing.T) {
	l := newLive(t)
	ana := l.signIn(uniqueEmail("ana"))
	var a apigen.Agreement
	l.call("POST", "/v1/agreements", `{"terms":`+fullTerms+`}`, ana, 201, &a)
	var sent apigen.SentAgreement
	l.call("POST", "/v1/agreements/"+a.Id+"/versions/"+a.Versions[0].Id+"/send", sendBody(uniqueEmail("bruno")), ana, 200, &sent)
	var renewed apigen.Invitation
	l.call("POST", "/v1/agreements/"+a.Id+"/invitation", "", ana, 201, &renewed)
	if renewed.Token == sent.Invitation.Token || !renewed.ExpiresAt.Equal(sent.Invitation.ExpiresAt) {
		t.Fatalf("got %+v", renewed)
	}
	l.fails("GET", "/v1/invitations/"+sent.Invitation.Token, "", "", 404, "not_found")
	l.call("GET", "/v1/invitations/"+renewed.Token, "", "", 200, nil)

	// Withdrawing ends the link too.
	l.call("POST", "/v1/agreements/"+a.Id+"/versions/"+a.Versions[0].Id+"/withdraw", "", ana, 200, nil)
	var notice apigen.InvitationNotice
	l.call("GET", "/v1/invitations/"+renewed.Token, "", "", 200, &notice)
	if notice.State != "closed" {
		t.Fatalf("got %+v", notice)
	}
}
