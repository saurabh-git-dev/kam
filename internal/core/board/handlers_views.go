package board

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/board/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// viewDisplay is how a list is arranged. Empty values mean the usual arrangement: by status, in manual order.
type viewDisplay struct {
	ShowCancelled bool `json:"showCancelled,omitempty"`
	// Labels and Assignees show items with any of them; an older view kept one in Label or Assignee.
	Labels    []string    `json:"labels,omitempty" check:"max=50" doc:"Ids, or none for items without any."`
	Assignees []string    `json:"assignees,omitempty" check:"max=50" doc:"Ids, or none for items without any."`
	Label     string      `json:"label,omitempty" format:"uuid" doc:"An older view's one label; read as labels."`
	Assignee  string      `json:"assignee,omitempty" check:"max=36" doc:"An older view's one person or none; read as assignees."`
	Cycle     string      `json:"cycle,omitempty" check:"max=36" doc:"An id, or none for items without one."`
	Module    string      `json:"module,omitempty" check:"max=36" doc:"An id, or none for items without one."`
	States    []uuid.UUID `json:"states,omitempty" check:"max=50" doc:"The statuses to show, when not all."`
	// Removed are statuses taken out of every column: their items don't show, and no column comes back for them.
	Removed []uuid.UUID `json:"removed,omitempty" check:"max=50"`
	Snooze  string      `json:"snooze,omitempty" enum:"active,snoozed,all"`
	Group   string      `json:"group,omitempty" enum:"state,stateGroup,priority,assignee,label,none"`
	Sort    string      `json:"sort,omitempty" enum:"manual,priority,due,created,oldest,updated,title"`
	Hidden  []string    `json:"hidden,omitempty" check:"max=15" enum:"type,priority,assignee,dates,labels,module,cycle,state,parent,blockers,children,comments,attachments,links,development"`
	// Fields are the own fields of the project to show. FieldFilters hold "set", "none" or a choice or person for each.
	Fields       []uuid.UUID          `json:"fields,omitempty" check:"max=30"`
	FieldFilters map[uuid.UUID]string `json:"fieldFilters,omitempty" check:"max=30"`
	// Columns are how the view groups items by status. Without them, each status is a column.
	Columns []ViewColumn `json:"columns,omitempty" check:"max=50"`
}

// ViewColumn is one column of a view: any statuses under a name, an icon and a colour, each status in one column.
type ViewColumn struct {
	ID     string      `json:"id" check:"required,max=64"`
	Name   string      `json:"name" check:"required,max=120"`
	Icon   string      `json:"icon,omitempty" enum:"@icon"`
	Color  string      `json:"color,omitempty" check:"max=7"`
	States []uuid.UUID `json:"states" check:"max=50"`
	Hidden bool        `json:"hidden,omitempty"`
	Sort   string      `json:"sort,omitempty" enum:"manual,status,priority,due,created,oldest,updated,title" doc:"This column's own order; empty follows the view's."`
	// DefaultState is the status an item dropped into the column takes; without one, the board asks which.
	// Not "default", which API clients rename as a reserved word.
	DefaultState *uuid.UUID `json:"defaultState,omitempty" doc:"One of the column's statuses."`
}

