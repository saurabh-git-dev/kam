package slack

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"slices"

	"kam/internal/platform/product"

	"gopkg.in/yaml.v3"
)

var ErrPublicEndpoints = errors.New(product.Name + " needs public HTTPS command, interaction, and event URLs")
var ErrManifestRouting = errors.New("This app already uses Socket Mode or sends interactions or events to another service")

func NewManifest(name, slash, callback, command, interactions, events string) (json.RawMessage, error) {
	if !httpsEndpoint(callback) || !httpsEndpoint(command) || !httpsEndpoint(interactions) || !httpsEndpoint(events) {
		return nil, ErrPublicEndpoints
	}
	var pilot map[string]any
	if err := yaml.Unmarshal([]byte(pilotManifestYAML(name, slash, callback, command, interactions, events)), &pilot); err != nil {
		return nil, err
	}
	return json.Marshal(pilot)
}

// UpdateManifest merges kam-owned features into the exported Slack app manifest. With a name, the app and its bot
// are called that; without one they keep the name they have in Slack. Slash is the command the app answers.
func UpdateManifest(raw json.RawMessage, name, slash, callback, command, interactions, events string) (json.RawMessage, bool, error) {
	if !httpsEndpoint(command) || !httpsEndpoint(interactions) || !httpsEndpoint(events) {
		return nil, false, ErrPublicEndpoints
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var current map[string]any
	if err := decoder.Decode(&current); err != nil {
		return nil, false, err
	}
	if len(current) == 0 {
		return nil, false, errors.New("Slack returned an empty app manifest")
	}
	before, err := json.Marshal(current)
	if err != nil {
		return nil, false, err
	}
	var pilot map[string]any
	if err := yaml.Unmarshal([]byte(pilotManifestYAML(cmp.Or(name, product.Name), slash, callback, command, interactions, events)), &pilot); err != nil {
		return nil, false, err
	}
	if name != "" {
		manifestObject(current, "display_information")["name"] = name
	}

	settings := manifestObject(current, "settings")
	interactivity := manifestObject(settings, "interactivity")
	subscriptions := manifestObject(settings, "event_subscriptions")
	if settings["socket_mode_enabled"] == true || !compatibleSlackRequestURL(interactivity["request_url"], interactions) ||
		!compatibleSlackRequestURL(interactivity["message_menu_options_url"], interactions) || !compatibleSlackRequestURL(subscriptions["request_url"], events) {
		return nil, false, ErrManifestRouting
	}
	pilotSettings := manifestObject(pilot, "settings")
	interactivity["is_enabled"], interactivity["request_url"] = true, interactions
	interactivity["message_menu_options_url"] = interactions
	subscriptions["request_url"] = events
	mergeManifestStrings(subscriptions, manifestObject(pilotSettings, "event_subscriptions"), "bot_events")

	features := manifestObject(current, "features")
	pilotFeatures := manifestObject(pilot, "features")
	if name != "" {
		manifestObject(features, "bot_user")["display_name"] = name
	}
	appHome := manifestObject(features, "app_home")
	maps.Copy(appHome, manifestObject(pilotFeatures, "app_home"))
	mergeManifestEntries(features, pilotFeatures, "slash_commands", "command")
	ownCommands(features, slash, command)
	mergeManifestEntries(features, pilotFeatures, "shortcuts", "callback_id")

	oauth := manifestObject(current, "oauth_config")
	pilotOAuth := manifestObject(pilot, "oauth_config")
	mergeManifestStrings(oauth, pilotOAuth, "redirect_urls")
	mergeManifestStrings(manifestObject(oauth, "scopes"), manifestObject(pilotOAuth, "scopes"), "bot")
	updated, err := json.Marshal(current)
	return updated, !bytes.Equal(before, updated), err
}

func compatibleSlackRequestURL(oldValue any, target string) bool {
	old, _ := oldValue.(string)
	if old == "" || old == target {
		return true
	}
	oldURL, oldErr := url.Parse(old)
	targetURL, targetErr := url.Parse(target)
	// A development tunnel may have changed hostname since the previous update.
	return oldErr == nil && targetErr == nil && oldURL.Scheme == "https" && oldURL.EscapedPath() == targetURL.EscapedPath()
}

// ownCommands points OldCommand, where an app still has it, at kam's address too, and removes the other commands that
// point at kam: those it answered before Root chose slash.
func ownCommands(features map[string]any, slash, address string) {
	commands, ok := features["slash_commands"].([]any)
	if !ok {
		return
	}
	kept := commands[:0]
	for _, one := range commands {
		entry, _ := one.(map[string]any)
		if entry["command"] == OldCommand {
			entry["url"] = address
		} else if old, _ := entry["url"].(string); entry["command"] != slash && old != "" && compatibleSlackRequestURL(old, address) {
			continue
		}
		kept = append(kept, one)
	}
	features["slash_commands"] = kept
}

func manifestObject(parent map[string]any, key string) map[string]any {
	value, ok := parent[key].(map[string]any)
	if !ok || value == nil {
		value = map[string]any{}
		parent[key] = value
	}
	return value
}

func mergeManifestStrings(target, source map[string]any, key string) {
	added, _ := source[key].([]any)
	if len(added) == 0 {
		return
	}
	values, _ := target[key].([]any)
	for _, value := range added {
		if !slices.Contains(values, value) {
			values = append(values, value)
		}
	}
	target[key] = values
}

func mergeManifestEntries(target, source map[string]any, key, id string) {
	added, _ := source[key].([]any)
	values, _ := target[key].([]any)
	for _, value := range added {
		entry, _ := value.(map[string]any)
		index := slices.IndexFunc(values, func(existing any) bool {
			object, _ := existing.(map[string]any)
			return object[id] == entry[id]
		})
		if index < 0 {
			values = append(values, entry)
			continue
		}
		maps.Copy(values[index].(map[string]any), entry)
	}
	target[key] = values
}
