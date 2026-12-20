// Package keys makes and reads the API keys of machine accounts: kam_m_<keyId>_<secret>. The key id is the row's
// primary key and safe to show; only the SHA-256 of the secret is stored. There is no signature and no check digit:
// a key that does not parse, or whose secret does not match, is simply an invalid key.
package keys

import (
	"crypto/rand"
	"encoding/base32"
	"math/big"
	"strings"

	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// Prefix starts every key, so a key is easy to tell from an OAuth token and to find when it leaks.
var Prefix = product.Name + "_m_"

const (
	idBytes     = 10
	secretBytes = 32
	base62      = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var idEncoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// New makes a key. It returns the key id, the whole key to show once, and the hash of the secret to store.
func New() (id, key string, hash []byte) {
	raw := make([]byte, idBytes+secretBytes)
	_, _ = rand.Read(raw)
	id = idEncoding.EncodeToString(raw[:idBytes])
	secret := new(big.Int).SetBytes(raw[idBytes:]).Text(62)
	return id, Prefix + id + "_" + secret, support.Digest(secret)
}

// Parse splits a key into its id and the hash of its secret. ok is false for anything that is not a key.
func Parse(key string) (id string, hash []byte, ok bool) {
	rest, found := strings.CutPrefix(key, Prefix)
	if !found {
		return "", nil, false
	}
	id, secret, found := strings.Cut(rest, "_")
	if !found || len(id) != idEncoding.EncodedLen(idBytes) || secret == "" || len(secret) > 64 {
		return "", nil, false
	}
	if _, err := idEncoding.DecodeString(id); err != nil || strings.Trim(secret, base62) != "" {
		return "", nil, false
	}
	return id, support.Digest(secret), true
}

// IsKey tells a key from an OAuth token by its prefix alone, so a broken key still answers "invalid key".
func IsKey(token string) bool {
	return strings.HasPrefix(token, Prefix)
}
