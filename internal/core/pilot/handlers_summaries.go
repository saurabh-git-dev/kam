package pilot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"kam/internal/core/base"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// A summary is the person's own chat about an item or a project, archived until they go on in it. Writing again adds
// an answer to the same chat. Its category is only shown in the chat list; nothing else depends on it.
const SummaryCategory = "Summaries"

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

// ItemSummary shows the person's last summary and whether the item changed since. It never calls Claude.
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
	item, err := s.Queries.AIItem(ctx, queries.AIItemParams{Key: key, ItemID: pgtype.UUID{Bytes: id, Valid: true}, Actor: who.Person})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	source, err := assistant.Tools{Queries: s.Queries, DB: s.DB}.Item(ctx, who, key, id)
	if errors.Is(err, assistant.ErrNotFound) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	full := key + "-" + strconv.FormatInt(item.Number, 10)
	of := summaryOf{Key: key, Item: pgtype.UUID{Bytes: id, Valid: true}, ItemKey: full, Project: project, Mark: assistant.Fingerprint(source, settings.SummaryInstructions),
		Title: "Summary of " + full + ": " + item.Title, Asked: "Summarize " + full + "."}
	saved, note, found, err := lastSummary(s, c, of, assistant.ParseItemNote)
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
		c.JSON(200, ItemSummaryAnswer{Note: note, CreatedAt: saved.CreatedAt, Changed: !current, Chat: saved.ID})
		return
	}
	body, err := s.askClaude(c, who, project, "item_summary", assistant.ItemSummary(source, settings.SummaryInstructions, s.Service.Today(ctx, who.Person)))
	if err != nil {
		aiError(c, err)
		return
	}
	if note, err = assistant.ParseItemNote(body); err != nil {
		aiError(c, errUnreadable)
		return
	}
	chat, created, err := s.saveSummary(c, of, saved.ID, body, note.Markdown())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ItemSummaryAnswer{Note: note, CreatedAt: created, Changed: false, Chat: chat})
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
	source, err := assistant.Tools{Queries: s.Queries, DB: s.DB}.Project(ctx, who, key)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	of := summaryOf{Key: key, Project: project, Mark: assistant.ProjectFingerprint(source, settings.SummaryInstructions),
		Title: "Summary of project " + key, Asked: "Summarize project " + key + "."}
	saved, note, found, err := lastSummary(s, c, of, assistant.ParseProjectNote)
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
		c.JSON(200, ProjectSummaryAnswer{Note: note, CreatedAt: saved.CreatedAt, Changed: !current, Chat: saved.ID})
		return
	}
	body, err := s.askClaude(c, who, project, "project_summary", assistant.ProjectSummary(source, settings.SummaryInstructions, s.Service.Today(ctx, who.Person)))
	if err != nil {
		aiError(c, err)
		return
	}
	if note, err = assistant.ParseProjectNote(body); err != nil {
		aiError(c, errUnreadable)
		return
	}
	chat, created, err := s.saveSummary(c, of, saved.ID, body, note.Markdown())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ProjectSummaryAnswer{Note: note, CreatedAt: created, Changed: false, Chat: chat})
}

// lastSummary reads the person's summary chat and its last summary. A summary in an older format counts as missing,
// so the next request replaces it. Reading it keeps an archived chat from being cleaned up.
func lastSummary[Note any](s Handlers, c *gin.Context, of summaryOf, parse func(string) (Note, error)) (queries.SummaryChatRow, Note, bool, error) {
	var note Note
	ctx, person := c.Request.Context(), base.Me(c)
	saved, err := s.Queries.SummaryChat(ctx, queries.SummaryChatParams{Actor: person.ID, Category: SummaryCategory, Key: of.Key, ItemID: of.Item})
	if errors.Is(err, pgx.ErrNoRows) {
		return saved, note, false, nil
	}
	if err != nil {
		return saved, note, false, err
	}
	if err := s.Queries.OpenedAIChat(ctx, queries.OpenedAIChatParams{ID: saved.ID, Actor: person.ID}); err != nil {
		return saved, note, false, err
	}
	if saved.Summary == nil {
		return saved, note, false, nil
	}
	note, err = parse(string(saved.Summary))
	return saved, note, err == nil, nil
}

// saveSummary adds the question and the new summary to the person's summary chat, which it starts when there is none.
func (s Handlers) saveSummary(c *gin.Context, of summaryOf, chat uuid.UUID, body, text string) (uuid.UUID, pgtype.Timestamptz, error) {
	person := base.Me(c)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 5*time.Second)
	defer cancel()
	var created pgtype.Timestamptz
	err := s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		if chat == uuid.Nil {
			start := queries.CreateAIChatParams{Actor: person.ID, ItemID: of.Item, Category: SummaryCategory, Archived: true}
			if !of.Item.Valid {
				start.Scope = []uuid.UUID{of.Project.Bytes}
			}
			if chat, err = q.CreateAIChat(ctx, start); err != nil {
				return err
			}
			if err = q.TouchAIChat(ctx, queries.TouchAIChatParams{ID: chat, Title: ChatTitle(of.Title)}); err != nil {
				return err
			}
		}
		asked := assistant.Question(of.Asked, s.Service.Today(ctx, person.ID), person.Name, []string{of.Key}, nil, assistant.FromItem(of.ItemKey), nil)
		if err = q.AddAIMessage(ctx, queries.AddAIMessageParams{ChatID: chat, Role: "user", Content: asked.Content}); err != nil {
			return err
		}
		created, err = q.AddAISummary(ctx, queries.AddAISummaryParams{ChatID: chat, Content: assistant.PartialAnswer(text).Content, Summary: json.RawMessage(body), SourceHash: of.Mark})
		return err
	})
	return chat, created, err
}

type SummarizeInput struct {
	Again bool `json:"again,omitempty"`
}

type NoItemSummary struct {
	Note *assistant.ItemNote `json:"note"`
}

type NoProjectSummary struct {
	Note *assistant.ProjectNote `json:"note"`
}

// The chat is the person's own, where they can go on from the summary.
type ItemSummaryAnswer struct {
	Note      assistant.ItemNote `json:"note"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	Changed   bool               `json:"changed"`
	Chat      uuid.UUID          `json:"chat"`
}

type ProjectSummaryAnswer struct {
	Note      assistant.ProjectNote `json:"note"`
	CreatedAt pgtype.Timestamptz    `json:"createdAt"`
	Changed   bool                  `json:"changed"`
	Chat      uuid.UUID             `json:"chat"`
}
