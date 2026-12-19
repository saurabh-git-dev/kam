package codehosts

import (
	"context"

	"kam/internal/core/base"
	"kam/internal/core/codehosts/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// HostBot is the built-in bot of one code host whose integration is on. It acts for the host, such as completing an
// item when a pull request is merged. It never listens, unlike Pilot.
type HostBot struct {
	// Host is the ID of its code host.
	Host     string `json:"host"`
	Kind     string `json:"kind" enum:"github,@codehost"`
	PersonID string `json:"personId"`
	Name     string `json:"name"`
	// MayComment lets it write a comment when it completes an item. Off at first.
	MayComment bool `json:"mayComment"`
	// Mentionable offers it in the @ picker. Only with MayComment. Off at first.
	Mentionable bool `json:"mentionable"`
}

type SetHostBotInput struct {
	MayComment  bool `json:"mayComment"`
	Mentionable bool `json:"mentionable" doc:"Only together with mayComment."`
}

func (s Handlers) ListHostBots(c *gin.Context) {
	ctx := c.Request.Context()
	if err := s.Queries.EnsureHostBots(ctx); err != nil {
		base.SettingsError(c, err)
		return
	}
	rows, err := s.Queries.HostBots(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]HostBot, len(rows))
	for i, one := range rows {
		list[i] = HostBot{Host: one.Host, Kind: one.Kind, PersonID: one.PersonID.String(), Name: one.Name, MayComment: one.MayComment, Mentionable: one.Mentionable}
	}
	base.List(c, list, "")
}

func (s Handlers) SetHostBot(c *gin.Context) {
	var in SetHostBotInput
	problems, ok := base.Read(c, &in, 1024)
	if !ok {
		return
	}
	if in.Mentionable && !in.MayComment {
		problems = append(problems, base.FieldError{Pointer: "/mentionable", Detail: "Only a bot that may comment can be mentioned."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	host, err := s.Service.HostKey(c.Request.Context(), c.Param("host"))
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if s.SettingsChange(c, "Changed a code host bot", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		count, err := q.SetHostBot(ctx, queries.SetHostBotParams{Host: host, MayComment: in.MayComment, Mentionable: in.Mentionable})
		if err == nil && count == 0 {
			err = pgx.ErrNoRows
		}
		return host, err
	}) {
		c.Status(204)
	}
}
