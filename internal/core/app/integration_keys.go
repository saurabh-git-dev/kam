package app

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
)

// LoadIntegrationCipher creates the local encryption key on first startup.
func LoadIntegrationCipher(dir string) (*Keyring, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "integration.key")
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		generated := make([]byte, 32)
		if _, err = rand.Read(generated); err != nil {
			return nil, err
		}
		tmp, err := os.CreateTemp(dir, "integration-key-*")
		if err != nil {
			return nil, err
		}
		defer os.Remove(tmp.Name())
		_, writeErr := tmp.Write(generated)
		if writeErr == nil {
			writeErr = tmp.Sync()
		}
		closeErr := tmp.Close()
		if err = errors.Join(writeErr, closeErr); err != nil {
			return nil, err
		}
		if err = os.Link(tmp.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		key, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	keys := &Keyring{path: path}
	if err := keys.use(key); err != nil {
		return nil, err
	}
	return keys, nil
}

// Keyring is the cipher of the integration key. A restore can replace the key with the one from the backup, so the
// secrets in the restored data can be opened, without a restart.
type Keyring struct {
	path    string
	current atomic.Pointer[keyed]
}

type keyed struct {
	key []byte
	cipher.AEAD
}

func (k *Keyring) use(key []byte) error {
	if len(key) != 32 {
		return errors.New("invalid integration encryption key length")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return err
	}
	k.current.Store(&keyed{bytes.Clone(key), aead})
	return nil
}

// Key is the key itself, for a backup.
func (k *Keyring) Key() []byte { return bytes.Clone(k.current.Load().key) }

// Replace writes the key to the data folder and uses it from now on.
func (k *Keyring) Replace(key []byte) error {
	if bytes.Equal(key, k.current.Load().key) {
		return nil
	}
	if len(key) != 32 {
		return errors.New("invalid integration encryption key length")
	}
	tmp, err := os.CreateTemp(filepath.Dir(k.path), "integration-key-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(key)
	if writeErr == nil {
		writeErr = tmp.Sync()
	}
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), k.path); err != nil {
		return err
	}
	return k.use(key)
}

func (k *Keyring) NonceSize() int { return k.current.Load().NonceSize() }
func (k *Keyring) Overhead() int  { return k.current.Load().Overhead() }
func (k *Keyring) Seal(dst, nonce, plaintext, data []byte) []byte {
	return k.current.Load().Seal(dst, nonce, plaintext, data)
}
func (k *Keyring) Open(dst, nonce, ciphertext, data []byte) ([]byte, error) {
	return k.current.Load().Open(dst, nonce, ciphertext, data)
}
