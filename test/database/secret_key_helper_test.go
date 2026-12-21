package database

import (
	"testing"

	"kam/internal/core/app"
)

// Obviously fake keys: base64 of "only for tests, never a real key" and "another fake key, only for tests".
const (
	fakeSecretKey  = "b25seSBmb3IgdGVzdHMsIG5ldmVyIGEgcmVhbCBrZXk="
	otherSecretKey = "YW5vdGhlciBmYWtlIGtleSwgb25seSBmb3IgdGVzdHM="
)

func newSecretKey(t *testing.T, encoded string) *app.SecretKey {
	t.Helper()
	key, err := app.NewSecretKey(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return key
}
