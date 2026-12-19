package gitea

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"testing"
)

// TestGiteaDelivery checks that a message keeps the ID that Gitea and Forgejo give it, so that it is read once.
func TestGiteaDelivery(t *testing.T) {
	body := []byte(`{"action":"opened","repository":{"id":70,"full_name":"team/app"},"issue":{"number":9,"title":"Bug","state":"open","updated_at":"2026-12-05T10:00:00Z"}}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write(body)
	for header, want := range map[string]string{
		"X-Gitea-Delivery":   "0b5d6e2a-6f4b-4d7c-9f1e-2a3b4c5d6e7f",
		"X-Forgejo-Delivery": "f00d",
		"X-Other-Delivery":   "",
	} {
		sent := http.Header{}
		sent.Set("X-Gitea-Signature", hex.EncodeToString(mac.Sum(nil)))
		sent.Set("X-Gitea-Event", "issues")
		sent.Set(header, want+"x")
		event, err := gitea{}.Event(sent, body, "secret")
		if err != nil || want != "" && event.Delivery != want+"x" || want == "" && event.Delivery != "" {
			t.Errorf("%s: %q %v", header, event.Delivery, err)
		}
	}
	sent := http.Header{}
	sent.Set("X-Gitea-Signature", hex.EncodeToString(mac.Sum(nil)))
	sent.Set("X-Gitea-Delivery", "not one; DROP TABLE")
	if event, err := (gitea{}).Event(sent, body, "secret"); err != nil || event.Delivery != "" {
		t.Errorf("kept %q %v", event.Delivery, err)
	}
}
