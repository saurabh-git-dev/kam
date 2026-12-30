package slack

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"

	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"

	"github.com/gin-gonic/gin"
)

// What proves that a request came from Slack: its signature with the app's signing secret, made in the last five
// minutes. Commands, interactions and events are all checked so.

// interactionLimit is the largest form Slack sends; its forms carry their whole state.
const interactionLimit = 512 << 10

func (h handlers) verifiedSlackBody(c *gin.Context, ctx context.Context, limit int64) ([]byte, queries.GetSlackCommandSettingsRow, bool) {
	settings, err := h.store.GetSlackCommandSettings(ctx)
	if err != nil {
		h.web.Problem(c, http.StatusUnauthorized, "")
		return nil, settings, false
	}
	secret, err := h.open(settings.EncryptedSigningSecret, SigningScope)
	if err != nil {
		h.plug.SaveError(ctx, "Checking what Slack sent", err)
		h.web.Problem(c, http.StatusInternalServerError, "")
		return nil, settings, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, limit))
	if err != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return nil, settings, false
	}
	if !kit.VerifySignature(time.Now(), c.GetHeader("X-Slack-Request-Timestamp"), c.GetHeader("X-Slack-Signature"), body, secret) {
		h.web.Problem(c, http.StatusUnauthorized, "")
		return nil, settings, false
	}
	return body, settings, true
}

func (h handlers) verifiedSlackForm(c *gin.Context, ctx context.Context, limit int64) (url.Values, queries.GetSlackCommandSettingsRow, bool) {
	body, settings, ok := h.verifiedSlackBody(c, ctx, limit)
	if !ok {
		return nil, settings, false
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return nil, settings, false
	}
	return form, settings, true
}
