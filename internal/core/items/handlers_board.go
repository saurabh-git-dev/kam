package items

import (
	"errors"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s Handlers) AddItem(c *gin.Context) {
	var input AddItemInput
	problems, ok := base.Read(c, &input, 16384)
	if !ok {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		problems = append(problems, base.FieldError{Pointer: "#/title", Detail: "Give this."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	person := base.Me(c)
	parent := c.Param("item")
	if parent != "" && uuid.Validate(parent) != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	tq := s.Queries.WithTx(tx)
	item, err := tq.AddItem(ctx, queries.AddItemParams{Parent: parent, Key: c.Param("key"), Actor: person.ID, Title: input.Title, StateID: input.StateID})
	if err == nil && input.TemplateID != uuid.Nil {
		_, err = tq.ApplyTemplate(ctx, queries.ApplyTemplateParams{ID: input.TemplateID, Key: c.Param("key"), Actor: person.ID, ItemID: item.ID})
		if err == nil {
			err = tq.SaveTextVersion(ctx, queries.SaveTextVersionParams{ItemID: item.ID, EditedBy: person.ID})
		}
	}
	project := c.Param("key")
	label := func(ids []uuid.UUID, selected bool) {
		for _, id := range ids {
			if err == nil {
				_, err = tq.ToggleItemLabel(ctx, queries.ToggleItemLabelParams{Key: project, Actor: person.ID, ItemID: item.ID, LabelID: id, Selected: selected})
			}
		}
	}
	label(input.WithoutLabelIDs, false)
	label(input.LabelIDs, true)
	if err == nil && input.Priority != "" {
		_, err = tq.BulkEditItemProperties(ctx, queries.BulkEditItemPropertiesParams{Key: project, Actor: person.ID, ItemIds: []uuid.UUID{item.ID}, Priority: input.Priority})
	}
	if err == nil && (input.ModuleID != nil || input.CycleID != nil) {
		plan := queries.PlanItemParams{Key: project, Actor: person.ID, ItemID: item.ID}
		if input.ModuleID != nil {
			plan.ModuleID = support.Maybe(*input.ModuleID)
		}
		if input.CycleID != nil {
			plan.CycleID = support.Maybe(*input.CycleID)
		}
		_, err = tq.PlanItem(ctx, plan)
	}
	for _, id := range input.AssigneeIDs {
		if err == nil {
			_, err = tq.ToggleItemAssignee(ctx, queries.ToggleItemAssigneeParams{Key: project, Actor: person.ID, ItemID: item.ID, PersonID: id, Selected: true})
		}
	}
	if err == nil && input.Watch {
		_, err = tq.SetWatching(ctx, queries.SetWatchingParams{Key: project, Actor: person.ID, ItemID: item.ID, Watching: true})
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.Created(c, "/api/v1/projects/"+project+"/items/"+item.ID.String(), item)
}

func (s Handlers) MoveItem(c *gin.Context) {
	var input MoveItemInput
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	if !base.Bind(c, &input) {
		return
	}
	s.moveItems(c, []uuid.UUID{id}, input.StateID, input.Anyway)
}

func (s Handlers) BulkMove(c *gin.Context) {
	var input BulkMoveInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok || base.Refuse(c, append(problems, bulkIDs("#/itemIds", input.ItemIDs)...)...) {
		return
	}
	s.moveItems(c, input.ItemIDs, input.StateID, input.Anyway)
}

// bulkIDs finds a list of items that names one twice. The tags already hold it to 1 to 1680 ids, all that the
// largest body can carry.
func bulkIDs(pointer string, ids []uuid.UUID) []base.FieldError {
	if !ValidBulkIDs(ids) {
		return []base.FieldError{{Pointer: pointer, Detail: "Give each item once, by its id."}}
	}
	return nil
}

func (s Handlers) moveItems(c *gin.Context, ids []uuid.UUID, state uuid.UUID, anyway bool) {
	person := base.Me(c)
	count, err := MoveItems(c.Request.Context(), s.DB, queries.MoveItemsParams{Key: c.Param("key"), Actor: person.ID, ItemIds: ids, StateID: state}, anyway)
	if err != nil {
		moveError(c, err)
		return
	}
	if int(count) != len(ids) {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(204)
}

func (s Handlers) SetItemParent(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SetItemParentInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.ParentID == nil {
		problems = append(problems, base.FieldError{Pointer: "#/parentId", Detail: "Give this, or empty text for no parent."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	_, err = q.LockParentChange(ctx, queries.LockParentChangeParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	_, err = q.SetItemParent(ctx, queries.SetItemParentParams{Parent: *input.ParentID, Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID})
	if err == nil {
		err = tx.Commit(ctx)
	}
	var dbErr *pgconn.PgError
	if errors.As(err, &dbErr) && (dbErr.ConstraintName == "item_parent_distinct" || dbErr.ConstraintName == "item_parent_acyclic") {
		base.Problem(c, base.Conflict, "The selected parent would create a circular hierarchy.")
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// AddItemInput is what AddItem reads.
type AddItemInput struct {
	// The second list takes away labels that come with the template.
	LabelIDs        []uuid.UUID `json:"labelIds,omitempty" check:"max=50"`
	WithoutLabelIDs []uuid.UUID `json:"withoutLabelIds,omitempty" check:"max=50"`
	AssigneeIDs     []uuid.UUID `json:"assigneeIds,omitempty" check:"max=50"`
	Title           string      `json:"title,omitempty" check:"required,max=250"`
	Priority        string      `json:"priority,omitempty" enum:"none,low,medium,high,urgent"`
	StateID         uuid.UUID   `json:"stateId,omitempty" check:"required"`
	TemplateID      uuid.UUID   `json:"templateId,omitempty"`
	ModuleID        *uuid.UUID  `json:"moduleId,omitempty"`
	CycleID         *uuid.UUID  `json:"cycleId,omitempty"`
	// Watch is whether the person hears of changes. Without it, only being assigned counts.
	Watch bool `json:"watch,omitempty"`
}

// MoveItemInput is what MoveItem reads.
type MoveItemInput struct {
	StateID uuid.UUID `json:"stateId,omitempty" check:"required"`
	Anyway  bool      `json:"anyway,omitempty"`
}

// BulkMoveInput is what BulkMove reads.
type BulkMoveInput struct {
	ItemIDs []uuid.UUID `json:"itemIds,omitempty" check:"required,max=1680"`
	StateID uuid.UUID   `json:"stateId,omitempty" check:"required"`
	Anyway  bool        `json:"anyway,omitempty"`
}

// SetItemParentInput is what SetItemParent reads.
type SetItemParentInput struct {
	// Empty text takes the item out from under its parent.
	ParentID *string `json:"parentId,omitempty" format:"uuid"`
}
