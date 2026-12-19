package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"

	"kam/internal/platform/product"
)

// Codes from an authenticator app, as in RFC 6238 with the values that every app supports: SHA-1, 30 seconds, 6 digits.

var noPadding = base32.StdEncoding.WithPadding(base32.NoPadding)

func CodeSecret() []byte {
	secret := make([]byte, 20)
	_, _ = rand.Read(secret)
	return secret
}

// CodeAddress is what the QR code holds. Key is the same secret for typing it in.
func CodeAddress(secret []byte, account string) (address, key string) {
	key = noPadding.EncodeToString(secret)
	return "otpauth://totp/" + url.PathEscape(product.Name+":"+account) + "?secret=" + key + "&issuer=" + product.Name, key
}

func Code(secret []byte, step int64) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	h := hmac.New(sha1.New, secret)
	h.Write(counter[:])
	sum := h.Sum(nil)
	at := sum[len(sum)-1] & 15
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[at:at+4])&0x7fffffff%1000000)
}

// CheckCode returns the time step of a code. A clock may be off by half a minute either way.
func CheckCode(secret []byte, code string, now time.Time) (int64, bool) {
	found, step := int64(0), now.Unix()/30
	for _, one := range []int64{step - 1, step, step + 1} {
		if subtle.ConstantTimeCompare([]byte(Code(secret, one)), []byte(code)) == 1 {
			found = one
		}
	}
	return found, found != 0
}

// RecoveryCodes are for a lost phone. They have 80 random bits each, so a plain hash of them is enough.
func RecoveryCodes() []string {
	codes := make([]string, 10)
	for i := range codes {
		raw := make([]byte, 10)
		_, _ = rand.Read(raw)
		text := strings.ToLower(noPadding.EncodeToString(raw))
		codes[i] = text[:4] + "-" + text[4:8] + "-" + text[8:12] + "-" + text[12:]
	}
	return codes
}
