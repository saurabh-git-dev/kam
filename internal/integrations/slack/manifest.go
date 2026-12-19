package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"kam/deploy/slack"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
)

var AppID = regexp.MustCompile(`^A[A-Z0-9]{3,31}$`)

var ErrAppIdentity = errors.New("could not identify the installed Slack app")

type pilotManifestURLs struct{ Callback, Command, Interactions, Events string }

// PilotURLs are where Slack reaches this kam: sign-in and an install come back to the provider, and core answers the
// rest.
func (h Hub) PilotURLs() pilotManifestURLs {
	return pilotManifestURLs{h.SignInRedirect(), h.commandURL(), h.interactionURL(), h.eventsURL()}
}

// Public reports whether Slack can reach every address Pilot needs.
func (urls pilotManifestURLs) Public() bool {
	for _, address := range []string{urls.Callback, urls.Command, urls.Interactions, urls.Events} {
		if !strings.HasPrefix(address, "https://") {
			return false
		}
	}
	return true
}

// ManifestUpdateResult says what updating the installed app changed.
type ManifestUpdateResult struct {
	AppID              string `json:"appId"`
	Updated            bool   `json:"updated"`
	PermissionsUpdated bool   `json:"permissionsUpdated"`
}

// UpdateInstalledManifest brings the installed app's manifest up to date; with a name, it renames the app too.
func UpdateInstalledManifest(ctx context.Context, client *http.Client, botToken, botID, configToken, name string, urls pilotManifestURLs) (ManifestUpdateResult, error) {
	var result ManifestUpdateResult
	var info struct {
		Bot struct {
			ID    string `json:"id"`
			AppID string `json:"app_id"`
		} `json:"bot"`
	}
	if err := kit.Call(ctx, client, botToken, http.MethodGet, "bots.info?bot="+url.QueryEscape(botID), nil, &info); err != nil {
		return result, errors.Join(ErrAppIdentity, err)
	}
	if info.Bot.ID != botID || !AppID.MatchString(info.Bot.AppID) {
		return result, ErrAppIdentity
	}
	result.AppID = info.Bot.AppID
	var exported struct {
		Manifest json.RawMessage `json:"manifest"`
	}
	if err := kit.Call(ctx, client, configToken, http.MethodPost, "apps.manifest.export", support.H{"app_id": result.AppID}, &exported); err != nil {
		return result, err
	}
	manifest, changed, err := slack.UpdateManifest(exported.Manifest, name, urls.Callback, urls.Command, urls.Interactions, urls.Events)
	if err != nil || !changed {
		return result, err
	}
	var applied struct {
		PermissionsUpdated bool `json:"permissions_updated"`
	}
	if err := kit.Call(ctx, client, configToken, http.MethodPost, "apps.manifest.update", support.H{"app_id": result.AppID, "manifest": string(manifest)}, &applied); err != nil {
		return result, err
	}
	result.Updated, result.PermissionsUpdated = true, applied.PermissionsUpdated
	return result, nil
}
