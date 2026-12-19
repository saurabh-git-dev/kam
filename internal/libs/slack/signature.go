package slack

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// VerifySignature says whether a request came from Slack: its signature with the app's signing secret, made in the
// last five minutes.
func VerifySignature(now time.Time, timestamp, signature string, body, secret []byte) bool {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || seconds < now.Unix()-300 || seconds > now.Unix()+300 {
		return false
	}
	hexed, ok := strings.CutPrefix(signature, "v0=")
	if !ok || len(hexed) != sha256.Size*2 {
		return false
	}
	provided, err := hex.DecodeString(hexed)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("v0:" + timestamp + ":"))
	mac.Write(body)
	return hmac.Equal(mac.Sum(nil), provided)
}
