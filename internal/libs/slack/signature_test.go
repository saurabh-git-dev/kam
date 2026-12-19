package slack

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
	"time"
)

func TestVerifySlackCommandSignature(t *testing.T) {
	now := time.Now()
	body, secret := []byte("team_id=T123&command=%2Fpilot&text=ATL-42"), []byte("test-signing-secret")
	timestamp := strconv.FormatInt(now.Unix(), 10)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("v0:" + timestamp + ":"))
	mac.Write(body)
	signature := "v0=" + hex.EncodeToString(mac.Sum(nil))
	if !VerifySignature(now, timestamp, signature, body, secret) ||
		VerifySignature(now, timestamp, signature, []byte("modified"), secret) ||
		VerifySignature(now.Add(6*time.Minute), timestamp, signature, body, secret) {
		t.Fatal("Slack signature or replay check failed")
	}
}
