package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/argon2"
)

func randBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

func HashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 1024 {
		return "", errors.New("password must be between 12 and 1024 bytes")
	}
	salt := randBytes(16)
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return "argon2id-v1:" + base64.RawStdEncoding.EncodeToString(salt) + ":" + base64.RawStdEncoding.EncodeToString(hash), nil
}

func CheckPassword(password, encoded string) bool {
	pieces := strings.Split(encoded, ":")
	if len(pieces) != 3 || pieces[0] != "argon2id-v1" || len(password) > 1024 {
		return false
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(pieces[1])
	want, hashErr := base64.RawStdEncoding.DecodeString(pieces[2])
	if saltErr != nil || hashErr != nil || len(salt) != 16 || len(want) != 32 {
		return false
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return subtle.ConstantTimeCompare(want, hash) == 1
}
