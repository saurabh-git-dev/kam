package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"kam/internal/platform/config"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// ErrUnreadable is a saved secret that KAM_SECRET_KEY does not open, as after the key was lost and another accepted.
const ErrUnreadable = support.Kept(product.Name + " can't read this saved key or token, because it was saved with another KAM_SECRET_KEY. Enter it again.")

// SecretKey is the cipher of KAM_SECRET_KEY. It seals every secret that the database keeps.
type SecretKey struct {
	aead        cipher.AEAD
	fingerprint string
}

func NewSecretKey(encoded string) (*SecretKey, error) {
	key, err := config.ParseSecretKey(encoded)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &SecretKey{aead: aead, fingerprint: FingerprintOf(key)}, nil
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
