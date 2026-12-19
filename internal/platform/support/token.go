package support

import (
	"crypto/rand"
	"encoding/base64"
)

// Token is 32 random bytes as URL-safe text: for states, nonces, codes and secrets that people never type.
func Token() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
