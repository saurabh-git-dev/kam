package items

import (
	"net/http"
	"sort"
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// TextVersions lists the versions of the description, or of one comment, deleted or not.
func (s Handlers) TextVersions(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var comment *int64
	if raw := c.Query("comment"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			base.Problem(c, base.BadRequest, "")
			return
		}
		comment = &id
	}
	rows, err := s.Queries.TextVersions(c.Request.Context(), queries.TextVersionsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, CommentID: comment})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, TextVersionsAnswer{Versions: rows})
}

// CommentChange brings a deleted comment back, or deletes it for good.
func (s Handlers) CommentChange(purge bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope, ok := base.DetailScope(c)
		if !ok {
			return
		}
		id, err := strconv.ParseInt(c.Param("comment"), 10, 64)
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		err = s.Tx(c.Request.Context(), func(tx pgx.Tx) error {
			q, count := s.Queries.WithTx(tx), int64(0)
			var err error
			if purge {
				if err = q.LoosenReplies(c.Request.Context(), id); err == nil {
					count, err = q.PurgeComment(c.Request.Context(), queries.PurgeCommentParams{ID: id, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
				}
			} else {
				count, err = q.RestoreComment(c.Request.Context(), queries.RestoreCommentParams{ID: id, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
			}
			if err == nil && count == 0 {
				err = pgx.ErrNoRows
			}
			return err
		})
		if err != nil {
			base.ItemError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// TextVersionsQuery names a comment; without one the versions are the description's.
type TextVersionsQuery struct {
	Comment int64 `json:"comment,omitempty"`
}

// TextVersionsAnswer is the versions of a text, newest first.
type TextVersionsAnswer struct {
	Versions []queries.TextVersionsRow `json:"versions"`
}

// withCommentEdits puts the edits of comments in the history, in time order, as "comment edited" entries that name the
// comment. Their IDs are below zero, apart from the history's own.
func withCommentEdits(history []queries.ItemHistoryRow, edits []queries.CommentEditsRow) []queries.ItemHistoryRow {
	if len(edits) == 0 {
		return history
	}
	for _, e := range edits {
		history = append(history, queries.ItemHistoryRow{ID: -e.ID, Field: "comment edited", At: e.EditedAt, Name: e.Name, ActorID: e.EditedBy,
			Mine: e.Mine, NewValue: strconv.FormatInt(e.CommentID, 10)})
	}
	sort.SliceStable(history, func(i, j int) bool { return history[i].At.Time.Before(history[j].At.Time) })
	return history
}