// problems are what the tags of a display cannot say: each field filter is "set", "none" or an id, each label or
// person "none" or an id, and each status and column is in a view once.
func (v viewDisplay) problems() []base.FieldError {
	var wrong []base.FieldError
	for field, is := range v.FieldFilters {
		if is != "set" && is != "none" && uuid.Validate(is) != nil {
			wrong = append(wrong, base.FieldError{Pointer: "#/display/fieldFilters/" + field.String(), Detail: "Use set, none or an id."})
		}
	}
	for _, list := range []struct {
		name string
		ids  []string
	}{{"labels", v.Labels}, {"assignees", v.Assignees}} {
		for i, id := range list.ids {
			if id != "none" && uuid.Validate(id) != nil {
				wrong = append(wrong, base.FieldError{Pointer: "#/display/" + list.name + "/" + strconv.Itoa(i), Detail: "Use none or an id."})
			}
		}
	}
	columns, states := map[string]bool{}, map[uuid.UUID]bool{}
	for i, column := range v.Columns {
		at := "#/display/columns/" + strconv.Itoa(i)
		if columns[column.ID] {
			wrong = append(wrong, base.FieldError{Pointer: at + "/id", Detail: "Give each column its own id."})
		}
		columns[column.ID] = true
		if strings.TrimSpace(column.Name) == "" {
			wrong = append(wrong, base.FieldError{Pointer: at + "/name", Detail: "Give this."})
		}
		for _, state := range column.States {
			if states[state] {
				wrong = append(wrong, base.FieldError{Pointer: at + "/states", Detail: "A status can be in one column of a view only."})
			}
			states[state] = true
		}
		if column.DefaultState != nil && !slices.Contains(column.States, *column.DefaultState) {
			wrong = append(wrong, base.FieldError{Pointer: at + "/defaultState", Detail: "Use one of the column's statuses."})
		}
	}
	for i, state := range v.Removed {
		if states[state] {
			wrong = append(wrong, base.FieldError{Pointer: "#/display/removed/" + strconv.Itoa(i), Detail: "A removed status is in no column."})
		}
	}
	return wrong
}

// ViewLayouts are the ways to show a project's items. The table of saved views allows the same ones.
var ViewLayouts = []string{"board", "list", "table", "calendar", "timeline"}

// readView reads a view to save, with what its tags cannot check.
func readView(c *gin.Context) (ViewInput, string, bool) {
	var v ViewInput
	problems, ok := base.Read(c, &v, 16384)
	if !ok {
		return v, "", false
	}
	problems = append(problems, v.Display.problems()...)
	if strings.TrimSpace(v.Name) == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give this."})
	}
	if base.Refuse(c, problems...) {
		return v, "", false
	}
	display, err := json.Marshal(v.Display)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return v, "", false
	}
	if v.Visibility == "" {
		v.Visibility = "private"
	}
	if v.Icon == "" {
		v.Icon = "layers"
	}
	v.Name = strings.TrimSpace(v.Name)
	return v, string(display), true
}

func (s Handlers) CreateView(c *gin.Context) {
	v, display, ok := readView(c)
	if !ok {
		return
	}
	id, err := s.Queries.CreateView(c.Request.Context(), queries.CreateViewParams{
		Key: c.Param("key"), Actor: base.Me(c).ID, Name: v.Name, Icon: v.Icon, Layout: v.Layout, Search: v.Search,
		Priority: v.Priority, OnlyMine: v.OnlyMine, Visibility: v.Visibility, Display: display})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	c.JSON(200, SaveViewAnswer{ID: id})
}

