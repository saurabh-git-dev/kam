package base

import (
	"context"

	shared "kam/internal/core/app/queries"

	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SettingsChange runs a change and writes it to the history in the same transaction.
// work takes the area's own queries into the transaction with WithTx(tx).
func (s Controller) SettingsChange(c *gin.Context, action string, work func(context.Context, pgx.Tx) (detail string, err error)) bool {
	return s.SettingsChangeOf(c, uuid.Nil, action, work)
}

// SettingsChangeOf is a change to someone's account. The history then shows the name they have now.
func (s Controller) SettingsChangeOf(c *gin.Context, subject uuid.UUID, action string, work func(context.Context, pgx.Tx) (detail string, err error)) bool {
	ctx := c.Request.Context()
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Shared().WithTx(tx)
		if err := q.LockInstance(ctx); err != nil {
			return err
		}
		detail, err := work(ctx, tx)
		if err != nil {
			return err
		}
		return q.AddHistory(ctx, shared.AddHistoryParams{ActorID: support.Maybe(Me(c).ID), Action: action, SubjectID: support.Maybe(subject), Detail: detail})
	})
	if err != nil {
		SettingsError(c, err)
		return false
	}
	return true
}
