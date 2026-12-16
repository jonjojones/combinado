package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"agreements/api/internal/account"
	"agreements/api/internal/agreement"
	"agreements/api/internal/apigen"
	"agreements/api/internal/httpapi"
)

type capture struct {
	code    string
	err     error
	refuses bool
}

func (c *capture) Accepts(account.Email) bool { return !c.refuses }

func (c *capture) NewCode() (string, error) {
	code, err := account.RandomCode()
	c.code = code
	return code, err
}

func (c *capture) Send(context.Context, account.Email, string) error { return c.err }

type authFixture struct {
	t     *testing.T
	ctx   context.Context
	pool  *pgxpool.Pool
	mail  *capture
	auth  *account.Service
	now   time.Time
	email string
}

func newAuth(t *testing.T) *authFixture {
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
	check(t, err)
	t.Cleanup(pool.Close)

	f := &authFixture{
		t: t, ctx: ctx, pool: pool, mail: &capture{},
		now:   time.Now().UTC().Truncate(time.Microsecond),
		email: "pessoa-" + string(agreement.NewID()) + "@example.com",
	}
	f.auth, err = account.NewService(NewAccounts(pool), f.mail, "test", []byte(strings.Repeat("a", 32)))
	check(t, err)
	f.auth.Now = func() time.Time { return f.now }
	f.auth.Limits.TotalPerHour = 1_000_000 // rows of earlier test runs stay in this database
	return f
}

func (f *authFixture) start() (account.ID, string) {
	f.t.Helper()
	id, err := f.auth.Start(f.ctx, f.email)
	check(f.t, err)
	return id, f.mail.code
}

func (f *authFixture) signIn() (string, account.Session) {
	f.t.Helper()
	id, code := f.start()
	token, s, err := f.auth.Finish(f.ctx, id, code)
	check(f.t, err)
	f.now = f.now.Add(account.ResendAfter + time.Second)
	return token, s
}

func wrongCode(code string) string {
	if code == "000000" {
		return "111111"
	}
	return "000000"
}

func TestSameChannelSameAccount(t *testing.T) {
	f := newAuth(t)
	firstToken, first := f.signIn()
	f.email = strings.ToUpper(f.email)
	secondToken, second := f.signIn()
	if first.AccountID != second.AccountID || firstToken == secondToken {
		t.Fatal("expected one account with two separate sessions")
	}
	f.email = "outra-" + string(agreement.NewID()) + "@example.com"
	if _, other := f.signIn(); other.AccountID == first.AccountID {
		t.Fatal("another channel reached the same account")
	}
	got, err := f.auth.Session(f.ctx, firstToken)
	check(t, err)
	if got != first {
		t.Fatalf("got %+v, want %+v", got, first)
	}
}

func TestCodeWorksOnce(t *testing.T) {
	f := newAuth(t)
	id, code := f.start()
	var calls []func() error
	for range 4 {
		calls = append(calls, func() error { _, _, err := f.auth.Finish(f.ctx, id, code); return err })
	}
	ok := 0
	for _, err := range inParallel(calls...) {
		if err == nil {
			ok++
		} else if !errors.Is(err, account.ErrInvalidCode) {
			t.Fatal(err)
		}
	}
	if ok != 1 {
		t.Fatalf("one code signed in %d times", ok)
	}
}

func TestConcurrentFirstSignInsShareOneAccount(t *testing.T) {
	f := newAuth(t)
	id1, code1 := f.start()
	f.now = f.now.Add(account.ResendAfter + time.Second)
	id2, code2 := f.start()
	var a, b account.Session
	for _, err := range inParallel(
		func() (err error) { _, a, err = f.auth.Finish(f.ctx, id1, code1); return err },
		func() (err error) { _, b, err = f.auth.Finish(f.ctx, id2, code2); return err },
	) {
		check(t, err)
	}
	if a.AccountID != b.AccountID {
		t.Fatal("two accounts for one channel")
	}
}

