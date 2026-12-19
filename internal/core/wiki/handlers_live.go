package wiki

import (
	"context"
	"errors"
	"strconv"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/wiki/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A shared draft of one page may hold this much. Editors put old steps together long before that.
const wikiDraftLimit = 24 << 20

func (s Handlers) WikiVersions(c *gin.Context) {
	id, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	before, ok := base.NumberCursor(c)
	if !ok {
		return
	}
	var revision *int32
	if before != nil {
		r := int32(*before)
		revision = &r
	}
	versions, err := s.Queries.WikiVersions(c.Request.Context(), queries.WikiVersionsParams{Actor: base.Me(c).ID, PageID: id, Before: revision})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	// A page the caller can open has at least one version; a later page may be empty.
	if len(versions) == 0 && before == nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	next := ""
	if len(versions) == 500 {
		next = base.NextNumber(true, int64(versions[len(versions)-1].Revision))
	}
	base.List(c, versions, next)
}

func (s Handlers) WikiVersion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("page"))
	revision, wrong := strconv.ParseInt(c.Param("revision"), 10, 32)
	if err != nil || wrong != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	version, err := s.Queries.WikiVersion(c.Request.Context(), queries.WikiVersionParams{Actor: base.Me(c).ID, PageID: id, Revision: int32(revision)})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, version)
}

// wikiChannel is where the editors of a page hear from each other. No project key looks like it.
func wikiChannel(page uuid.UUID) app.ProjectChannel {
	return app.ProjectChannel{Key: "wiki:" + page.String()}
}

// DraftPerson is someone with the draft open, and where they are in it.
type DraftPerson struct {
	Client int64     `json:"client"`
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Place  string    `json:"place"`
}

// DraftStep is one change to a shared draft, as the editor sends it.
type DraftStep struct {
	ID   int64  `json:"id"`
	Data []byte `json:"data"`
}

// DraftState is what an editor of a shared draft needs to catch up.
type DraftState struct {
	Draft uuid.UUID `json:"draft"`
	// Revision is the published text that the draft started from, PageRevision the one that is published now.
	Revision     int32         `json:"revision"`
	PageRevision int32         `json:"pageRevision"`
	Changed      bool          `json:"changed"`
	Last         int64         `json:"last"`
	Steps        []DraftStep   `json:"steps"`
	People       []DraftPerson `json:"people"`
}

var errDraftGone = errors.New("the draft is gone")

var errDraftFull = errors.New("the draft is too large")

// SyncWikiDraft is all an editor needs: it hands in its own steps and gets what it does not have yet.
func (s Handlers) SyncWikiDraft(c *gin.Context) {
	page, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var input SyncWikiDraftInput
	if !base.BindUpTo(c, &input, 8<<20) {
		return
	}
	actor, ctx := base.Me(c).ID, c.Request.Context()
	out := DraftState{Steps: []DraftStep{}, People: []DraftPerson{}}
	changed := false
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		// Permission first: without it nothing below may say that a draft exists.
		if _, err := q.CanWriteWiki(ctx, queries.CanWriteWikiParams{Actor: actor, PageID: support.Maybe(page)}); err != nil {
			return err
		}
		scope := queries.OpenWikiDraftParams{PageID: page, Actor: actor}
		draft, err := q.OpenWikiDraft(ctx, scope)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		none := err != nil
		if !none && !input.Draft.Valid && draft.Revision != draft.PageRevision {
			// Someone published from outside, and nothing in this draft would be lost.
			dropped, err := q.DropIdleWikiDraft(ctx, draft.ID)
			if err != nil {
				return err
			}
			none = dropped > 0
		}
		if input.Draft.Valid && (none || input.Draft.UUID != draft.ID) {
			return errDraftGone
		}
		if none {
			if len(input.Seed) == 0 {
				return nil
			}
			if len(input.Seed) > wikiDraftLimit/4 {
				return errDraftFull
			}
			id, err := q.StartWikiDraft(ctx, queries.StartWikiDraftParams{PageID: page, Actor: actor, Revision: input.Revision})
			if errors.Is(err, pgx.ErrNoRows) {
				return errDraftGone
			}
			if err != nil {
				return err
			}
			first, err := q.AddWikiDraftStep(ctx, queries.AddWikiDraftStepParams{Draft: id, Author: actor, Data: input.Seed})
			if err != nil {
				return err
			}
			if err := q.SetWikiDraftPublished(ctx, queries.SetWikiDraftPublishedParams{Draft: id, Step: first, Revision: input.Revision}); err != nil {
				return err
			}
			if draft, err = q.OpenWikiDraft(ctx, scope); err != nil {
				return err
			}
			changed = true
		}
		if len(input.Steps) > 0 || input.Compact != nil {
			size, err := q.WikiDraftSize(ctx, draft.ID)
			if err != nil {
				return err
			}
			for _, step := range input.Steps {
				size += int64(len(step))
			}
			if size+int64(len(input.Compact)) > wikiDraftLimit {
				return errDraftFull
			}
		}
		for _, step := range input.Steps {
			if len(step) == 0 {
				continue
			}
			if draft.LastStep, err = q.AddWikiDraftStep(ctx, queries.AddWikiDraftStepParams{Draft: draft.ID, Author: actor, Data: step}); err != nil {
				return err
			}
			changed = true
		}
		// Steps that are in the published page keep their place, so the draft still knows whether it changed.
		if len(input.Compact) > 0 && input.Upto > 0 && input.Upto <= draft.LastStep && (input.Upto <= draft.Published || draft.Published < draft.LastStep) {
			if err := q.CompactWikiDraft(ctx, queries.CompactWikiDraftParams{Draft: draft.ID, Upto: input.Upto, Data: input.Compact}); err != nil {
				return err
			}
		}
		if input.Leave {
			if err := q.LeaveWikiDraft(ctx, queries.LeaveWikiDraftParams{Draft: draft.ID, Client: input.Client, Actor: actor}); err != nil {
				return err
			}
			changed = true
			if _, err := q.DropIdleWikiDraft(ctx, draft.ID); err != nil {
				return err
			}
			return nil
		}
		people, err := q.WikiDraftPeople(ctx, draft.ID)
		if err != nil {
			return err
		}
		if input.Client > 0 {
			here := false
			for _, one := range people {
				here = here || one.Client == input.Client && one.Place == input.Place
			}
			if err := q.SeeWikiDraft(ctx, queries.SeeWikiDraftParams{Draft: draft.ID, Client: input.Client, Actor: actor, Place: input.Place}); err != nil {
				return err
			}
			if !here {
				changed = true
			}
		}
		for _, one := range people {
			if one.Client != input.Client {
				out.People = append(out.People, DraftPerson{one.Client, one.Person, one.Name, one.Place})
			}
		}
		steps, err := q.WikiDraftSteps(ctx, queries.WikiDraftStepsParams{Draft: draft.ID, After: input.After})
		if err != nil {
			return err
		}
		for _, step := range steps {
			out.Steps = append(out.Steps, DraftStep{step.ID, step.Data})
		}
		out.Draft, out.Revision, out.PageRevision, out.Last = draft.ID, draft.Revision, draft.PageRevision, draft.LastStep
		out.Changed = draft.LastStep > draft.Published
		return nil
	})
	switch {
	case errors.Is(err, errDraftGone):
		base.Problem(c, base.Conflict, "")
		return
	case errors.Is(err, errDraftFull):
		base.Problem(c, base.TooLarge, "This draft is too large. Publish it and go on from there.")
		return
	case err != nil:
		base.ItemError(c, err)
		return
	}
	if changed {
		s.Announce(ctx, wikiChannel(page))
	}
	if out.Draft == uuid.Nil {
		c.Status(204)
		return
	}
	c.JSON(200, out)
}

