package board

import (
	"net/http"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/board/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) SaveModule(c *gin.Context) {
	var input SaveModuleInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give this."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	actor := base.Me(c)
	args := queries.NewModuleParams{Key: c.Param("key"),
		Actor: actor.ID, Name: strings.TrimSpace(input.Name)}
	if value := c.Param("module"); value != "" {
		id, err := uuid.Parse(value)
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		_, err = s.Queries.UpdateModule(c.Request.Context(), queries.UpdateModuleParams{
			Key: args.Key, Actor: args.Actor, Name: args.Name,
			ModuleID: id,
		})
		if err != nil {
			base.PlanningError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
		return
	}
	id, err := s.Queries.NewModule(c.Request.Context(), args)
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	base.Created(c, boardAddress(c), SaveModuleAnswer{ID: id})
}

func (s Handlers) SetModuleItems(c *gin.Context) {
	id, err := uuid.Parse(c.Param("module"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input SetModuleItemsInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	if base.Refuse(c, append(problems, bulkIDProblems("#/itemIds", input.ItemIDs)...)...) {
		return
	}
	actor := base.Me(c)
	count, err := s.Queries.SetModuleItems(c.Request.Context(), queries.SetModuleItemsParams{
		Key: c.Param("key"), Actor: actor.ID,
		ModuleID: id, ItemIds: input.ItemIDs, Linked: *input.Linked,
	})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	if int(count) != len(input.ItemIDs) {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(http.StatusNoContent)
}

// DeletePlan removes a cycle or a module. Its work items stay.
func (s Handlers) DeletePlan(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param(kind))
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		actor := base.Me(c)
		scope := queries.DeleteCycleParams{Key: c.Param("key"), Actor: actor.ID, CycleID: id}
		if kind == "cycle" {
			_, err = s.Queries.DeleteCycle(c.Request.Context(), scope)
		} else {
			_, err = s.Queries.DeleteModule(c.Request.Context(), queries.DeleteModuleParams{Key: scope.Key, Actor: scope.Actor, ModuleID: id})
		}
		if err != nil {
			base.PlanningError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// SaveModuleInput is what SaveModule reads.
type SaveModuleInput struct {
	Name string `json:"name,omitempty" check:"required,max=120"`
}

// SetModuleItemsInput is what SetModuleItems reads.
type SetModuleItemsInput struct {
	ItemIDs []uuid.UUID `json:"itemIds,omitempty" check:"required,max=1700"`
	Linked  *bool       `json:"linked,omitempty" check:"required"`
}

// SaveModuleAnswer is what SaveModule answers.
type SaveModuleAnswer struct {
	ID uuid.UUID `json:"id"`
}
