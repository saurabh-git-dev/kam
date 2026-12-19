package board

import (
	"strconv"
	"strings"
	"time"

	"kam/internal/core/base"
	"kam/internal/core/board/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) SaveCycle(c *gin.Context) {
	var input SaveCycleInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give this."})
	}
	// The tags hold both dates to the form 2026-12-31; a wrong one is already a problem.
	start, e1 := time.Parse(time.DateOnly, input.StartDate)
	end, e2 := time.Parse(time.DateOnly, input.EndDate)
	if e1 == nil && e2 == nil && end.Before(start) {
		problems = append(problems, base.FieldError{Pointer: "#/endDate", Detail: "The end date can't be before the start date."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	p := base.Me(c)
	if key := c.Param("cycle"); key != "" {
		id, err := uuid.Parse(key)
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		_, err = s.Queries.UpdateCycle(c.Request.Context(), queries.UpdateCycleParams{
			Key: c.Param("key"), CycleID: id, Actor: p.ID,
			Name: strings.TrimSpace(input.Name), StartDate: input.StartDate, EndDate: input.EndDate,
		})
		if err != nil {
			base.PlanningError(c, err)
			return
		}
		c.Status(204)
		return
	}
	id, err := s.Queries.NewCycle(c.Request.Context(), queries.NewCycleParams{Key: c.Param("key"), Actor: p.ID, Name: strings.TrimSpace(input.Name), StartDate: input.StartDate, EndDate: input.EndDate})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	base.Created(c, boardAddress(c), SaveCycleAnswer{ID: id})
}

func (s Handlers) MoveCycleItems(c *gin.Context) {
	var input MoveCycleItemsInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	problems = append(problems, bulkIDProblems("#/itemIds", input.ItemIDs)...)
	switch {
	case input.SourceID == nil && input.DestinationID == nil:
		problems = append(problems, base.FieldError{Pointer: "#/destinationId", Detail: "Give the cycle to move from or to."})
	case input.SourceID != nil && input.DestinationID != nil && *input.SourceID == *input.DestinationID:
		problems = append(problems, base.FieldError{Pointer: "#/destinationId", Detail: "Choose a different cycle than the one they are in."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	p := base.Me(c)
	args := queries.MoveCycleItemsParams{Key: c.Param("key"), Actor: p.ID, ItemIds: input.ItemIDs}
	if input.SourceID != nil {
		args.SourceID = pgtype.UUID{Bytes: *input.SourceID, Valid: true}
	}
	if input.DestinationID != nil {
		args.DestinationID = pgtype.UUID{Bytes: *input.DestinationID, Valid: true}
	}
	count, err := s.Queries.MoveCycleItems(c.Request.Context(), args)
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	if int(count) != len(input.ItemIDs) {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(204)
}

// bulkIDProblems names each id of a list of items that is the zero id or given twice, as items.ValidBulkIDs refuses.
// The tag of the list says it is not empty; 1700 is more ids than the 64 KB body holds.
func bulkIDProblems(at string, ids []uuid.UUID) []base.FieldError {
	var wrong []base.FieldError
	seen := make(map[uuid.UUID]bool, len(ids))
	for i, id := range ids {
		if id == uuid.Nil || seen[id] {
			wrong = append(wrong, base.FieldError{Pointer: at + "/" + strconv.Itoa(i), Detail: "Give each item once, by its id."})
		}
		seen[id] = true
	}
	return wrong
}

// SaveCycleInput is what SaveCycle reads.
type SaveCycleInput struct {
	Name      string `json:"name,omitempty" check:"required,max=120"`
	StartDate string `json:"startDate,omitempty" check:"required" format:"date"`
	EndDate   string `json:"endDate,omitempty" check:"required" format:"date"`
}

// MoveCycleItemsInput is what MoveCycleItems reads.
type MoveCycleItemsInput struct {
	ItemIDs       []uuid.UUID `json:"itemIds,omitempty" check:"required,max=1700"`
	SourceID      *uuid.UUID  `json:"sourceId,omitempty"`
	DestinationID *uuid.UUID  `json:"destinationId,omitempty"`
}

// SaveCycleAnswer is what SaveCycle answers.
type SaveCycleAnswer struct {
	ID uuid.UUID `json:"id"`
}
