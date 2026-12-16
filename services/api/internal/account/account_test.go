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
