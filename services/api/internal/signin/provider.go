//go:build !devauth

// Package signin selects the sign-in provider for this build.
package signin

import (
	"errors"

	"agreements/api/internal/account"
	"agreements/api/internal/config"
)

// Provider is nil until the owner approves a vendor (D7), so sign-in answers "unavailable".
// The local test adapter does not exist in this build.
func Provider(cfg config.Config) (account.Provider, error) {
	if cfg.DevSignInCode != "" {
		return nil, errors.New("DEV_SIGN_IN_CODE needs a build with -tags devauth")
	}
	return nil, nil
}
