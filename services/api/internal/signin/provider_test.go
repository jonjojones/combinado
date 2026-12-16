//go:build !devauth

package signin

import (
	"testing"

	"agreements/api/internal/config"
)

func TestReleaseBuildHasNoLocalAdapter(t *testing.T) {
	if p, err := Provider(config.Config{Addr: "127.0.0.1:1"}); p != nil || err != nil {
		t.Fatalf("got %v, %v", p, err)
	}
	if p, err := Provider(config.Config{Addr: "127.0.0.1:1", DevSignInCode: "123456"}); p != nil || err == nil {
		t.Fatal("a release build accepted a development code")
	}
}
