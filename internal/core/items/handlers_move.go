package items

import (
	"errors"
	"log"
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// MoveOptionsQuery names the project the item would go to. Without it, only the projects are given.
type MoveOptionsQuery struct {
	To string `form:"to" json:"to,omitempty"`
}

// MoveChoice is something of the target project the dialog offers.
type MoveChoice struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Picked bool      `json:"picked"`
	// Color and Icon are a status's or a label's look.
	Color string `json:"color,omitempty"`
	Icon  string `json:"icon,omitempty"`
	// Detail is a status's group, or a person's email.
	Detail string `json:"detail,omitempty"`
}

// MoveOptionsAnswer is what the move dialog shows: where the item may go and, for one project, what it would take there.
type MoveOptionsAnswer struct {
	Projects []queries.MoveTargetsRow `json:"projects"`
	States   []MoveChoice             `json:"states"`
	Labels   []MoveChoice             `json:"labels"`
	People   []MoveChoice             `json:"people"`
	Cycles   []MoveChoice             `json:"cycles"`
	Modules  []MoveChoice             `json:"modules"`
	// Dropped is what does not exist in the target, such as a label or a field, so it does not carry over.
	Dropped []string `json:"dropped"`
	// Unwatched are the people who follow the item but can't see the target, so they stop following it.
	Unwatched []string `json:"unwatched"`
	SubItems  int      `json:"subItems"`
	Relations int      `json:"relations"`
}

func (s Handlers) MoveOptions(c *gin.Context) {
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	ctx, person, key := c.Request.Context(), base.Me(c), c.Param("key")
	answer := MoveOptionsAnswer{States: []MoveChoice{}, Labels: []MoveChoice{}, People: []MoveChoice{}, Cycles: []MoveChoice{}, Modules: []MoveChoice{},
		Dropped: []string{}, Unwatched: []string{}}
	if answer.Projects, err = s.Queries.MoveTargets(ctx, queries.MoveTargetsParams{Key: key, Actor: person.ID}); err != nil {
		base.ItemError(c, err)
		return
	}
	if to := c.Query("to"); to != "" {
		rows, err := s.Queries.MoveChoices(ctx, queries.MoveChoicesParams{Key: key, ItemID: id, Actor: person.ID, Target: to})
		if err != nil {
			base.ItemError(c, err)
			return
		}
		if len(rows) == 0 {
			base.Problem(c, base.NotFound, "")
			return
		}
		lists := map[string]*[]MoveChoice{"state": &answer.States, "label": &answer.Labels, "person": &answer.People, "cycle": &answer.Cycles, "module": &answer.Modules}
		for _, row := range rows {
			switch row.Kind {
			case "dropped":
				answer.Dropped = append(answer.Dropped, row.Name)
			case "unwatched":
				answer.Unwatched = append(answer.Unwatched, row.Name)
			case "children":
				answer.SubItems, _ = strconv.Atoi(row.Name)
			case "relations":
				answer.Relations, _ = strconv.Atoi(row.Name)
			default:
				*lists[row.Kind] = append(*lists[row.Kind], MoveChoice{ID: row.ID, Name: row.Name, Picked: row.Picked, Color: row.Color, Icon: row.Icon, Detail: row.Detail})
			}
		}
	}
	c.JSON(200, answer)
}

// MoveToProjectInput is what MoveToProject reads.
type MoveToProjectInput struct {
	Project       string      `json:"project" check:"required,max=20"`
	StateID       uuid.UUID   `json:"stateId" check:"required"`
	LabelIDs      []uuid.UUID `json:"labelIds,omitempty" check:"max=200"`
	AssigneeIDs   []uuid.UUID `json:"assigneeIds,omitempty" check:"max=200"`
	CycleID       *uuid.UUID  `json:"cycleId,omitempty"`
	ModuleID      *uuid.UUID  `json:"moduleId,omitempty"`
	SkipRelations bool        `json:"skipRelations,omitempty"`
	LeaveSubItems bool        `json:"leaveSubItems,omitempty"`
}

// MoveToProjectAnswer is the item's new key.
type MoveToProjectAnswer struct {
	Key       string   `json:"key"`
	Project   string   `json:"project"`
	SubItems  []string `json:"subItems"`
	Unwatched []string `json:"unwatched"`
}

func (s Handlers) MoveToProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input MoveToProjectInput
	if !base.Bind(c, &input) {
		return
	}
	moved, err := s.Service.MoveToProject(c.Request.Context(), MoveToProject{Key: c.Param("key"), ItemID: id, Actor: base.Me(c).ID, Target: input.Project,
		StateID: input.StateID, LabelIDs: input.LabelIDs, AssigneeIDs: input.AssigneeIDs, CycleID: optionalID(input.CycleID), ModuleID: optionalID(input.ModuleID),
		SkipRelations: input.SkipRelations, LeaveSubItems: input.LeaveSubItems})
	var refused MoveRefused
	if errors.As(err, &refused) {
		base.Problem(c, base.BadRequest, string(refused))
		return
	}
	if err != nil {
		log.Printf("Moving an item to another project failed: %v", err)
		base.ItemError(c, err)
		return
	}
	answer := MoveToProjectAnswer{Key: moved.Key(), Project: moved.Project, SubItems: moved.SubItems, Unwatched: moved.Unwatched}
	if answer.SubItems == nil {
		answer.SubItems = []string{}
	}
	if answer.Unwatched == nil {
		answer.Unwatched = []string{}
	}
	c.JSON(200, answer)
}

func optionalID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}
