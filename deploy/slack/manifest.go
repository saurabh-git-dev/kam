package slack

import (
	_ "embed"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"kam/internal/platform/product"

	"gopkg.in/yaml.v3"
)

//go:embed manifest.yaml
var manifest string

// CreateAppURL opens Slack's page for a new app with this name and slash command, filled in with kam's addresses.
func CreateAppURL(name, slash, callback, command, interactions, events string) string {
	config := pilotManifestYAML(name, slash, callback, command, interactions, events)
	return "https://api.slack.com/apps?" + url.Values{"new_app": {"1"}, "manifest_yaml": {config}}.Encode()
}

func BotScopes() ([]string, error) {
	var config struct {
		OAuth struct {
			Scopes struct{ Bot []string }
		} `yaml:"oauth_config"`
	}
	err := yaml.Unmarshal([]byte(manifest), &config)
	return config.OAuth.Scopes.Bot, err
}

// DefaultCommand is the app's slash command until Root chooses another: the product's name. OldCommand is what it was
// before. Apps installed with it keep it, and kam still answers it, for one release so that nobody's habit or installed
// app breaks at once.
const (
	DefaultCommand = "/" + product.Name
	OldCommand     = "/pilot"
)

var AppName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._-]{0,34}$`)

func pilotManifestYAML(name, slash, callback, command, interactions, events string) string {
	config := strings.ReplaceAll(strings.ReplaceAll(manifest, "\r\n", "\n"), "APP_NAME", strconv.Quote(name))
	if httpsEndpoint(callback) {
		config = strings.Replace(config, "oauth_config:\n", "oauth_config:\n  redirect_urls:\n    - "+strconv.Quote(callback)+"\n", 1)
	}
	if httpsEndpoint(command) {
		config = strings.Replace(config, "oauth_config:\n", "  slash_commands:\n    - command: "+strconv.Quote(slash)+"\n      url: "+strconv.Quote(command)+"\n      description: "+strconv.Quote("Find or update "+name+" work")+"\n      usage_hint: search, create, comment, or a work item key\n      should_escape: true\noauth_config:\n", 1)
	}
	if httpsEndpoint(interactions) {
		config = strings.Replace(config, "oauth_config:\n", "  shortcuts:\n    - name: "+shortcut("Create", name)+"\n      type: message\n      callback_id: pilot_create_from_message\n      description: Create work and link this Slack thread\n    - name: "+shortcut("Link to", name)+"\n      type: message\n      callback_id: pilot_link_thread\n      description: Link this Slack thread to existing work\noauth_config:\n", 1)
	}
	if httpsEndpoint(interactions) || httpsEndpoint(events) {
		config += "\nsettings:\n"
		if httpsEndpoint(interactions) {
			config += "  interactivity:\n    is_enabled: true\n    request_url: " + strconv.Quote(interactions) + "\n    message_menu_options_url: " + strconv.Quote(interactions) + "\n"
		}
		if httpsEndpoint(events) {
			config += "  event_subscriptions:\n    request_url: " + strconv.Quote(events) + "\n    bot_events:\n      - app_mention\n      - message.im\n      - message.channels\n      - message.groups\n      - member_joined_channel\n      - member_left_channel\n      - reaction_added\n      - reaction_removed\n"
		}
	}
	return config
}

// shortcut names a message shortcut with the app's name, or without it when Slack's 24 characters are too few.
func shortcut(verb, name string) string {
	if long := verb + " " + name + " work item"; len(long) <= 24 {
		return strconv.Quote(long)
	}
	return strconv.Quote(verb + " work item")
}

func httpsEndpoint(value string) bool {
	endpoint, err := url.Parse(value)
	return err == nil && endpoint.Scheme == "https" && endpoint.Hostname() != "" && endpoint.User == nil &&
		endpoint.RawQuery == "" && !endpoint.ForceQuery && endpoint.Fragment == ""
}
