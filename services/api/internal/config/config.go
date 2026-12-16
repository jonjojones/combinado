// Package config reads process configuration from the environment.
package config

import (
	"errors"
	"os"
)

type Config struct {
	Addr        string
	DatabaseURL string
}

func Load() (Config, error) {
	c := Config{Addr: os.Getenv("API_ADDR"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.Addr == "" {
		c.Addr = "127.0.0.1:18080"
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	return c, nil
}
