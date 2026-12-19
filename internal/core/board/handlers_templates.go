package board

import (
	"net/http"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/board/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) SaveTemplate(c *gin.Context) {
	var input SaveTemplateInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	input.Name, input.Title = strings.TrimSpace(input.Name), strings.TrimSpace(input.Title)
	if input.Name == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give this."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if input.LabelIDs == nil {
		input.LabelIDs = []uuid.UUID{}
	}
	person := base.Me(c)
	template := queries.CreateTemplateParams{Key: c.Param("key"), Actor: person.ID,
		Name: input.Name, Title: input.Title, Priority: input.Priority, Description: input.Description, LabelIds: input.LabelIDs}
	var err error
	if c.Param("id") == "" {
		var id uuid.UUID
		if id, err = s.Queries.CreateTemplate(c.Request.Context(), template); err != nil {
			base.PlanningError(c, err)
			return
		}
		base.Created(c, boardAddress(c), CreateTemplateAnswer{ID: id})
		return
	} else {
		id, parseErr := uuid.Parse(c.Param("id"))
		if parseErr != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		_, err = s.Queries.EditTemplate(c.Request.Context(), queries.EditTemplateParams{ID: id, Key: template.Key, Actor: template.Actor,
			Name: template.Name, Title: template.Title, Priority: template.Priority, Description: template.Description, LabelIds: template.LabelIds})
	}
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) DeleteTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	person := base.Me(c)
	_, err = s.Queries.DeleteTemplate(c.Request.Context(), queries.DeleteTemplateParams{ID: id, Key: c.Param("key"), Actor: person.ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// SaveTemplateInput is what SaveTemplate reads.
// CreateTemplateAnswer is what adding a template answers: the board lists it.
type CreateTemplateAnswer struct {
	ID uuid.UUID `json:"id"`
}

type SaveTemplateInput struct {
	Name        string      `json:"name,omitempty" check:"required,max=120"`
	Title       string      `json:"title,omitempty" check:"max=250"`
	Priority    string      `json:"priority,omitempty" check:"required" enum:"none,low,medium,high,urgent"`
	Description string      `json:"description,omitempty" check:"max=10000"`
	LabelIDs    []uuid.UUID `json:"labelIds,omitempty" check:"max=50"`
}