func TestGuessesAreLimitedEvenInParallel(t *testing.T) {
	f := newAuth(t)
	id, code := f.start()
	var calls []func() error
	for range account.MaxAttempts + 2 {
		calls = append(calls, func() error { _, _, err := f.auth.Finish(f.ctx, id, wrongCode(code)); return err })
	}
	for _, err := range inParallel(calls...) {
		if !errors.Is(err, account.ErrInvalidCode) {
			t.Fatalf("got %v", err)
		}
	}
	if _, _, err := f.auth.Finish(f.ctx, id, code); !errors.Is(err, account.ErrInvalidCode) {
		t.Fatal("the right code worked after too many guesses")
	}
}

func TestRightCodeWorksOnTheLastAttempt(t *testing.T) {
	f := newAuth(t)
	id, code := f.start()
	for range account.MaxAttempts - 1 {
		if _, _, err := f.auth.Finish(f.ctx, id, wrongCode(code)); !errors.Is(err, account.ErrInvalidCode) {
			t.Fatal(err)
		}
	}
	_, _, err := f.auth.Finish(f.ctx, id, code)
	check(t, err)
}

func TestCodeExpires(t *testing.T) {
	f := newAuth(t)
	id, code := f.start()
	f.now = f.now.Add(account.CodeTTL)
	if _, _, err := f.auth.Finish(f.ctx, id, code); !errors.Is(err, account.ErrInvalidCode) {
		t.Fatalf("got %v", err)
	}
}

func TestUnknownChallengesLookLikeWrongCodes(t *testing.T) {
	f := newAuth(t)
	for _, id := range []account.ID{"", "not-a-uuid", agreement.NewID()} {
		if _, _, err := f.auth.Finish(f.ctx, id, "123456"); err != account.ErrInvalidCode {
			t.Errorf("%q: got %v", id, err)
		}
	}
}

func TestChannelLimits(t *testing.T) {
	f := newAuth(t)
	refused := func(why string) {
		t.Helper()
		if _, err := f.auth.Start(f.ctx, strings.ToUpper(f.email)); !errors.Is(err, account.ErrTooManyRequests) {
			t.Fatalf("%s: got %v", why, err)
		}
	}
	f.start()
	refused("resend")
	for range f.auth.Limits.PerHour - 1 {
		f.now = f.now.Add(account.ResendAfter + time.Second)
		f.start()
	}
	f.now = f.now.Add(account.ResendAfter + time.Second)
	refused("hour")
	for range f.auth.Limits.PerDay - f.auth.Limits.PerHour {
		f.now = f.now.Add(time.Hour + time.Second)
		f.start()
	}
	f.now = f.now.Add(time.Hour + time.Second)
	refused("day")
}

func TestLimitsHoldInParallel(t *testing.T) {
	f := newAuth(t)
	var calls []func() error
	for range 4 {
		// Separate providers, so the test's own capture does not race.
		s, err := account.NewService(NewAccounts(f.pool), &capture{}, "test", []byte(strings.Repeat("a", 32)))
		check(t, err)
		now := f.now
		s.Now = func() time.Time { return now }
		s.Limits.TotalPerHour = 1_000_000
		calls = append(calls, func() error { _, err := s.Start(f.ctx, f.email); return err })
	}
	sent := 0
	for _, err := range inParallel(calls...) {
		if err == nil {
			sent++
		} else if !errors.Is(err, account.ErrTooManyRequests) {
			t.Fatal(err)
		}
	}
	if sent != 1 {
		t.Fatalf("%d codes sent at once", sent)
	}
}

func TestTotalLimit(t *testing.T) {
	f := newAuth(t)
	f.auth.Limits.TotalPerHour = 0
	if _, err := f.auth.Start(f.ctx, f.email); !errors.Is(err, account.ErrTooManyRequests) {
		t.Fatalf("got %v", err)
	}
}

func TestProviderErrorsAreRedacted(t *testing.T) {
	f := newAuth(t)
	f.mail.err = errors.New("could not send to " + f.email)
	if _, err := f.auth.Start(f.ctx, f.email); err != account.ErrUnavailable {
		t.Fatalf("got %v", err)
	}
}

func TestRefusedAddressStoresNothing(t *testing.T) {
	f := newAuth(t)
	f.mail.refuses = true
	for range 3 { // a stored challenge would turn the second try into "too many requests"
		if _, err := f.auth.Start(f.ctx, f.email); err != account.ErrInvalidEmail {
			t.Fatalf("got %v", err)
		}
	}
}

