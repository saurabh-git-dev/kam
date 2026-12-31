package slack

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestCreateAppURLPrefillsHTTPSRedirect(t *testing.T) {
	for _, test := range []struct {
		callback string
		included bool
	}{
		{"https://kam.example.test/api/slack/callback", true},
		{"http://127.0.0.1:5181/api/slack/callback", false},
	} {
		link, err := url.Parse(CreateAppURL("kam", DefaultCommand, test.callback, "", "", ""))
		if err != nil {
			t.Fatal(err)
		}
		config := link.Query().Get("manifest_yaml")
		if strings.Contains(config, test.callback) != test.included || !strings.Contains(config, "chat:write") {
			t.Fatalf("unexpected manifest redirect configuration for %s", test.callback)
		}
	}
}

func TestUpdateManifestKeepsExistingSettings(t *testing.T) {
	raw := json.RawMessage(`{
	 "display_information":{"name":"Existing Pilot","description":"Custom description"},
	 "features":{"app_home":{"home_tab_enabled":true},"slash_commands":[{"command":"/other","url":"https://example.org/other"},{"command":"/pilot","url":"https://old.example.org/api/webhooks/slack/example/commands"}],"shortcuts":[{"callback_id":"custom"}]},
	 "settings":{"event_subscriptions":{"request_url":"https://old.example.org/api/webhooks/slack/example/events","bot_events":["reaction_added"]},"interactivity":{"request_url":"https://old.example.org/api/webhooks/slack/example/interactions"},"token_rotation_enabled":true},
	 "oauth_config":{"redirect_urls":["https://example.org/existing-oauth"],"scopes":{"user":["identity.basic"],"bot":["reactions:read"]}}
	}`)
	callback := "https://kam.example.org/slack/callback"
	base := "https://kam.example.org/api/webhooks/slack/example/"
	updated, changed, err := UpdateManifest(raw, "", DefaultCommand, callback, base+"commands", base+"interactions", base+"events")
	if err != nil || !changed {
		t.Fatalf("could not update manifest: %v", err)
	}
	for _, expected := range []string{`"name":"Existing Pilot"`, `"description":"Custom description"`, `"home_tab_enabled":true`, `"messages_tab_read_only_enabled":false`, `"command":"/other"`, `"command":"` + DefaultCommand + `"`, `{"command":"/pilot","url":"` + base + `commands"}`, `"callback_id":"custom"`, `"callback_id":"pilot_link_thread"`, `"reaction_added"`, `"app_mention"`, `"message.im"`, `"message.channels"`, `"message.groups"`, `"member_joined_channel"`, `"member_left_channel"`, `"token_rotation_enabled":true`, `"identity.basic"`, `"reactions:read"`, `"im:history"`, callback, "https://example.org/existing-oauth", base + "events", `"message_menu_options_url":"` + base + `interactions"`} {
		if !strings.Contains(string(updated), expected) {
			t.Fatalf("updated manifest missing %q: %s", expected, updated)
		}
	}
	replayed, changed, err := UpdateManifest(updated, "", DefaultCommand, callback, base+"commands", base+"interactions", base+"events")
	if err != nil || changed || string(replayed) != string(updated) {
		t.Fatalf("reapplying configuration should be a no-op: %v", err)
	}
}

func TestUpdateManifestRejectsUnrelatedEventReceiver(t *testing.T) {
	raw := json.RawMessage(`{"settings":{"event_subscriptions":{"request_url":"https://example.org/custom-events"}}}`)
	base := "https://kam.example.org/api/webhooks/slack/example/"
	if _, _, err := UpdateManifest(raw, "", DefaultCommand, "", base+"commands", base+"interactions", base+"events"); !errors.Is(err, ErrManifestRouting) {
		t.Fatalf("expected routing conflict, got %v", err)
	}
}

func TestChosenAppName(t *testing.T) {
	base := "https://kam.example.org/api/webhooks/slack/example/"
	link, err := url.Parse(CreateAppURL("Team Desk", "/desk", base+"callback", base+"commands", base+"interactions", base+"events"))
	if err != nil {
		t.Fatal(err)
	}
	config := link.Query().Get("manifest_yaml")
	for _, expected := range []string{`name: "Team Desk"`, `command: "/desk"`, `display_name: "Team Desk"`, `"Find or update Team Desk work"`, `"Create work item"`, `"Link to work item"`,
		"- message.channels", "- message.groups", "- member_joined_channel", "- member_left_channel"} {
		if !strings.Contains(config, expected) {
			t.Fatalf("new app manifest missing %q:\n%s", expected, config)
		}
	}
	raw := json.RawMessage(`{"display_information":{"name":"Pilot"},"features":{"bot_user":{"display_name":"Pilot"}}}`)
	updated, changed, err := UpdateManifest(raw, "Team Desk", "/desk", "", base+"commands", base+"interactions", base+"events")
	if err != nil || !changed {
		t.Fatalf("could not rename the app: %v", err)
	}
	for _, expected := range []string{`"display_information":{"name":"Team Desk"}`, `"display_name":"Team Desk"`, `"name":"Create work item"`, `"command":"/desk"`} {
		if !strings.Contains(string(updated), expected) {
			t.Fatalf("updated manifest missing %q: %s", expected, updated)
		}
	}
}

func TestShortcutNames(t *testing.T) {
	if got := shortcut("Link to", "kam"); got != `"Link to kam work item"` {
		t.Fatalf("got %s", got)
	}
}

func TestUpdateManifestMovesTheCommand(t *testing.T) {
	base := "https://kam.example.org/api/webhooks/slack/example/"
	raw := json.RawMessage(`{"features":{"slash_commands":[
	 {"command":"/kam","url":"https://old-tunnel.example.org/api/webhooks/slack/example/commands"},
	 {"command":"/pilot","url":"https://old-tunnel.example.org/api/webhooks/slack/example/commands"},
	 {"command":"/other","url":"https://example.org/other"}]}}`)
	updated, changed, err := UpdateManifest(raw, "", "/bob", "", base+"commands", base+"interactions", base+"events")
	if err != nil || !changed {
		t.Fatalf("could not update manifest: %v", err)
	}
	for _, expected := range []string{`"command":"/bob"`, `{"command":"/pilot","url":"` + base + `commands"}`, `"command":"/other"`} {
		if !strings.Contains(string(updated), expected) {
			t.Fatalf("updated manifest missing %q: %s", expected, updated)
		}
	}
	if strings.Contains(string(updated), `"command":"/kam"`) {
		t.Fatalf("the command kam answered before is still in the app: %s", updated)
	}
}
