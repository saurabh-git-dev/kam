package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"sync"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// A collector is a read-only sub session that gathers facts for the answer that sent it, which waits for it. It asks
// the collector list, has a window of its own to fill, and the team's minutes for a collector.

// collectorRead is how much of its window a collector may fill with what it reads: nothing else shares it.
const collectorRead = 0.7

type collectors struct {
	s      Service
	parent uuid.UUID
	person uuid.UUID
	origin json.RawMessage
	// sent are the briefs this answer sent already, which it may not send again.
	sent *[]string
	// request is the answer's request, whose helpers share a ceiling of tokens.
	request *int64
	// started hears of the collectors' sub sessions once they exist, so the page can show each while it works.
	started func([]uuid.UUID)
}

func (x collectors) Collect(ctx context.Context, briefs []engine.Brief) ([]engine.Found, error) {
	for _, brief := range briefs {
		if slices.Contains(*x.sent, brief.Key()) {
			return nil, engine.Refuse("A collector had that brief already in this answer. Narrow it, or use what it found.")
		}
	}
	if err := x.s.helpersLeft(ctx, x.request); err != nil {
		return nil, err
	}
	limits, err := x.s.Queries.SubSettings(ctx)
	if err != nil {
		return nil, err
	}
	busy, err := x.s.Queries.BusySubSessions(ctx, x.person)
	if err != nil {
		return nil, err
	}
	switch {
	case limits.SubSessions == 0:
		return nil, engine.Refuse("Sub sessions are turned off in this team, collectors with them. Read what you need yourself.")
	case int(busy)+len(briefs) > int(limits.SubSessions):
		return nil, engine.Refuse(fmt.Sprintf("%d sub sessions already work for this person, and %d may work at once. Send fewer collectors, or read it yourself.", busy, limits.SubSessions))
	}
	sessions := make([]uuid.UUID, len(briefs))
	for i, brief := range briefs {
		if sessions[i], err = x.start(ctx, brief); err != nil {
			return nil, err
		}
		*x.sent = append(*x.sent, brief.Key())
	}
	x.started(sessions)
	found := make([]engine.Found, len(briefs))
	var wait sync.WaitGroup
	for i, session := range sessions {
		wait.Go(func() {
			found[i] = engine.Found{Session: session}
			found[i].Text, found[i].Private = x.s.runCollector(ctx, session, time.Duration(limits.CollectorMinutes)*time.Minute)
		})
	}
	wait.Wait()
	return found, ctx.Err()
}

// start makes a collector's sub session, with its brief waiting to be answered.
func (x collectors) start(ctx context.Context, brief engine.Brief) (child uuid.UUID, err error) {
	err = x.s.Tx(ctx, func(tx pgx.Tx) error {
		q := x.s.Queries.WithTx(tx)
		child, err = q.CreateSession(ctx, queries.CreateSessionParams{Actor: x.person, Surface: SubSurface, Archived: true, Place: x.origin,
			ParentID: pgtype.UUID{Bytes: x.parent, Valid: true}})
		if err != nil {
			return err
		}
		if err := q.SetSubSession(ctx, queries.SetSubSessionParams{ID: child, Title: SessionTitle("Collect: " + brief.Question)}); err != nil {
			return err
		}
		task := engine.CollectorTask(brief)
		_, err = q.AddWaitingMessage(ctx, queries.AddWaitingMessageParams{SessionID: child, Content: engine.Said(task).Content, Text: task})
		return err
	})
	return child, err
}

// runCollector answers a collector's brief and returns what it found: its answer, or why it has none and the notes it
// kept on the way. private says it read what was said in a private place.
func (s Service) runCollector(ctx context.Context, id uuid.UUID, limit time.Duration) (found string, private bool) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	defer func() {
		late, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer done()
		if err := s.Queries.ReleaseSession(late, id); err != nil {
			log.Printf("A collector could not be freed: %v", err)
		}
	}()
	taken, err := s.Queries.ClaimSession(ctx, id)
	if err != nil || len(taken) == 0 {
		return "It could not start.", false
	}
	session, err := s.Queries.AnsweringSession(ctx, id)
	if err != nil {
		return "It could not start.", false
	}
	go s.renewSessionLease(ctx, id, cancel)
	var answer pilotpoint.Answer
	a, err := s.prepareAnswer(ctx, session, taken, "message", &answer)
	if err == nil {
		defer a.Outside.Close()
		a.Collector = true
		err = a.Once(ctx, SubSurface)
		// Its notes may hold what it read, also when it ends without an answer.
		private = a.Who.Private.Used()
		if err == nil {
			return a.Final, private
		}
	}
	late, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer done()
	reason := WhyNoAnswer(err, SubSurface)
	if errors.Is(err, context.DeadlineExceeded) {
		reason = "Its time ran out."
	}
	var request *int64
	if a != nil && a.Asking != nil {
		request = a.Asking.Request()
		if err := s.Queries.FailRequest(late, queries.FailRequestParams{ID: *request, Failure: reason}); err != nil {
			log.Print("Why a collector failed could not be kept")
		}
	}
	if err := s.Queries.AddMessage(late, queries.AddMessageParams{SessionID: id, Role: "assistant", Content: engine.PartialAnswer("").Content,
		Ending: endingOf(err), RequestID: request}); err != nil {
		log.Print("How a collector ended could not be saved")
	}
	text := "It ended without a result: " + reason
	if notes, err := s.Queries.SessionNotes(late, id); err == nil && len(notes) > 0 {
		text += "\n\n" + NotesAnswer(notes)
	}
	return text, private
}

// helpersLeft refuses another collector or question to the advisor once the helpers of a request used the tokens
// that the team allows for one question. Those running go on.
func (s Service) helpersLeft(ctx context.Context, request *int64) error {
	if request == nil {
		return nil
	}
	tokens, err := s.Queries.HelperTokens(ctx, *request)
	if err != nil {
		return err
	}
	if tokens.Used >= tokens.Ceiling {
		return engine.Refuse("The collectors and the advisor used the tokens this question may take. Answer with what you have, and say what you did not read.")
	}
	return nil
}
