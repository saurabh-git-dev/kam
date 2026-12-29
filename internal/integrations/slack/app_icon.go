package slack

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/imaging"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// The app manifest has no icon, so kam sets it with a call of its own, which needs the app's settings token. Slack
// takes about one icon a minute.

const (
	iconUpload = 2 << 20
	// Slack's own size for an app icon, as kam's picture is.
	appIconSize = 512
)

// AppIcon answers the icon that kam gives the app: the uploaded one, or else the picture of this kam.
func (s handlers) AppIcon(c *gin.Context) {
	icon, err := s.icon(c.Request.Context())
	if err != nil {
		s.itemError(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "image/png", icon)
}

// SetAppIcon gives the installed app the picture of this kam, and forgets an uploaded one.
func (s handlers) SetAppIcon(c *gin.Context) {
	icon, err := s.brand.AppIcon(c.Request.Context())
	if err != nil {
		s.itemError(c, err)
		return
	}
	s.changeIcon(c, icon, nil)
}

// UploadAppIcon gives the installed app an uploaded picture, which later installs use too.
func (s handlers) UploadAppIcon(c *gin.Context) {
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, iconUpload))
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		s.web.Problem(c, http.StatusRequestEntityTooLarge, "Choose a picture of at most 2 MB.")
		return
	}
	if err != nil {
		s.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	icon, err := imaging.SquareFile(data, appIconSize)
	if err != nil {
		s.web.Refuse(c, provider.FieldError{Pointer: "#", Detail: "Choose a PNG or JPEG picture whose longer side is at most 4096 pixels."})
		return
	}
	s.changeIcon(c, icon, icon)
}

// changeIcon sets the icon in Slack and then keeps `own`, the uploaded picture or nil for none. When Slack refuses, what
// kam keeps stays as it was.
func (s handlers) changeIcon(c *gin.Context, icon, own []byte) {
	// Once Slack has the icon, a closed tab must not leave kam with the one before.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 25*time.Second)
	defer cancel()
	appID, err := s.installedApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		s.web.Problem(c, http.StatusConflict, "Install the Slack app first.")
		return
	}
	if err == nil {
		err = s.sendIcon(ctx, appID, icon)
	}
	if err == nil {
		if err := s.store.SaveSlackAppIcon(ctx, own); err != nil {
			s.itemError(c, err)
			return
		}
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

func (s handlers) icon(ctx context.Context) ([]byte, error) {
	own, err := s.store.SlackAppIcon(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.brand.AppIcon(ctx)
	}
	return own, err
}

func (s handlers) sendIcon(ctx context.Context, appID string, icon []byte) error {
	token, err := s.AppToken(ctx)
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
	icon, err := s.icon(ctx)
	if err == nil {
		err = s.sendIcon(ctx, appID, icon)
	}
	if err == nil {
		return ""
	}
	log.Printf("Slack app icon: %v", err)
	return "&slackIcon=" + refusal(err)
}