func (s Handlers) UpdateView(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	v, display, ok := readView(c)
	if !ok {
		return
	}
	_, err = s.Queries.UpdateView(c.Request.Context(), queries.UpdateViewParams{
		Key: c.Param("key"), Actor: base.Me(c).ID, ID: id, Name: v.Name, Icon: v.Icon, Layout: v.Layout, Search: v.Search,
		Priority: v.Priority, OnlyMine: v.OnlyMine, Visibility: v.Visibility, Display: display, Position: v.Position})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) DeleteView(c *gin.Context) {
	person := base.Me(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	_, err = s.Queries.DeleteView(c.Request.Context(), queries.DeleteViewParams{Key: c.Param("key"), Actor: person.ID, ID: id})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// ChooseView sets the view that opens first for the reader, or with no id goes back to the project's default.
func (s Handlers) ChooseView(c *gin.Context) {
	var v ChooseViewInput
	if problems, ok := base.Read(c, &v, 1024); !ok || base.Refuse(c, problems...) {
		return
	}
	var chosen pgtype.UUID
	if v.ID != nil {
		chosen = pgtype.UUID{Bytes: *v.ID, Valid: true}
	}
	got, err := s.Queries.ChooseView(c.Request.Context(), queries.ChooseViewParams{Key: c.Param("key"), Actor: base.Me(c).ID, ID: chosen})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if got.Found == 0 || (v.ID != nil && got.Chosen == 0) {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(204)
}

func (s Handlers) EditWorkflow(label, remove bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		person := base.Me(c)
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		scope := queries.RemoveStateParams{Key: c.Param("key"), Actor: person.ID, ID: id}
		ctx := c.Request.Context()
		if remove {
			if label {
				removed, removeErr := s.Queries.RemoveLabel(ctx, queries.RemoveLabelParams(scope))
				err = removeErr
				if err == nil && !removed {
					base.Problem(c, base.Conflict, "Triage is a required project label. You can remove it from individual items.")
					return
				}
			} else {
				result, removeErr := s.Queries.RemoveState(ctx, scope)
				err = removeErr
				if err == nil && !result.Removed {
					base.Problem(c, base.Conflict, "Keep the duplicate state and at least one backlog state. Move items before deleting a state.")
					return
				}
			}
		} else {
			var v EditWorkflowInput
			problems, ok := base.Read(c, &v, 4096)
			if !ok {
				return
			}
			problems = append(problems, workflowProblems(v.Name, v.Color)...)
			if !label {
				problems = append(problems, aliasProblems(v.Aliases)...)
			}
			if base.Refuse(c, problems...) {
				return
			}
			name := strings.TrimSpace(v.Name)
			if label {
				_, err = s.Queries.EditLabel(ctx, queries.EditLabelParams{Key: scope.Key, Actor: scope.Actor, ID: id, Name: name, Color: v.Color, Icon: v.Icon, Position: v.Position})
			} else {
				_, err = s.Queries.EditState(ctx, queries.EditStateParams{Key: scope.Key, Actor: scope.Actor, ID: id, Name: name, Color: v.Color, Icon: v.Icon, Position: v.Position, Aliases: normalizeStateAliases(v.Aliases)})
			}
		}
		if err != nil {
			base.PlanningError(c, err)
			return
		}
		c.Status(204)
	}
}

// ViewInput is what CreateView and UpdateView read.
type ViewInput struct {
	Name       string      `json:"name,omitempty" check:"required,max=120"`
	Icon       string      `json:"icon,omitempty" enum:"@icon"`
	Layout     string      `json:"layout,omitempty" check:"required" enum:"board,list,table,calendar,timeline"`
	Search     string      `json:"search,omitempty" check:"max=4000"`
	Priority   string      `json:"priority,omitempty" enum:"none,low,medium,high,urgent"`
	OnlyMine   bool        `json:"onlyMine,omitempty"`
	Visibility string      `json:"visibility,omitempty" enum:"private,project" doc:"Who has the view as a tab: its owner only, or everyone in the project."`
	Position   *int32      `json:"position,omitempty" check:"min=0" doc:"Where the view sits among the reader's tabs; left out, it stays."`
	Display    viewDisplay `json:"display,omitzero"`
}

// ChooseViewInput is what ChooseView reads.
type ChooseViewInput struct {
	ID *uuid.UUID `json:"id,omitempty" doc:"The view to open first; left out, the project's default view."`
}

// EditWorkflowInput is what EditWorkflow reads.
type EditWorkflowInput struct {
	Name     string   `json:"name,omitempty" check:"required,max=120"`
	Color    string   `json:"color,omitempty" check:"max=7"`
	Icon     string   `json:"icon,omitempty" enum:"@icon"`
	Position int32    `json:"position,omitempty" check:"min=0"`
	Aliases  []string `json:"aliases,omitempty" check:"max=20"`
}

// SaveViewAnswer is what CreateView answers.
type SaveViewAnswer struct {
	ID uuid.UUID `json:"id"`
}
