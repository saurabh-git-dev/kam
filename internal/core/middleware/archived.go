package middleware

import (
	"errors"
	"net/http"

	"kam/internal/core/base"
	"kam/internal/core/middleware/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// RefuseArchivedChanges refuses changes in an archived project and says why. The database refuses them as well.
func (s Middleware) RefuseArchivedChanges(c *gin.Context) {
	if c.Request.Method != http.MethodPost || c.Param("key") == "" {
		return
	}
	// What is left there, and what only concerns the person who reads.
	if base.Flagged(c, base.OpenWhenArchived) {
		return
	}
	archived, err := s.Queries.ProjectArchived(c.Request.Context(), queries.ProjectArchivedParams{Key: c.Param("key"), Actor: base.Me(c).ID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.Internal, "")
	} else if archived {
		base.Problem(c, base.Conflict, "This project is archived, so nothing in it can be changed. Restore it first.")
	}
}
