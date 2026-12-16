// Package config reads process configuration from the environment.
package config

import (
	"encoding/base64"
	"errors"
	"os"
)

type Config struct {
	Addr        string
	DatabaseURL string

	// AuthKey keys channel identifiers and codes. Losing or changing it disconnects every
	// account from its email, so it belongs in managed secrets with a backup.
	AuthKey   []byte
	AuthKeyID string
	// DevSignInCode is refused by every build without the devauth tag.
	DevSignInCode string
}

func Load() (Config, error) {
	c := Config{Addr: os.Getenv("API_ADDR"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.Addr == "" {
		c.Addr = "127.0.0.1:18080"
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if raw := os.Getenv("AUTH_KEY"); raw != "" {
		key, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(key) < 32 {
			return c, errors.New("AUTH_KEY must be base64 of at least 32 bytes")
		}
		c.AuthKey = key
	}
	c.AuthKeyID = os.Getenv("AUTH_KEY_ID")
	if c.AuthKeyID == "" {
		c.AuthKeyID = "1"
	}
	c.DevSignInCode = os.Getenv("DEV_SIGN_IN_CODE")
	return c, nil
}
