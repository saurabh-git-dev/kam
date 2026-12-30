package pilot

import (
	"context"
	"errors"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type WaitSessionInput struct {
	Text string `json:"text" check:"min=1,max=10000"`
}

// WaitSession keeps a message written while Pilot answers in the chat. It waits there, and the next answer takes every
// message that waits. When no answer runs after all, that answer starts now.
func (s Handlers) WaitSession(c *gin.Context) {
	var input WaitSessionInput
	if problems, ok := base.Read(c, &input, 65536); !ok || base.Refuse(c, problems...) {
		return
	}
	text := strings.TrimSpace(input.Text)
	if text == "" {
		base.Refuse(c, base.FieldError{Pointer: "#/text", Detail: "Write a question."})
		return
	}
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if session.Locked {
		aiError(c, Refusal{Status: 409, Message: "This chat is locked, because you no longer have access to a project it has read. Start a new chat."})
		return
	}
	ctx := c.Request.Context()
	if off, err := s.Service.PlaceTurnedOff(ctx, session.Surface); err != nil || off {
		if err == nil {
			err = Refusal{Status: 409, Message: "An admin turned Pilot off here."}
		}
		aiError(c, err)
		return
	}
	_, err = s.Queries.AddWaitingMessage(ctx, queries.AddWaitingMessageParams{SessionID: session.ID, Content: engine.Said(text).Content, Text: text})
	if errors.Is(err, pgx.ErrNoRows) {
		aiError(c, Refusal{Status: 429, Message: "Too many of your messages wait for Pilot here. Wait for its answer."})
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	go s.Service.answerSession(context.WithoutCancel(ctx), session.ID, "message")
	c.Status(204)
}
