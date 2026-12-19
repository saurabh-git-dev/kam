//go:build e2e

package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"
)

func hexMAC(key []byte, parts ...[]byte) string {
	mac := hmac.New(sha256.New, key)
	for _, part := range parts {
		mac.Write(part)
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// GitHub signs as GitHub does: X-Hub-Signature-256 is sha256= and the hex HMAC of the body, with the event and a
// delivery ID beside it (docs.github.com, "Validating webhook deliveries").
func GitHub(secret []byte, event, delivery string, body []byte) http.Header {
	return http.Header{"Content-Type": {"application/json"}, "X-Github-Event": {event}, "X-Github-Delivery": {delivery},
		"X-Hub-Signature-256": {"sha256=" + hexMAC(secret, body)}}
}

// Gitea signs as Gitea does: X-Gitea-Signature is the hex HMAC of the body, without a prefix.
func Gitea(secret []byte, event string, body []byte) http.Header {
	return http.Header{"Content-Type": {"application/json"}, "X-Gitea-Event": {event}, "X-Gitea-Signature": {hexMAC(secret, body)}}
}

// Forgejo signs as Gitea, under its own names.
func Forgejo(secret []byte, event string, body []byte) http.Header {
	return http.Header{"Content-Type": {"application/json"}, "X-Forgejo-Event": {event}, "X-Forgejo-Signature": {hexMAC(secret, body)}}
}

// GitLab sends the secret itself as X-Gitlab-Token, which is how its webhooks prove themselves without signing.
func GitLab(secret, event string) http.Header {
	return http.Header{"Content-Type": {"application/json"}, "X-Gitlab-Event": {event}, "X-Gitlab-Token": {secret}}
}

// Slack signs as Slack does: X-Slack-Signature is v0= and the hex HMAC of "v0:timestamp:body", and receivers refuse a
// timestamp more than five minutes away (api.slack.com, "Verifying requests from Slack").
func Slack(secret []byte, at time.Time, kind string, body []byte) http.Header {
	stamp := strconv.FormatInt(at.Unix(), 10)
	return http.Header{"Content-Type": {kind}, "X-Slack-Request-Timestamp": {stamp},
		"X-Slack-Signature": {"v0=" + hexMAC(secret, []byte("v0:"+stamp+":"), body)}}
}
