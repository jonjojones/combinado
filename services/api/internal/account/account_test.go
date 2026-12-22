package account

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestParseEmail(t *testing.T) {
	for raw, want := range map[string]string{
		"  Marina.Exemplo+casa@Example.COM ": "marina.exemplo+casa@example.com",
		"a@b.test":                           "a@b.test",
	} {
		if got, err := ParseEmail(raw); err != nil || got.Reveal() != want {
			t.Errorf("%q: got %q, %v", raw, got.Reveal(), err)
		}
	}
	for _, raw := range []string{
		"", "a", "a@b", "@example.com", "a@example.com.", "a..b@example.com", ".a@example.com",
		"a b@example.com", "a@-example.com", "a@example.com\r\nBcc: x@example.com",
		"a@example.com,b@example.com", "\u212a@example.com", "m\u0430rina@example.com", "\ufeffa@example.com",
		strings.Repeat("a", 65) + "@example.com", "a@" + strings.Repeat("b.", 130) + "com",
	} {
		if _, err := ParseEmail(raw); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("%q was accepted", raw)
		}
	}
}

func TestEmailCannotBePrinted(t *testing.T) {
	e, err := ParseEmail("private@example.com")
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	slog.New(slog.NewJSONHandler(&log, nil)).Info("x", "to", e)
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if all := log.String() + string(b) + fmt.Sprintf("%v %+v %#v %s", e, e, e, e); strings.Contains(all, "private@") {
		t.Fatal("email was printed")
	}
}

func TestRandomCode(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		code, err := RandomCode()
		if err != nil || !isCode(code) {
			t.Fatalf("got %q, %v", code, err)
		}
		seen[code] = true
	}
	if len(seen) < 980 {
		t.Fatalf("only %d different codes", len(seen))
	}
}

func TestWithoutProviderSignInFailsClosed(t *testing.T) {
	s, err := NewService(nil, nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start(context.Background(), "a@example.com"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("start: %v", err)
	}
	if _, _, err := s.Finish(context.Background(), "id", "000000"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("finish: %v", err)
	}
}

type anyProvider struct{}

func (anyProvider) Accepts(Email) bool                        { return true }
func (anyProvider) NewCode() (string, error)                  { return RandomCode() }
func (anyProvider) Send(context.Context, Email, string) error { return nil }

func TestProviderNeedsAStrongKey(t *testing.T) {
	if _, err := NewService(nil, anyProvider{}, "k", []byte("short")); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("got %v", err)
	}
}

type exampleOnly struct{ sent []string }

func (e *exampleOnly) Accepts(to Email) bool    { return strings.HasSuffix(to.address, "@example.com") }
func (e *exampleOnly) NewCode() (string, error) { return "123456", nil }
func (e *exampleOnly) Send(_ context.Context, to Email, _ string) error {
	e.sent = append(e.sent, to.address)
	return nil
}

type nullStore struct{ Store }

func (nullStore) AddChallenge(context.Context, Challenge, Limits) error { return nil }

func TestInvitedEmailIsSealedAndMasked(t *testing.T) {
	mail := &exampleOnly{}
	s, err := NewService(nullStore{}, mail, "k1", []byte(strings.Repeat("s", 32)))
	if err != nil {
		t.Fatal(err)
	}
	in, err := s.Invite(" Bruno.Silva@Example.com ")
	if err != nil {
		t.Fatal(err)
	}
	if in.Hint != "b•••@example.com" || bytes.Contains(in.Sealed, []byte("bruno")) || len(in.Channel.MAC) != 32 {
		t.Fatalf("got %+v", in)
	}
	if _, err := s.Invite("bruno@gmail.com"); err != ErrInvalidEmail {
		t.Fatalf("a refused domain was invited: %v", err)
	}
	if _, err := s.StartSealed(context.Background(), in.Sealed); err != nil || mail.sent[0] != "bruno.silva@example.com" {
		t.Fatalf("got %v %v", err, mail.sent)
	}
	other, _ := NewService(nullStore{}, mail, "k1", []byte(strings.Repeat("t", 32)))
	if _, err := other.StartSealed(context.Background(), in.Sealed); err != ErrUnavailable {
		t.Fatal("opened under another key")
	}
	if HashToken("short") != nil {
		t.Fatal("hashed a value that cannot be a token")
	}
}
