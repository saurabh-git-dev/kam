package slack

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	kit "kam/internal/libs/slack"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// The app manifest has no icon, so kam sets it with a call of its own, which needs the app's settings token. Slack
// takes about one icon a minute.

// SetAppIcon gives the installed app the logo of this kam.
func (s handlers) SetAppIcon(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	appID, err := s.installedApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		s.web.Problem(c, http.StatusConflict, "Install the Slack app first.")
		return
	}
	if err == nil {
		err = s.setIcon(ctx, appID)
	}
	if err == nil {
		c.Status(http.StatusNoContent)
		return
	}
	switch refusal(err) {
	case "busy":
		s.web.Problem(c, http.StatusTooManyRequests, "Slack takes a new icon about once a minute. Wait a minute, then try again.")
	case "picture":
		s.web.Problem(c, http.StatusUnprocessableEntity, "Slack did not accept the picture. Add the icon by hand instead.")
	default:
		s.slackManifestUpdateError(c, err)
	}
}

// OpenAppSettings goes to the settings of the installed app, or to the list of the person's apps when Slack does not
// say which app it is.
func (s handlers) OpenAppSettings(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	page := "https://api.slack.com/apps"
	if appID, err := s.installedApp(ctx); err == nil {
		page += "/" + appID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		log.Printf("Slack app settings: %v", err)
	}
	c.Redirect(http.StatusSeeOther, page)
}

func (s handlers) installedApp(ctx context.Context) (string, error) {
	connection, err := s.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return "", err
	}
	token, err := s.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		return "", err
	}
	return installedAppID(ctx, kit.Client, string(token), connection.BotID)
}

func (s handlers) setIcon(ctx context.Context, appID string) error {
	token, err := s.AppToken(ctx)
	if err != nil {
		return err
	}
	icon, err := s.core.AppIcon(ctx)
	if err != nil {
		return err
	}
	return kit.SetAppIcon(ctx, kit.Client, token, appID, icon)
}

// iconAfterInstall sets the icon of an app that was just installed. The install is done either way, so a refusal is
// only added to the address of the settings page, which says why. Without the app's settings token there is nothing to
// say: the page then shows how to add the icon by hand.
func (s handlers) iconAfterInstall(ctx context.Context, appID string) string {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if saved, err := s.store.HasSlackAppConfiguration(ctx); err == nil && !saved {
		return ""
	}
	err := s.setIcon(ctx, appID)
	if err == nil {
		return ""
	}
	log.Printf("Slack app icon: %v", err)
	return "&slackIcon=" + refusal(err)
}