// DiscardWikiDraft throws a shared draft away for everyone who writes in it.
func (s Handlers) DiscardWikiDraft(c *gin.Context) {
	page, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var input DiscardWikiDraftInput
	if !base.BindText(c, &input) {
		return
	}
	ctx := c.Request.Context()
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		draft, err := q.OpenWikiDraft(ctx, queries.OpenWikiDraftParams{PageID: page, Actor: base.Me(c).ID})
		if err != nil {
			return err
		}
		if draft.ID != input.Draft {
			return pgx.ErrNoRows
		}
		return q.DeleteWikiDraft(ctx, draft.ID)
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	s.Announce(ctx, wikiChannel(page))
	c.Status(204)
}

// publishWikiDraft records that a shared draft is in the page now, so its editors can simply go on.
func publishWikiDraft(ctx context.Context, q *queries.Queries, page, actor, draft uuid.UUID, step int64, revision int32) error {
	open, err := q.OpenWikiDraft(ctx, queries.OpenWikiDraftParams{PageID: page, Actor: actor})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && open.ID != draft {
		return nil
	}
	if err != nil {
		return err
	}
	if step > open.LastStep {
		step = open.LastStep
	}
	return q.SetWikiDraftPublished(ctx, queries.SetWikiDraftPublishedParams{Draft: draft, Step: step, Revision: revision})
}

// WikiStream tells the editors of a page that there is something new. What it is, they ask for themselves.
func (s Handlers) WikiStream(c *gin.Context) {
	page, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	ctx := c.Request.Context()
	if _, err := s.Queries.CanWriteWiki(ctx, queries.CanWriteWikiParams{Actor: base.Me(c).ID, PageID: support.Maybe(page)}); err != nil {
		base.ItemError(c, err)
		return
	}
	changed, unsubscribe := s.Events.Subscribe(wikiChannel(page))
	defer unsubscribe()
	c.Header("Content-Type", "text/event-stream")
	c.Header("X-Accel-Buffering", "no")
	// The stream ends often on purpose. Without this, browsers wait some seconds before they come back.
	_, _ = c.Writer.WriteString("retry: 300\n\n")
	c.SSEvent("refresh", "page")
	c.Writer.Flush()
	// Renew through the session and workspace guards before the server write deadline.
	renew := time.NewTimer(25 * time.Second)
	defer renew.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-renew.C:
			return
		case <-changed:
			c.SSEvent("refresh", "page")
			c.Writer.Flush()
		}
	}
}

// SyncWikiDraftInput is what SyncWikiDraft reads.
type SyncWikiDraftInput struct {
	// Draft is the draft that the steps belong to. Without it the current one is opened, or started from Seed.
	Draft    uuid.NullUUID `json:"draft,omitzero"`
	Revision int32         `json:"revision,omitempty"`
	Seed     []byte        `json:"seed,omitempty"`
	After    int64         `json:"after,omitempty"`
	Steps    [][]byte      `json:"steps,omitempty" check:"max=200"`
	// Compact says the same as all steps up to Upto.
	Compact []byte `json:"compact,omitempty"`
	Upto    int64  `json:"upto,omitempty"`
	Client  int64  `json:"client,omitempty"`
	Place   string `json:"place,omitempty" check:"max=2000"`
	Leave   bool   `json:"leave,omitempty"`
}

// DiscardWikiDraftInput is what DiscardWikiDraft reads.
type DiscardWikiDraftInput struct {
	Draft uuid.UUID `json:"draft,omitzero"`
}
