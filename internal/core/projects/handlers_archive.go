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
			return "", support.Refusal("That is not the name of this project. Nothing was deleted.")
		}
		waiting, err := q.BlockedElsewhere(ctx, project.ID)
		if err != nil {
			return "", err
		}
		// The links of its files go with the project; a file linked nowhere else goes with its bytes a day after its
		// upload, by the files job.
		if err := q.DeleteProject(ctx, project.ID); err != nil {
			return "", err
		}
		if err := items.AddBlockedActivity(ctx, tx, items.AddBlockedActivityParams{ItemIds: waiting, Actor: actor}); err != nil {
			return "", err
		}
		return key + " " + project.Name, nil
	}) {
		c.Status(204)
	}
}

type ArchiveInput struct {
	Archived *bool `json:"archived,omitempty" check:"required"`
}

type DeleteInput struct {
	Name string `json:"name,omitempty" check:"max=4000"`
}
