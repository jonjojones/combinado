//go:build devauth

// Package signin selects the sign-in provider for this build.
package signin

import (
	"context"
	"errors"
	"net"
	"regexp"
	"strings"

	"agreements/api/internal/account"
	"agreements/api/internal/config"
)

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// Provider is the local test adapter. It sends nothing and writes the code nowhere: the
// code is the one the developer put in DEV_SIGN_IN_CODE. It works only on loopback and
// only for domains reserved for testing, so it cannot open a real person's account.
func Provider(cfg config.Config) (account.Provider, error) {
	host, _, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		return nil, errors.New("invalid API_ADDR")
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return nil, errors.New("the devauth build listens only on a loopback address")
	}
	if !sixDigits.MatchString(cfg.DevSignInCode) {
		return nil, errors.New("DEV_SIGN_IN_CODE must be six digits")
	}
	return local{cfg.DevSignInCode}, nil
}

type local struct{ code string }

func (p local) NewCode() (string, error) { return p.code, nil }

func (p local) Send(context.Context, account.Email, string) error { return nil }

func (p local) Accepts(to account.Email) bool {
	_, domain, _ := strings.Cut(to.Reveal(), "@")
	for _, reserved := range []string{"example.com", "example.org", "example.net"} {
		if domain == reserved {
			return true
		}
	}
	return strings.HasSuffix(domain, ".test") || strings.HasSuffix(domain, ".example")
}
