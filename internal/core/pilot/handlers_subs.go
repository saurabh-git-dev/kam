package pilot

import (
	"context"
	"errors"
	"strings"
	"time"

	"kam/internal/contracts/points/ai"
	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/base"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// SessionFacts is how a session or sub session stands and what it used, as its card, its row and its page show it.
type SessionFacts struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	// Kind tells a sub session from a collector, which only gathers facts for the answer that sent it.
	Kind  string `json:"kind" enum:"session,sub,collector"`
	State string `json:"state" enum:"working,done,empty,failed,stopped,timed_out,interrupted" doc:"Empty ended without an answer; timed_out is a sub session whose minutes ran out; interrupted is one whose app stopped while it ran."`
	// Failure is why its last answer has no result, in kam's words. Empty when it has one.
	Failure string `json:"failure"`
	// Role is the model list its last answer asked, such as main or collector, and Model the model that wrote it.
	Role  string `json:"role"`
	Model string `json:"model"`
	// StartedAt is when its last answer began, and EndedAt when that ended: null while it works.
	StartedAt time.Time  `json:"startedAt"`
	EndedAt   *time.Time `json:"endedAt" nullable:"true"`
	UsedAt    time.Time  `json:"usedAt"`
	Tokens    int64      `json:"tokens"`
	Cost      float64    `json:"cost" doc:"US dollars."`
	// LastStep is what it did last, while it works.
	LastStep string `json:"lastStep"`
	// ResultStart is the start of its last answer.
	ResultStart string `json:"resultStart"`
	// Notes is how many working notes it kept.
	Notes int32 `json:"notes"`
}

func factsOf(row queries.SessionFactsRow, parent bool) SessionFacts {
	facts := SessionFacts{ID: row.ID, Title: row.Title, Kind: "session", State: row.State, Role: row.Role, Model: row.Model,
		StartedAt: row.StartedAt.Time, UsedAt: row.UsedAt.Time, Tokens: row.Tokens, Cost: row.Cost, ResultStart: row.Answer, Notes: row.Notes}
	switch {
	case row.Collector:
		facts.Kind = "collector"
	case parent:
		facts.Kind = "sub"
	}
	if row.EndedAt.Valid && row.State != "working" {
		facts.EndedAt = &row.EndedAt.Time
	}
	if row.State != "working" && row.State != "done" {
		// A sub session's reason is followed by the notes it kept, which the page shows on their own.
		facts.Failure, _, _ = strings.Cut(row.Failure, "\n\n")
	}
	if blocks, err := ai.Unpack(row.Working); err == nil {
		for _, block := range blocks {
			if block.Kind == ai.KindCall && !engine.Quiet(block.Name) {
				step := engine.Describe(engine.Call{ID: block.ID, Name: block.Name, Input: block.Input}, nil)
				facts.LastStep = strings.TrimSpace(step.Text + " " + step.Item)
			}
		}
	}
	return facts
}

// placeOf names where a session was asked, in the words of its surface, with a link there when the surface has one.
func placeOf(surface string, origin []byte) (name, link string) {
	if one, ok := pilotpoint.Lookup(surface); ok && one.Source != nil && len(origin) > 0 {
		return one.Source(origin)
	}
	return "", ""
}

// ListSubSessions lists the sub sessions of one of the person's sessions, oldest first, with how each stands.
func (s Handlers) ListSubSessions(c *gin.Context) {
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	listed := []SessionFacts{}
	if !session.Locked {
		rows, err := s.Queries.SessionFacts(c.Request.Context(), queries.SessionFactsParams{Actor: base.Me(c).ID, Ids: []uuid.UUID{}, Parent: pgtype.UUID{Bytes: session.ID, Valid: true}})
		if err != nil {
			base.ItemError(c, err)
			return
		}
		for _, row := range rows {
			listed = append(listed, factsOf(row, true))
		}
	}
	base.List(c, listed, "")
}

// RunSubAgain gives a sub session that failed, ended without an answer, ran out of time or was interrupted its task
// once more. A collector has none: the answer that sent it is over.
func (s Handlers) RunSubAgain(c *gin.Context) {
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	ctx := c.Request.Context()
	person := base.Me(c).ID
	refuse := func(message string) { aiError(c, Refusal{Status: 409, Message: message}) }
	switch {
	case !session.ParentID.Valid:
		refuse("Only a sub session can be run again here.")
		return
	case session.Locked:
		refuse("This session is locked, because you no longer have access to a project it has read.")
		return
	case session.Working:
		refuse("It is still working. Stop it first.")
		return
	}
	limits, err := s.Queries.SubSettings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	busy, err := s.Queries.BusySubSessions(ctx, person)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if busy >= limits.SubSessions {
		refuse("As many sub sessions as may work at once are working for you. Wait for one to end, or stop one.")
		return
	}
	run, err := s.Service.RunAgain(ctx, person, session.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		var reopened int64
		if reopened, err = s.Queries.ReopenInterrupted(ctx, queries.ReopenInterruptedParams{ID: session.ID, Actor: person}); err == nil && reopened == 0 {
			err = pgx.ErrNoRows
		}
		run = func(ctx context.Context) { s.Service.answerSession(ctx, session.ID, "again") }
	}
	if errors.Is(err, pgx.ErrNoRows) {
		refuse("There is nothing to run again here. Ask Pilot to start it again with a narrower task.")
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	go run(context.WithoutCancel(ctx))
	c.Status(204)
}
