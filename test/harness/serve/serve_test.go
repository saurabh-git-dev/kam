//go:build e2e

// Package serve runs one kam for the browser tests in ui/e2e: the built web app, a fresh database and the seeded
// people. It is a test only because the harness is built on testing.T; it runs when E2E_UI_INFO names a file.
package serve

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"kam/test/harness"
)

// TestServe writes where kam is and who can sign in to E2E_UI_INFO, then serves until that file is removed.
func TestServe(t *testing.T) {
	info := os.Getenv("E2E_UI_INFO")
	if info == "" {
		t.Skip("set E2E_UI_INFO to serve kam for the browser tests (scripts/e2e-ui.sh does)")
	}
	env := harness.Start(t)
	env.Seed(t)
	// Nobody ever signed in here, for the first installation.
	fresh := harness.Start(t)
	data, _ := json.Marshal(map[string]any{
		"url":      env.URL,
		"freshUrl": fresh.URL,
		"password": harness.Password,
		"project":  harness.Project,
		// Root signs in with a second step, so the browser tests use the others.
		"people": map[string]string{"admin": "admin@example.test", "member": "member@example.test", "viewer": "viewer@example.test", "outsider": "outsider@example.test"},
	})
	if err := os.WriteFile(info+".tmp", data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(info+".tmp", info); err != nil {
		t.Fatal(err)
	}
	t.Logf("kam for the browser tests is at %s", env.URL)
	for {
		if _, err := os.Stat(info); err != nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}
