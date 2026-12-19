package projects

import (
	"context"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/items"
	"kam/internal/core/projects/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Archive makes a project read-only for everyone, or brings it back.
func (s Handlers) Archive(c *gin.Context) {
	var input ArchiveInput
	if !base.Bind(c, &input) {
		return
	}
	action := "Restored a project"
	if *input.Archived {
		action = "Archived a project"
	}
	key := c.Param("key")
	if s.SettingsChange(c, action, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		name, err := q.ArchiveProject(ctx, queries.ArchiveProjectParams{Key: key, Actor: base.Me(c).ID, Archived: *input.Archived})
		return key + " " + name, err
	}) {
		c.Status(204)
	}
}

// Delete removes an archived project with everything in it, for good.
func (s Handlers) Delete(c *gin.Context) {
	var input DeleteInput
	if !base.Bind(c, &input) {
		return
	}
	key, actor := c.Param("key"), base.Me(c).ID
	if s.SettingsChange(c, "Deleted a project", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		project, err := q.ProjectToDelete(ctx, queries.ProjectToDeleteParams{Key: key, Actor: actor})
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(input.Name) != project.Name {
			return "", support.Kept("That is not the name of this project. Nothing was deleted.")
		}
		waiting, err := q.BlockedElsewhere(ctx, project.ID)
		if err != nil {
			return "", err
		}
		// The rows of the files go with the project, so the files themselves are put on the list to delete first.
		if err := q.DiscardProjectFiles(ctx, project.ID); err != nil {
			return "", err
		}
		if err := q.DeleteProject(ctx, project.ID); err != nil {
			return "", err
		}
		if err := items.NoteBlocked(ctx, tx, items.NoteBlockedParams{ItemIds: waiting, Actor: actor}); err != nil {
			return "", err
		}
		return key + " " + project.Name, nil
	}) {
		c.Status(204)
	}
}

// ArchiveInput is what Archive reads.
type ArchiveInput struct {
	Archived *bool `json:"archived,omitempty" check:"required"`
}

// DeleteInput is what Delete reads.
type DeleteInput struct {
	Name string `json:"name,omitempty" check:"max=4000"`
}