func TestSignOutRevokesOnlyThatSession(t *testing.T) {
	f := newAuth(t)
	gone, _ := f.signIn()
	kept, _ := f.signIn()
	check(t, f.auth.SignOut(f.ctx, gone))
	if _, err := f.auth.Session(f.ctx, gone); err != account.ErrUnauthenticated {
		t.Fatalf("revoked session works: %v", err)
	}
	if err := f.auth.SignOut(f.ctx, gone); err != account.ErrUnauthenticated {
		t.Fatalf("got %v", err)
	}
	_, err := f.auth.Session(f.ctx, kept)
	check(t, err)

	f.now = f.now.Add(account.SessionTTL)
	if _, err := f.auth.Session(f.ctx, kept); err != account.ErrUnauthenticated {
		t.Fatalf("expired session works: %v", err)
	}
}

func TestNothingReadableIsStored(t *testing.T) {
	f := newAuth(t)
	openID, openCode := f.start()
	f.now = f.now.Add(account.ResendAfter + time.Second)
	doneID, doneCode := f.start()
	token, s, err := f.auth.Finish(f.ctx, doneID, doneCode)
	check(t, err)

	var stored string
	check(t, f.pool.QueryRow(f.ctx, `
		SELECT concat_ws(' ',
			(SELECT string_agg(row_to_json(c)::text, ' ') FROM app.sign_in_challenges c WHERE id IN ($1, $2)),
			(SELECT string_agg(row_to_json(a)::text, ' ') FROM app.account_channels a WHERE account_id = $3),
			(SELECT string_agg(row_to_json(s)::text, ' ') FROM app.sessions s WHERE account_id = $3))`,
		openID, doneID, s.AccountID).Scan(&stored))
	// Six digits can occur by chance inside hex or a timestamp, so match them as whole values.
	for _, private := range []string{f.email, token, `"` + openCode + `"`, `"` + doneCode + `"`} {
		if strings.Contains(stored, private) {
			t.Fatalf("stored %q", private)
		}
	}
	var keptMAC bool
	check(t, f.pool.QueryRow(f.ctx, `SELECT code_mac IS NOT NULL FROM app.sign_in_challenges WHERE id = $1`, doneID).Scan(&keptMAC))
	if keptMAC {
		t.Fatal("a used code's verifier was kept")
	}
}

func TestSignInOverHTTP(t *testing.T) {
	f := newAuth(t)
	var app, access bytes.Buffer
	h := httpapi.New(f.pool, f.auth, httpapi.Logs{
		App:    slog.New(slog.NewJSONHandler(&app, nil)),
		Access: slog.New(slog.NewJSONHandler(&access, nil)),
	})
	call := func(method, path, body, token string, want int, out any) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d %s", method, path, w.Code, w.Body)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cacheable response")
		}
		if out != nil {
			check(t, json.Unmarshal(w.Body.Bytes(), out))
		}
	}

	var challenge apigen.Challenge
	call("POST", "/v1/auth/email/challenges", `{"email":"`+f.email+`"}`, "", 202, &challenge)
	code := f.mail.code
	var apiErr apigen.Error
	call("POST", "/v1/auth/email/sessions", `{"challenge_id":"`+challenge.ChallengeId+`","code":"`+wrongCode(code)+`"}`, "", 401, &apiErr)
	if apiErr.Code != "invalid_code" {
		t.Fatalf("got %s", apiErr.Code)
	}
	var created apigen.CreatedSession
	call("POST", "/v1/auth/email/sessions", `{"challenge_id":"`+challenge.ChallengeId+`","code":"`+code+`"}`, "", 201, &created)
	var session apigen.Session
	call("GET", "/v1/session", "", created.Token, 200, &session)
	if session != created.Session || session.VerifiedAt.Nanosecond() != 0 {
		t.Fatalf("got %+v", session)
	}
	call("DELETE", "/v1/session", "", created.Token, 204, nil)
	call("GET", "/v1/session", "", created.Token, 401, &apiErr)

	logs := app.String() + access.String()
	for _, private := range []string{f.email, created.Token, challenge.ChallengeId, `"` + code + `"`} {
		if strings.Contains(logs, private) {
			t.Fatalf("logged %q", private)
		}
	}
}
