package bots

import (
	"context"

	"kam/internal/core/base"
	"kam/internal/core/bots/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Handlers answer the routes of bots.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, service Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service}
}

// Bot is one bot, with what its description in code says of it.
type Bot struct {
	ID          uuid.UUID `json:"id"`
	PersonID    uuid.UUID `json:"personId"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	// Mentionable bots are offered in the @ picker and hear of each mention.
	Mentionable bool `json:"mentionable"`
	// Access is where its rights come from: delegated bots act for whoever asks them, own bots have a role in each
	// project that adds them.
	Access  string `json:"access" enum:"delegated,own"`
	Enabled bool   `json:"enabled"`
}

type SetBotInput struct {
	Enabled bool `json:"enabled"`
}

func (s Handlers) ListBots(c *gin.Context) {
	rows, err := s.Queries.Bots(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := []Bot{}
	for _, one := range rows {
		// A bot whose integration is out of the build is not shown.
		if kind, ok := s.Service.Described(one.Key); ok {
			list = append(list, Bot{ID: one.ID, PersonID: one.PersonID, Kind: one.Key, Name: one.Name, Description: kind.Description,
				Mentionable: kind.Mentionable, Access: string(kind.Access), Enabled: one.Enabled})
		}
	}
	base.List(c, list, "")
}

func (s Handlers) SetBot(c *gin.Context) {
	var in SetBotInput
	problems, ok := base.Read(c, &in, 1024)
	if !ok || base.Refuse(c, problems...) {
		return
	}
	id, err := uuid.Parse(c.Param("bot"))
	if err != nil {
		base.SettingsError(c, pgx.ErrNoRows)
		return
	}
	if s.SettingsChange(c, "Changed a bot", func(ctx context.Context, tx pgx.Tx) (string, error) {
		count, err := s.Queries.WithTx(tx).SetBot(ctx, queries.SetBotParams{ID: id, Enabled: in.Enabled})
		if err == nil && count == 0 {
			err = pgx.ErrNoRows
		}
		return id.String(), err
	}) {
		c.Status(204)
	}
}
