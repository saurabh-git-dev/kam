package pilot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"kam/internal/core/base"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// A summary is the person's own chat about an item or a project, archived until they go on in it. Writing again
// starts a new one.

// summaryOf is what a summary is written about: one item, or a whole project when Item is not valid.
type summaryOf struct {
	Key     string
	Item    pgtype.UUID
	ItemKey string
	Project pgtype.UUID
	Mark    []byte
	Title   string
	Asked   string
}

// ItemSummary shows the person's last summary and whether the item changed since. It never calls a model.
func (s Handlers) ItemSummary(c *gin.Context) { s.summarizeItem(c, false) }

// RefreshItemSummary writes a new summary only when the item changed, unless the person asks to write it again.
func (s Handlers) RefreshItemSummary(c *gin.Context) { s.summarizeItem(c, true) }

func (s Handlers) summarizeItem(c *gin.Context, write bool) {
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input SummarizeInput
	if write && !base.Bind(c, &input) {
		return
	}
	who, project, err := s.aiCaller(c)
	if err != nil {
		aiError(c, err)
		return
	}
	ctx, key := c.Request.Context(), c.Param("key")
	item, err := s.Queries.Item(ctx, queries.ItemParams{Key: key, ItemID: pgtype.UUID{Bytes: id, Valid: true}, Actor: who.Person})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	source, err := engine.Tools{Queries: s.Queries, DB: s.DB}.ItemSource(ctx, who, key, id)
	if errors.Is(err, engine.ErrNotFound) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	settings, err := s.Queries.Settings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	full := key + "-" + strconv.FormatInt(item.Number, 10)
	of := summaryOf{Key: key, Item: pgtype.UUID{Bytes: id, Valid: true}, ItemKey: full, Project: project, Mark: engine.Fingerprint(source.Text(), settings.SummaryInstructions),
		Title: "Summary of " + full + ": " + item.Title, Asked: "Summarize " + full + "."}
	saved, note, found, err := lastSummary(s, c, of, engine.ParseItemNote)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	current := found && bytes.Equal(saved.SourceHash, of.Mark)
	if !write || current && !input.Again {
		if !found {
			c.JSON(200, NoItemSummary{})
			return
		}
		c.JSON(200, ItemSummaryAnswer{Note: note, CreatedAt: saved.CreatedAt, Changed: !current, Session: saved.ID})
		return
	}
	if note, err = s.writeItemNote(c, who, project, source, settings.SummaryInstructions); err != nil {
		aiError(c, err)
		return
	}
	body, err := json.Marshal(note)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	session, created, err := s.saveSummary(c, of, string(body), note.Markdown())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ItemSummaryAnswer{Note: note, CreatedAt: created, Changed: false, Session: session})
}

// ProjectSummary shows the person's last summary of the project, and whether the project changed since.
func (s Handlers) ProjectSummary(c *gin.Context) { s.summarizeProject(c, false) }

// RefreshProjectSummary writes a new summary of the project.
func (s Handlers) RefreshProjectSummary(c *gin.Context) { s.summarizeProject(c, true) }

func (s Handlers) summarizeProject(c *gin.Context, write bool) {
	var input SummarizeInput
	if write && !base.Bind(c, &input) {
		return
	}
	who, project, err := s.aiCaller(c)
	if err != nil {
		aiError(c, err)
		return
	}
	ctx, key := c.Request.Context(), c.Param("key")
	source, err := engine.Tools{Queries: s.Queries, DB: s.DB}.Project(ctx, who, key)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	settings, err := s.Queries.Settings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	of := summaryOf{Key: key, Project: project, Mark: engine.ProjectFingerprint(source, settings.SummaryInstructions),
		Title: "Summary of project " + key, Asked: "Summarize project " + key + "."}
	saved, note, found, err := lastSummary(s, c, of, engine.ParseProjectNote)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	current := found && bytes.Equal(saved.SourceHash, of.Mark)
	if !write || current && !input.Again {
		if !found {
			c.JSON(200, NoProjectSummary{})
			return
		}
		c.JSON(200, ProjectSummaryAnswer{Note: note, CreatedAt: saved.CreatedAt, Changed: !current, Session: saved.ID})
		return
	}
	body, err := s.askModel(c, who, project, "project_summary", engine.ProjectSummary(source, settings.SummaryInstructions, s.Service.Today(ctx, who.Person)))
	if err != nil {
		aiError(c, err)
		return
	}
	if note, err = engine.ParseProjectNote(body); err != nil {
		aiError(c, errUnreadable)
		return
	}
	session, created, err := s.saveSummary(c, of, body, note.Markdown())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ProjectSummaryAnswer{Note: note, CreatedAt: created, Changed: false, Session: session})
}

// lastSummary reads the person's summary chat and its last summary. A summary in an older format counts as missing,
// so the next request replaces it. Reading it keeps an archived chat from being cleaned up.
func lastSummary[Note any](s Handlers, c *gin.Context, of summaryOf, parse func(string) (Note, error)) (queries.SummarySessionRow, Note, bool, error) {
	var note Note
	ctx, person := c.Request.Context(), base.Me(c)
	saved, err := s.Queries.SummarySession(ctx, queries.SummarySessionParams{Actor: person.ID, Key: of.Key, ItemID: of.Item})
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, note, false, nil
	}
	if err != nil {
		return saved, note, false, err
	}
	if err := s.Queries.OpenedSession(ctx, queries.OpenedSessionParams{ID: saved.ID, Actor: person.ID}); err != nil {
		return saved, note, false, err
	}
	note, err = parse(string(saved.Summary))
	return saved, note, err == nil, nil
}

// saveSummary starts a chat with the question and the new summary.
func (s Handlers) saveSummary(c *gin.Context, of summaryOf, body, text string) (session uuid.UUID, created pgtype.Timestamptz, err error) {
	person := base.Me(c)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 5*time.Second)
	defer cancel()
	err = s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		start := queries.CreateSessionParams{Actor: person.ID, ItemID: of.Item, Surface: "summary", Archived: true}
		if !of.Item.Valid {
			start.Scope = []uuid.UUID{of.Project.Bytes}
		}
		if session, err = q.CreateSession(ctx, start); err != nil {
			return err
		}
		if err = q.TouchSession(ctx, queries.TouchSessionParams{ID: session, Title: SessionTitle(of.Title)}); err != nil {
			return err
		}
		asked := engine.Question(of.Asked, s.Service.Today(ctx, person.ID), person.Name, []string{of.Key}, nil, nil, engine.FromItem(of.ItemKey), nil)
		if err = q.AddMessage(ctx, queries.AddMessageParams{SessionID: session, Role: "user", Content: asked.Content}); err != nil {
			return err
		}
		created, err = q.AddSummaryAnswer(ctx, queries.AddSummaryAnswerParams{SessionID: session, Content: engine.PartialAnswer(text).Content, Summary: json.RawMessage(body), SourceHash: of.Mark})
		return err
	})
	return session, created, err
}

type SummarizeInput struct {
	Again bool `json:"again,omitempty"`
}

type NoItemSummary struct {
	Note *engine.ItemNote `json:"note"`
}

type NoProjectSummary struct {
	Note *engine.ProjectNote `json:"note"`
}

// The chat is the person's own, where they can go on from the summary.
type ItemSummaryAnswer struct {
	Note      engine.ItemNote    `json:"note"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	Changed   bool               `json:"changed"`
	Session   uuid.UUID          `json:"session"`
}

type ProjectSummaryAnswer struct {
	Note      engine.ProjectNote `json:"note"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	Changed   bool               `json:"changed"`
	Session   uuid.UUID          `json:"session"`
}
