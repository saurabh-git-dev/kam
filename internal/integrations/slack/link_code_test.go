package slack

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	kit "kam/internal/libs/slack"
)

func TestSendSlackLinkCodeOnlyToWorkspaceMember(t *testing.T) {
	for _, team := range []string{"T123", "T456"} {
		t.Run(team, func(t *testing.T) {
			posted := false
			client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
				var response string
				if req.Header.Get("Authorization") != "Bearer xoxb-fixture" {
					t.Fatal("Slack request is missing the bot credential")
				}
				switch req.URL.Path {
				case "/api/users.info":
					if req.URL.Query().Get("user") != "U123" {
						t.Fatal("unexpected Slack member lookup")
					}
					response = `{"ok":true,"user":{"id":"U123","team_id":"` + team + `"}}`
				case "/api/conversations.open":
					if team != "T123" {
						t.Fatal("attempted to open a DM for an external Slack account")
					}
					response = `{"ok":true,"channel":{"id":"D123"}}`
				case "/api/chat.postMessage":
					var message map[string]string
					if json.NewDecoder(req.Body).Decode(&message) != nil || message["channel"] != "D123" || !strings.Contains(message["text"], "`0123456789ABCDEF`") {
						t.Fatal("expected a linking code addressed to the verified DM")
					}
					posted = true
					response = `{"ok":true}`
				default:
					t.Fatalf("unexpected Slack API request %s", req.URL.Path)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
			})}
			err := SendLinkCode(t.Context(), client, "xoxb-fixture", "T123", "U123", "0123456789ABCDEF")
			if team == "T123" && (err != nil || !posted) {
				t.Fatalf("linking code was not delivered: %v", err)
			}
			if team != "T123" && (!errors.Is(err, kit.ErrMember) || posted) {
				t.Fatalf("unexpected results for external account: %v", err)
			}
		})
	}
}

// transport answers every request itself.
type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
