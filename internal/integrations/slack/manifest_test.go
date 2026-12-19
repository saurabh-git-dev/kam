package slack

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Without a name the app keeps the one it has in Slack; with one it is renamed.
func TestUpdateInstalledSlackManifestUsesInstalledApp(t *testing.T) {
	const botToken = "xoxb-test"
	const configToken = "xoxe.xoxp-test"
	for name, want := range map[string]string{"": "Existing Pilot", "Desk": "Desk"} {
		var calls []string
		client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
			calls = append(calls, req.URL.Path)
			var response string
			if req.URL.Path == "/api/bots.info" {
				if req.Header.Get("Authorization") != "Bearer "+botToken || req.URL.Query().Get("bot") != "B123" {
					t.Fatal("expected the connected bot identity")
				}
				response = `{"ok":true,"bot":{"id":"B123","app_id":"A123"}}`
			} else {
				var payload struct {
					AppID    string `json:"app_id"`
					Manifest string `json:"manifest"`
				}
				if req.Header.Get("Authorization") != "Bearer "+configToken || json.NewDecoder(req.Body).Decode(&payload) != nil || payload.AppID != "A123" {
					t.Fatal("expected the configuration token and verified app ID")
				}
				switch req.URL.Path {
				case "/api/apps.manifest.export":
					response = `{"ok":true,"manifest":{"display_information":{"name":"Existing Pilot"}}}`
				case "/api/apps.manifest.update":
					if !strings.Contains(payload.Manifest, `"name":"`+want+`"`) || !strings.Contains(payload.Manifest, `"message.im"`) {
						t.Fatal("manifest must carry the app's name and enable direct messages")
					}
					response = `{"ok":true,"permissions_updated":true}`
				default:
					t.Fatalf("unexpected API call %s", req.URL.Path)
				}
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
		})}
		base := "https://kam.example.test/api/webhooks/slack/example/"
		result, err := UpdateInstalledManifest(t.Context(), client, botToken, "B123", configToken, name, pilotManifestURLs{"https://kam.example.test/callback", base + "commands", base + "interactions", base + "events"})
		if err != nil || !result.Updated || !result.PermissionsUpdated || result.AppID != "A123" || len(calls) != 3 {
			t.Fatalf("unexpected update result %+v, calls %v, error %v", result, calls, err)
		}

	}
}
