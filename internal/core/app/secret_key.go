package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"kam/internal/platform/config"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// ErrUnreadable is a saved secret that KAM_SECRET_KEY does not open, as after the key was lost and another accepted.
const ErrUnreadable = support.Refusal(product.Name + " can't read this saved key or token, because it was saved with another KAM_SECRET_KEY. Enter it again.")

// SecretKey is the cipher of KAM_SECRET_KEY. It seals every secret that the database keeps.
type SecretKey struct {
	key         []byte
	aead        cipher.AEAD
	fingerprint string
}

func NewSecretKey(encoded string) (*SecretKey, error) {
	key, err := config.ParseSecretKey(encoded)
	if err != nil {
		return nil, err
	}
	aead, err := newCipher(key)
	if err != nil {
		return nil, err
	}
	return &SecretKey{key: key, aead: aead, fingerprint: FingerprintOf(key)}, nil
}

func newCipher(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// For gives the cipher of a key made from this one for one purpose, for what leaves this server, such as an address.
func (k *SecretKey) For(purpose string) (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, k.key, nil, purpose, len(k.key))
	if err != nil {
		return nil, err
	}
	return newCipher(key)
}

// FingerprintOf tells keys apart without giving the key away. It is saved in the database and in backups, so its label
// never changes.
func FingerprintOf(key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("KAM_SECRET_KEY fingerprint v1"))
	return hex.EncodeToString(mac.Sum(nil))
}

func (k *SecretKey) Fingerprint() string { return k.fingerprint }

func (k *SecretKey) NonceSize() int { return k.aead.NonceSize() }
func (k *SecretKey) Overhead() int  { return k.aead.Overhead() }
func (k *SecretKey) Seal(dst, nonce, plaintext, data []byte) []byte {
	return k.aead.Seal(dst, nonce, plaintext, data)
}

func (k *SecretKey) Open(dst, nonce, ciphertext, data []byte) ([]byte, error) {
	plain, err := k.aead.Open(dst, nonce, ciphertext, data)
	if err != nil {
		return nil, ErrUnreadable
	}
	return plain, nil
}
