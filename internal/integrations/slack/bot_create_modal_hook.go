package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func (h handlers) updateSlackCreateView(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, payload InteractionPayload) {
	if !ViewID.MatchString(payload.View.ID) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	var metadata CreateMetadata
	if json.Unmarshal([]byte(payload.View.Metadata), &metadata) != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	metadata.Project = payload.Actions[0].Selected.Value
	actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
	if err != nil {
		h.web.Problem(c, http.StatusForbidden, "")
		return
	}
	view, err := h.CreateView(ctx, actor, metadata, "")
	if err != nil {
		h.web.Problem(c, http.StatusConflict, "")
		return
	}
	token, err := h.open(settings.EncryptedToken, TokenScope)
	if err != nil {
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	request := support.H{"view_id": payload.View.ID, "view": view}
	if payload.View.Hash != "" {
		request["hash"] = payload.View.Hash
	}
	if err := kit.Call(ctx, kit.Client, string(token), http.MethodPost, "views.update", request, nil); err != nil {
		if err != kit.APIError("hash_conflict") {
			h.web.Problem(c, http.StatusBadGateway, "")
			return
		}
	}
	c.Status(http.StatusOK)
}

func (h handlers) suggestSlackCreateChoices(c *gin.Context, ctx context.Context, account slackAccount, payload InteractionPayload) {
	options := []support.H{}
	actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusOK, support.H{"options": options})
		return
	}
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	search := support.Cut(strings.TrimSpace(payload.Value), 250)
	if payload.ActionID == "project" {
		projects, err := h.as(actor).Items.WritableProjects(ctx, nil, "")
		if err != nil {
			h.web.Problem(c, http.StatusServiceUnavailable, "")
			return
		}
		for _, project := range projects {
			if strings.Contains(strings.ToLower(project.Key+" "+project.Name), strings.ToLower(search)) {
				options = append(options, ProjectOption(project))
				if len(options) == 30 {
					break
				}
			}
		}
	} else {
		field, key, ok := strings.Cut(payload.ActionID, "_")
		var metadata CreateMetadata
		if !ok || json.Unmarshal([]byte(payload.View.Metadata), &metadata) != nil || metadata.Project != key || !h.items.ValidProjectKey(key) {
			h.web.Problem(c, http.StatusBadRequest, "")
			return
		}
		choices, err := h.as(actor).Items.Choices(ctx, nil, key, field, search, 30)
		if err != nil {
			h.web.Problem(c, http.StatusServiceUnavailable, "")
			return
		}
		if payload.View.CallbackID == updateAction {
			clearLabel := map[string]string{"assignee": "Unassigned", "module": "No module", "cycle": "No cycle"}[field]
			if clearLabel != "" && strings.Contains(strings.ToLower(clearLabel), strings.ToLower(search)) {
				options = append(options, NamedOption("clear", clearLabel))
			}
		}
		for _, choice := range choices {
			options = append(options, Option(choice.ID.String(), choice.Name))
		}
	}
	c.JSON(http.StatusOK, support.H{"options": options})
}
