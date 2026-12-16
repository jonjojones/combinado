//go:build devauth

package signin

import (
	"testing"

	"agreements/api/internal/account"
	"agreements/api/internal/config"
)

func TestLocalAdapterOnlyOnLoopback(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:18080", ":18080", "192.0.2.1:18080", "localhost:18080", "[::]:18080"} {
		if _, err := Provider(config.Config{Addr: addr, DevSignInCode: "123456"}); err == nil {
			t.Errorf("%s was accepted", addr)
		}
	}
	for _, code := range []string{"", "12345", "abcdef"} {
		if _, err := Provider(config.Config{Addr: "127.0.0.1:18080", DevSignInCode: code}); err == nil {
			t.Errorf("code %q was accepted", code)
		}
	}
}

func TestLocalAdapterOnlyReservedDomains(t *testing.T) {
	p, err := Provider(config.Config{Addr: "127.0.0.1:18080", DevSignInCode: "123456"})
	if err != nil {
		t.Fatal(err)
	}
	for address, ok := range map[string]bool{
		"a@example.com": true, "a@mail.test": true, "a@x.example": true,
		"a@gmail.com": false, "a@example.com.br": false, "a@notexample.com": false, "a@attest.io": false,
	} {
		email, err := account.ParseEmail(address)
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Accepts(email); got != ok {
			t.Errorf("%s: got %v", address, got)
		}
	}
}
