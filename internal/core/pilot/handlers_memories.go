package pilot

import (
	"strings"
	"time"
	"unicode/utf8"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/base"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The Memory page: what Pilot remembers for the person, which they can search, add to, change and delete, and their
// switch for it.

type MemoriesQuery struct {
	Q string `json:"q,omitempty"`
}

type Memory struct {
	ID       uuid.UUID `json:"id"`
	Text     string    `json:"text"`
	Projects []string  `json:"projects"`
	Item     string    `json:"item,omitempty"`
	// Learned says where it was learned, and Link leads there when the place still has it.
	Learned  string    `json:"learned"`
	Link     string    `json:"link,omitempty"`
	Created  time.Time `json:"created" format:"date-time"`
	LastUsed time.Time `json:"lastUsed" format:"date-time"`
}

type MemoriesAnswer struct {
	// On says Pilot remembers for the person; Mine is their own switch and Team the team's.
	On    bool     `json:"on"`
	Mine  bool     `json:"mine"`
	Team  bool     `json:"team"`
	Count int32    `json:"count"`
	Items []Memory `json:"items"`
}

type MemoryInput struct {
	Text    string `json:"text" check:"required,max=4000"`
	Item    string `json:"item,omitempty" check:"max=40"`
	Project string `json:"project,omitempty" check:"max=20"`
}

type MemoryAdded struct {
	ID uuid.UUID `json:"id"`
}

type MemorySwitchInput struct {
	On bool `json:"on"`
}

func memoryProblems(input MemoryInput) []base.FieldError {
	if n := utf8.RuneCountInString(strings.TrimSpace(input.Text)); n == 0 || n > engine.MemoryLimit {
		return []base.FieldError{{Pointer: "#/text", Detail: "Write it in 1 to 500 characters."}}
	}
	return nil
}

func (s Handlers) Memories(c *gin.Context) {
	person, ctx := base.Me(c), c.Request.Context()
	query := strings.TrimSpace(c.Query("q"))
	if utf8.RuneCountInString(query) > 200 || !utf8.ValidString(query) || strings.ContainsRune(query, 0) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	on, err := s.Queries.MemoryOn(ctx, person.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	count, err := s.Queries.CountMemories(ctx, person.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	rows, err := s.Queries.Memories(ctx, queries.MemoriesParams{Actor: person.ID, Query: query, Max: 2000})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := MemoriesAnswer{On: on.Remembers, Mine: on.Mine, Team: on.Team, Count: count, Items: make([]Memory, len(rows))}
	for i, row := range rows {
		answer.Items[i] = Memory{ID: row.ID, Text: row.Text, Projects: row.ProjectKeys, Item: row.Item, Created: row.CreatedAt.Time, LastUsed: row.UsedAt.Time}
		answer.Items[i].Learned, answer.Items[i].Link = learned(row)
	}
	c.JSON(200, answer)
}

// MCPSurface marks a memory that an agent the person connected saved.
const MCPSurface = "mcp"

// learned is where a memory was learned, as a label and a link: the session on the web, or what the provider of the
// place makes of the message.
func learned(row queries.MemoriesRow) (label, link string) {
	surface, ok := pilotpoint.Lookup(row.Surface)
	switch {
	case row.Surface == "":
		return "Added on this page", ""
	case row.Surface == MCPSurface:
		return "A connected app", ""
	case !ok:
		return row.Surface, ""
	case surface.Source != nil && len(row.Source) > 0:
		if label, link := surface.Source(row.Source); link != "" {
			return label, link
		}
	}
	if row.SessionID.Valid {
		link = "/pilot/chats/" + uuid.UUID(row.SessionID.Bytes).String()
	}
	return surface.Label, link
}

func (s Handlers) AddMemory(c *gin.Context) {
	var input MemoryInput
	problems, ok := base.Read(c, &input, 8192)
	if !ok {
		return
	}
	if base.Refuse(c, append(problems, memoryProblems(input)...)...) {
		return
	}
	id, err := s.Queries.SaveMemory(c.Request.Context(), queries.SaveMemoryParams{Actor: base.Me(c).ID, Text: support.ScrubSecrets(strings.TrimSpace(input.Text)),
		ItemKey: strings.TrimSpace(input.Item), ProjectKey: strings.TrimSpace(input.Project)})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.Created(c, "/api/v1/pilot/memories", MemoryAdded{ID: id})
}

func (s Handlers) ChangeMemory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("memory"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var input MemoryInput
	problems, ok := base.Read(c, &input, 8192)
	if !ok {
		return
	}
	if base.Refuse(c, append(problems, memoryProblems(input)...)...) {
		return
	}
	count, err := s.Queries.ReplaceMemory(c.Request.Context(), queries.ReplaceMemoryParams{ID: id, Actor: base.Me(c).ID, Text: support.ScrubSecrets(strings.TrimSpace(input.Text))})
	if err == nil && count == 0 {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) RemoveMemory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("memory"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	if _, err := s.Queries.DeleteMemory(c.Request.Context(), queries.DeleteMemoryParams{ID: id, Actor: base.Me(c).ID}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) RemoveAllMemories(c *gin.Context) {
	if err := s.Queries.DeleteAllMemories(c.Request.Context(), base.Me(c).ID); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) SwitchMemory(c *gin.Context) {
	var input MemorySwitchInput
	if _, ok := base.Read(c, &input, 256); !ok {
		return
	}
	if err := s.Queries.SetOwnMemory(c.Request.Context(), queries.SetOwnMemoryParams{Actor: base.Me(c).ID, Remember: input.On}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}
