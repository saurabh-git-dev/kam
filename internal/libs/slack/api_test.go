package slack

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCheckSlackBot(t *testing.T) {
	for _, test := range []struct {
		name, body     string
		wantTokenError bool
	}{
		{name: "workspace bot", body: `{"ok":true,"team":"Example","team_id":"T123","bot_id":"B123"}`},
		{name: "user token", body: `{"ok":true,"team":"Example","team_id":"T123"}`, wantTokenError: true},
		{name: "revoked", body: `{"ok":false,"error":"token_revoked"}`, wantTokenError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.String() != "https://slack.com/api/auth.test" || req.Header.Get("Authorization") != "Bearer xoxb-fixture" {
					t.Fatal("unexpected Slack verification request")
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(test.body))}, nil
			})}
			identity, err := CheckBot(t.Context(), client, "xoxb-fixture")
			if test.wantTokenError {
				if !errors.Is(err, ErrBotToken) {
					t.Fatalf("expected token error, got %v", err)
				}
			} else if err != nil || identity.TeamID != "T123" || identity.BotID != "B123" {
				t.Fatalf("workspace bot verification failed: %v", err)
			}
		})
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
