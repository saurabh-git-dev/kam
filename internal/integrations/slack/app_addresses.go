package slack

import (
	"net/url"
	"strings"
)

// addresses are the origins where Slack reaches this kam: the one that sign-in and installing come back to, the one of
// the slash command, and the one of interactions and events. Each is the origin of this kam, or in development the
// tunnel's that forwards to it.
type addresses struct {
	callback, command, interaction string
}

// The settings of a development kam on localhost, which Slack reaches through a tunnel.
const (
	callbackOriginSetting   = "KAM_SLACK_SIGN_IN_CALLBACK_ORIGIN"
	commandRelaySetting     = "KAM_SLACK_COMMAND_RELAY_ENABLED"
	interactionRelaySetting = "KAM_SLACK_INTERACTION_RELAY_ENABLED"
)

// addressesOf works out the addresses from kam's origin and the provider's settings. A tunnel that is not an HTTPS
// origin is left out, as is a relay without it, so Slack is sent to kam's own origin.
func addressesOf(origin string, setting func(name string) string) addresses {
	at := addresses{callback: origin, command: origin, interaction: origin}
	tunnel := strings.TrimRight(setting(callbackOriginSetting), "/")
	if !httpsOrigin(tunnel) {
		return at
	}
	at.callback = tunnel
	if setting(commandRelaySetting) != "true" {
		return at
	}
	at.command = tunnel
	if setting(interactionRelaySetting) == "true" {
		at.interaction = tunnel
	}
	return at
}

func httpsOrigin(value string) bool {
	u, err := url.Parse(value)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.Path == "" && u.RawQuery == "" && !u.ForceQuery &&
		u.Fragment == "" && u.User == nil
}

func (h Service) addresses() addresses {
	return addressesOf(h.plug.Origin, h.plug.Setting)
}
