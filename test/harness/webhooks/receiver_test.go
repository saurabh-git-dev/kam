//go:build e2e

package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	secret := []byte("0123456789abcdef01234567")
	body := []byte(`{"type":"test","timestamp":"2026-01-01T00:00:00Z","data":{}}`)
	now := time.Unix(1_800_000_000, 0)
	sign := func(id string, at time.Time, body []byte) string {
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte(id + "." + strconv.FormatInt(at.Unix(), 10) + "." + string(body)))
		return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	}
	header := func(id string, at time.Time, signature string) http.Header {
		return http.Header{"Content-Type": {"application/json"}, "Webhook-Id": {id}, "Webhook-Timestamp": {strconv.FormatInt(at.Unix(), 10)}, "Webhook-Signature": {signature}}
	}
	for _, one := range []struct {
		name   string
		header http.Header
		body   []byte
		wrong  string
	}{
		{"good", header("msg_1", now, sign("msg_1", now, body)), body, ""},
		{"one of several signatures", header("msg_1", now, "v1,AAAA "+sign("msg_1", now, body)), body, ""},
		{"another body", header("msg_1", now, sign("msg_1", now, body)), []byte(`{}`), "no v1 signature"},
		{"another id", header("msg_2", now, sign("msg_1", now, body)), body, "no v1 signature"},
		{"another version", header("msg_1", now, strings.Replace(sign("msg_1", now, body), "v1,", "v2,", 1)), body, "no v1 signature"},
		{"too old", header("msg_1", now.Add(-6*time.Minute), sign("msg_1", now.Add(-6*time.Minute), body)), body, "outside the tolerance"},
		{"no id", header("", now, sign("", now, body)), body, "webhook-id"},
	} {
		t.Run(one.name, func(t *testing.T) {
			got := strings.Join(Verify(secret, "POST", one.header, one.body, now), "\n")
			if one.wrong == "" && got != "" {
				t.Errorf("want no problem, got:\n%s", got)
			}
			if one.wrong != "" && !strings.Contains(got, one.wrong) {
				t.Errorf("want %q, got:\n%s", one.wrong, got)
			}
		})
	}
}
