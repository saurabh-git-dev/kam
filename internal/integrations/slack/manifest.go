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

func (h Hub) PilotURLs() pilotManifestURLs {
	return pilotManifestURLs{h.SignInRedirect(), h.commandURL(), h.interactionURL(), h.eventsURL()}
}

func (urls pilotManifestURLs) Public() bool {
	for _, address := range []string{urls.Callback, urls.Command, urls.Interactions, urls.Events} {
		if !strings.HasPrefix(address, "https://") {
			return false
		}
	}
	return true
}

type ManifestUpdateResult struct {
	AppID              string `json:"appId"`
	Updated            bool   `json:"updated"`
	PermissionsUpdated bool   `json:"permissionsUpdated"`
}

// installedAppID asks Slack which app the bot belongs to.
func installedAppID(ctx context.Context, client *http.Client, botToken, botID string) (string, error) {
	var info struct {
		Bot struct {
			ID    string `json:"id"`
			AppID string `json:"app_id"`
		} `json:"bot"`
	}
	if err := kit.Call(ctx, client, botToken, http.MethodGet, "bots.info?bot="+url.QueryEscape(botID), nil, &info); err != nil {
		return "", errors.Join(ErrAppIdentity, err)
	}
	if info.Bot.ID != botID || !AppID.MatchString(info.Bot.AppID) {
		return "", ErrAppIdentity
	}
	return info.Bot.AppID, nil
}

func UpdateInstalledManifest(ctx context.Context, client *http.Client, botToken, botID, configToken, name, slash string, urls pilotManifestURLs) (ManifestUpdateResult, error) {
	var result ManifestUpdateResult
	appID, err := installedAppID(ctx, client, botToken, botID)
	if err != nil {
		return result, err
	}
	result.AppID = appID
	var exported struct {
		Manifest json.RawMessage `json:"manifest"`
	}
	if err := kit.Call(ctx, client, configToken, http.MethodPost, "apps.manifest.export", support.H{"app_id": result.AppID}, &exported); err != nil {
		return result, err
	}
	manifest, changed, err := slack.UpdateManifest(exported.Manifest, name, slash, urls.Callback, urls.Command, urls.Interactions, urls.Events)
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
