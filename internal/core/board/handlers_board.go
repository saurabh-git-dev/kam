package board

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"kam/internal/core/base"
	"kam/internal/core/board/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) Board(c *gin.Context) {
	person := base.Me(c)
	scope := queries.BoardStatesParams{Key: c.Param("key"), Actor: person.ID}
	states, err := s.Queries.BoardStates(c.Request.Context(), scope)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if len(states) == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	load, older, err := boardRequest(c, scope)
	if err != nil {
		base.Problem(c, base.BadRequest, err.Error())
		return
	}
	rows, err := s.Queries.BoardItems(c.Request.Context(), load)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	items, related := []queries.BoardItemsRow{}, []queries.BoardItemsRow{}
	shown := map[uuid.UUID]bool{}
	for _, row := range rows {
		shown[row.ID] = true
		if row.Context {
			related = append(related, row)
		} else {
			items = append(items, row)
		}
	}
	// How many older closed items in each status are not loaded yet. Calendar and Timeline load a date range instead.
	remaining := map[uuid.UUID]int32{}
	if load.RangeFrom == "" {
		counts, err := s.Queries.BoardOlderCounts(c.Request.Context(), queries.BoardOlderCountsParams{
			Key: load.Key, Actor: load.Actor, Search: load.Search, State: load.State,
			Priority: load.Priority, Cycle: load.Cycle, Module: load.Module, Label: load.Label, Assignee: load.Assignee,
			Mine: load.Mine, Snooze: load.Snooze,
		})
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		for _, row := range counts {
			if left := row.Older - min(older[row.StateID.String()], row.Older); left > 0 {
				remaining[row.StateID] = left
			}
		}
	}
	planScope := queries.ListModulesParams{Key: scope.Key, Actor: scope.Actor}
	modules, err := s.Queries.ListModules(c.Request.Context(), planScope)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	cycles, err := s.Queries.ListCycles(c.Request.Context(), queries.ListCyclesParams(planScope))
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	labels, err := s.Queries.ProjectLabels(c.Request.Context(), queries.ProjectLabelsParams(planScope))
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	views, err := s.Queries.ListViews(c.Request.Context(), queries.ListViewsParams{Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	people, err := s.Service.boardPeople(c.Request.Context(), planScope.Key, planScope.Actor)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	templates, err := s.Queries.ListTemplates(c.Request.Context(), queries.ListTemplatesParams(planScope))
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	references, err := s.Queries.BoardRelationItems(c.Request.Context(), queries.BoardRelationItemsParams{Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	restricted, err := s.Queries.RestrictedRelationKeys(c.Request.Context(), queries.RestrictedRelationKeysParams{Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	fields, values, err := s.Service.BoardFields(c.Request.Context(), queries.ProjectFieldsParams(planScope))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	for id := range values {
		if !shown[id] {
			delete(values, id)
		}
	}
	answer := BoardAnswer{}
	if c.Query("usage") == "1" {
		usage, err := s.Queries.BoardUsage(c.Request.Context(), queries.BoardUsageParams{Key: scope.Key, Actor: scope.Actor})
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		used := map[string]map[uuid.UUID]int32{"state": {}, "label": {}}
		for _, row := range usage {
			used[row.Kind][row.ID] = row.Used
		}
		answer.Usage = &BoardUsage{States: used["state"], Labels: used["label"]}
	}
	rule, err := s.Queries.BlockedRule(c.Request.Context(), queries.BlockedRuleParams(planScope))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer.Related, answer.Older, answer.BlockedRule, answer.FieldValues = related, remaining, rule, values
	answer.Fields = make([]Field, len(fields))
	for i, field := range fields {
		row := field.ProjectFieldsRow
		answer.Fields[i] = Field{row.ID, row.Name, row.Kind, row.Hint, row.Position, row.Archived, row.Used, field.Options}
	}
	answer.RestrictedRelations = make([]RestrictedRef, len(restricted))
	for i, row := range restricted {
		answer.RestrictedRelations[i] = RestrictedRef(row)
	}
	answer.Views = make([]View, len(views))
	for i, row := range views {
		answer.Views[i] = View{ID: row.ID, Slug: row.Slug, Name: row.Name, Icon: row.Icon, Layout: row.Layout, Search: row.Search, Priority: row.Priority,
			OnlyMine: row.OnlyMine, Visibility: row.Visibility, ProjectDefault: row.ProjectDefault, Position: row.Position,
			UpdatedAt: row.UpdatedAt.Time, Display: row.Display, Owned: row.Owned, CanEdit: row.CanEdit, Chosen: row.Chosen}
	}
	answer.References, answer.People, answer.Templates = references, people, templates
	answer.Labels, answer.Modules, answer.Cycles, answer.States, answer.Items = labels, modules, cycles, states, items
	answer.CanEdit, answer.CanManage = states[0].CanEdit, states[0].CanManage
	answer.CanComment, answer.CanManageMembers = states[0].CanComment, states[0].CanManageMembers
	answer.CanManageRepositories = states[0].CanManageRepositories
	if load.IncludeNumber > 0 && !slices.ContainsFunc(items, func(row queries.BoardItemsRow) bool { return row.Number == load.IncludeNumber }) {
		// The item asked for by its key moved to another project (ATL-268).
		if key, err := s.Queries.MovedItemKey(c.Request.Context(), queries.MovedItemKeyParams{Key: scope.Key, Number: load.IncludeNumber, Actor: scope.Actor}); err == nil {
			answer.MovedTo = key
		}
	}
	c.JSON(200, answer)
}

// boardRequest reads what the board asks for: its filters, the pages of older closed work by status
// (older=<status id>:<count>,...), a date range (from, to), every item of cycles and modules (planned=1),
// those with unread notifications (unread=1)
// and one item it shows (item=<KEY-number or id>).
func boardRequest(c *gin.Context, scope queries.BoardStatesParams) (queries.BoardItemsParams, map[string]int32, error) {
	load := queries.BoardItemsParams{
		Key: scope.Key, Actor: scope.Actor,
		Search: strings.TrimSpace(c.Query("search")), State: c.Query("state"), Priority: c.Query("priority"),
		Cycle: c.Query("cycle"), Module: c.Query("module"), Label: c.Query("label"), Assignee: c.Query("assignee"),
		Mine: c.Query("mine") == "1", Snooze: c.Query("snooze"), Planned: c.Query("planned") == "1",
		Unread: c.Query("unread") == "1",
	}
	if len(load.Search) > 200 {
		return load, nil, errors.New("The search is too long.")
	}
	from, to := c.Query("from"), c.Query("to")
	if from != "" || to != "" {
		start, err1 := time.Parse(time.DateOnly, from)
		end, err2 := time.Parse(time.DateOnly, to)
		if err1 != nil || err2 != nil || end.Before(start) || end.Sub(start) > 4*366*24*time.Hour {
			return load, nil, errors.New("Choose a date range of up to four years.")
		}
		load.RangeFrom, load.RangeTo = from, to
	}
	older := map[string]int32{}
	for part := range strings.SplitSeq(c.Query("older"), ",") {
		state, count, found := strings.Cut(part, ":")
		if part == "" {
			continue
		}
		id, err := uuid.Parse(state)
		n, err2 := strconv.Atoi(count)
		if !found || err != nil || err2 != nil || n < 0 {
			return load, nil, errors.New("The older work asked for is not valid.")
		}
		older[id.String()] = int32(min(n, 5000))
	}
	encoded, _ := json.Marshal(older)
	load.Older = encoded
	if item := c.Query("item"); item != "" {
		if id, err := uuid.Parse(item); err == nil {
			load.IncludeID = pgtype.UUID{Bytes: id, Valid: true}
		} else if prefix, number, found := strings.Cut(item, "-"); found && strings.EqualFold(prefix, scope.Key) {
			load.IncludeNumber, _ = strconv.ParseInt(number, 10, 64)
		}
	}
	return load, older, nil
}

// StateItems gives every item in one status, archived ones too, so a manager can move them before removing it.
func (s Handlers) StateItems(c *gin.Context) {
	person := base.Me(c)
	state, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	ids, err := s.Queries.StateItemIDs(c.Request.Context(), queries.StateItemIDsParams{Key: c.Param("key"), Actor: person.ID, StateID: state})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	c.JSON(200, StateItemsAnswer{ItemIDs: ids})
}

// BoardQuery is what the board asks for: its filters, older closed work, a date range and one item it shows.
type BoardQuery struct {
	Search   string `json:"search,omitempty" doc:"Words in the title, or a key such as ATL-12."`
	State    string `json:"state,omitempty"`
	Priority string `json:"priority,omitempty"`
	Cycle    string `json:"cycle,omitempty"`
	Module   string `json:"module,omitempty"`
	Label    string `json:"label,omitempty"`
	Assignee string `json:"assignee,omitempty"`
	Mine     string `json:"mine,omitempty" enum:"1"`
	Snooze   string `json:"snooze,omitempty"`
	// Planned "1" sends every item of cycles and modules.
	Planned string `json:"planned,omitempty" enum:"1"`
	// Unread "1" also sends every item the caller has unread inbox entries about, whatever the filters.
	Unread string `json:"unread,omitempty" enum:"1"`
	// Older asks for pages of older closed work by status: <status id>:<count>,...
	Older string `json:"older,omitempty"`
	From  string `json:"from,omitempty" format:"date"`
	To    string `json:"to,omitempty" format:"date"`
	// Item is one item the board shows whatever the filters: KEY-number or its ID.
	Item string `json:"item,omitempty"`
	// Usage "1" also sends how many items use each status and label.
	Usage string `json:"usage,omitempty" enum:"1"`
}

// StateItemsAnswer is what StateItems answers.
type StateItemsAnswer struct {
	ItemIDs []uuid.UUID `json:"itemIds"`
}

// BoardAnswer is everything a project board shows. Keys are in the order of the map this was before (ATL-225).
type BoardAnswer struct {
	BlockedRule           string                  `json:"blockedRule" enum:"inform,warn,strict"`
	CanComment            bool                    `json:"canComment"`
	CanEdit               bool                    `json:"canEdit"`
	CanManage             bool                    `json:"canManage"`
	CanManageMembers      bool                    `json:"canManageMembers"`
	CanManageRepositories bool                    `json:"canManageRepositories"`
	Cycles                []queries.ListCyclesRow `json:"cycles"`
	// FieldValues are the values of custom fields: by item, then by field.
	FieldValues map[uuid.UUID]map[uuid.UUID][]string `json:"fieldValues"`
	Fields      []Field                              `json:"fields"`
	Items       []queries.BoardItemsRow              `json:"items"`
	Labels      []queries.ProjectLabelsRow           `json:"labels"`
	Modules     []queries.ListModulesRow             `json:"modules"`
	// Older is how many closed items of each status are not shown yet.
	Older      map[uuid.UUID]int32             `json:"older"`
	People     []queries.BoardPeopleRow        `json:"people"`
	References []queries.BoardRelationItemsRow `json:"references"`
	// Related are items outside the filters that shown items need, such as their parents.
	Related             []queries.BoardItemsRow    `json:"related"`
	RestrictedRelations []RestrictedRef            `json:"restrictedRelations"`
	States              []queries.BoardStatesRow   `json:"states"`
	Templates           []queries.ListTemplatesRow `json:"templates"`
	// Usage is sent when the query asks for it with usage=1.
	Usage *BoardUsage `json:"usage,omitempty"`
	Views []View      `json:"views"`
	// MovedTo is the key, such as PCK-31, of the item the address asked for when it moved to another project.
	MovedTo string `json:"movedTo,omitempty"`
}

// BoardUsage is how many items use each status and label.
type BoardUsage struct {
	States map[uuid.UUID]int32 `json:"states"`
	Labels map[uuid.UUID]int32 `json:"labels"`
}

// Field is a custom field of a project, with its options. The database keeps its kind as text.
type Field struct {
	ID       uuid.UUID                        `json:"id"`
	Name     string                           `json:"name"`
	Kind     string                           `json:"kind" enum:"text,number,date,choice,choices,person,checkbox,link"`
	Hint     string                           `json:"hint"`
	Position int32                            `json:"position"`
	Archived bool                             `json:"archived"`
	Used     int32                            `json:"used"`
	Options  []queries.ProjectFieldOptionsRow `json:"options"`
}

// RestrictedRef is a related item that the person can't open: only its key and status (ATL-216).
type RestrictedRef struct {
	ItemID     uuid.UUID `json:"itemId"`
	DisplayKey string    `json:"displayKey"`
	State      string    `json:"state"`
	Icon       string    `json:"icon"`
	Color      string    `json:"color"`
	Direction  string    `json:"direction" enum:"Parent,Sub-item,Blocks,Blocked by"`
}

// View is a saved board view. The database keeps its layout as text.
type View struct {
	ID             uuid.UUID `json:"id"`
	Slug           string    `json:"slug" doc:"Names the view in a link, unique in the project; it follows the name."`
	Name           string    `json:"name"`
	Icon           string    `json:"icon"`
	Layout         string    `json:"layout" enum:"board,list,table,calendar,timeline"`
	Search         string    `json:"search"`
	Priority       string    `json:"priority"`
	OnlyMine       bool      `json:"onlyMine"`
	Visibility     string    `json:"visibility" enum:"private,project"`
	ProjectDefault bool      `json:"projectDefault" doc:"The view everyone opens first until they choose their own."`
	Position       int32     `json:"position"`
	UpdatedAt      time.Time `json:"updatedAt"`
	Display        string    `json:"display"`
	Owned          bool      `json:"owned"`
	CanEdit        bool      `json:"canEdit"`
	Chosen         bool      `json:"chosen" doc:"The reader chose this view to open first."`
}
