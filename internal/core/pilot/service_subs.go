package pilot

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// A sub session works on a longer lookup next to its parent, which stays free for short replies. It belongs to the
// same person, reads no more than its parent, opens none of its own and goes with its parent. Its result is posted
// where the person asked, with no further model run, and kept in the parent as a reference message.

const SubSurface = "sub"

type subSessions struct {
	s      Service
	parent uuid.UUID
	person uuid.UUID
	// reach are the surfaces of the sessions whose sub sessions this one may use, nil for all.
	reach []string
	// origin is the message that asked, where the result and the progress lines go.
	origin json.RawMessage
}

func (x subSessions) Open(ctx context.Context, task, name string) (uuid.UUID, error) {
	limits, err := x.s.Queries.SubSettings(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	busy, err := x.s.Queries.BusySubSessions(ctx, x.person)
	if err != nil {
		return uuid.Nil, err
	}
	switch {
	case limits.SubSessions == 0:
		return uuid.Nil, engine.Refuse("Sub sessions are turned off in this team. Do the work here, or say it can't run on its own.")
	case busy >= limits.SubSessions:
		return uuid.Nil, engine.Refuse(fmt.Sprintf("%d sub sessions already work for this person, the most at once. Check or stop one first.", busy))
	}
	parent, err := x.s.Queries.AnsweringSession(ctx, x.parent)
	if err != nil {
		return uuid.Nil, err
	}
	// A web chat's sub session asks the model the person chose there; elsewhere it asks the team's lists.
	var model pgtype.UUID
	var effort string
	if parent.Surface == ChatSurface {
		chosen, err := x.s.SessionModel(ctx, parent.ModelID, parent.Effort)
		if err != nil {
			return uuid.Nil, err
		}
		model, effort = pgtype.UUID{Bytes: chosen.Model, Valid: true}, chosen.Effort
	}
	var child uuid.UUID
	err = x.s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := x.s.Queries.WithTx(tx)
		child, err = q.CreateSession(ctx, queries.CreateSessionParams{Actor: x.person, Surface: SubSurface, Archived: true, Place: x.origin,
			ParentID: pgtype.UUID{Bytes: x.parent, Valid: true}})
		if err != nil {
			return err
		}
		if err := q.SetSubSession(ctx, queries.SetSubSessionParams{ID: child, ModelID: model, Effort: effort, Title: SessionTitle(cmp.Or(strings.TrimSpace(name), task))}); err != nil {
			return err
		}
		_, err = q.AddWaitingMessage(ctx, queries.AddWaitingMessageParams{SessionID: child, Content: engine.Said(task).Content, Text: task})
		return err
	})
	if err != nil {
		return uuid.Nil, err
	}
	go x.s.answerSession(context.WithoutCancel(ctx), child, "message")
	return child, nil
}

// find is one of the person's sub sessions within reach, from any of their sessions.
func (x subSessions) find(ctx context.Context, session uuid.UUID) (queries.PersonSubSessionRow, error) {
	sub, err := x.s.Queries.PersonSubSession(ctx, queries.PersonSubSessionParams{ID: session, Actor: x.person, Surfaces: x.reach})
	if errors.Is(err, pgx.ErrNoRows) {
		return sub, engine.ErrNotFound
	}
	return sub, err
}

func (x subSessions) Check(ctx context.Context, session uuid.UUID) (string, error) {
	sub, err := x.find(ctx, session)
	if err != nil {
		return "", err
	}
	state := "It is " + sub.State + "."
	if sub.ParentID.Bytes != x.parent {
		state += " Another conversation of the person started it."
	}
	notes, err := x.s.Queries.SessionNotes(ctx, session)
	if err != nil {
		return "", err
	}
	if len(notes) > 0 {
		state += " Its notes so far:\n" + engine.NoteList(notes) + "\n"
	}
	if sub.Answer == "" {
		return state + " It has not answered yet.", nil
	}
	return state + " Its last answer:\n\n" + sub.Answer, nil
}

func (x subSessions) Tell(ctx context.Context, session uuid.UUID, text string) error {
	if _, err := x.find(ctx, session); err != nil {
		return err
	}
	_, err := x.s.Queries.AddWaitingMessage(ctx, queries.AddWaitingMessageParams{SessionID: session, Content: engine.Said(text).Content, Text: text})
	if errors.Is(err, pgx.ErrNoRows) {
		return engine.Refuse("Too many instructions wait for that sub session already.")
	}
	if err == nil {
		go x.s.answerSession(context.WithoutCancel(ctx), session, "message")
	}
	return err
}

func (x subSessions) Stop(ctx context.Context, session uuid.UUID) error {
	if _, err := x.find(ctx, session); err != nil {
		return err
	}
	_, err := x.s.Queries.StopAnswer(ctx, queries.StopAnswerParams{ID: session, Actor: x.person})
	return err
}

func (x subSessions) Retry(ctx context.Context, session uuid.UUID, task, name string) (uuid.UUID, error) {
	sub, err := x.find(ctx, session)
	if err != nil {
		return uuid.Nil, err
	}
	if strings.EqualFold(strings.Join(strings.Fields(task), " "), strings.Join(strings.Fields(sub.Task), " ")) {
		return uuid.Nil, engine.Refuse("That is the same task. Narrow it: name fewer places to look, or ask a smaller question.")
	}
	if sub.State == "working" {
		if _, err := x.s.Queries.StopAnswer(ctx, queries.StopAnswerParams{ID: session, Actor: x.person}); err != nil {
			return uuid.Nil, err
		}
	}
	return x.Open(ctx, task, name)
}

// subFinished keeps a sub session's result in its parent and posts it where the person asked. One the person stopped
// is kept and not posted.
func (s Service) subFinished(ctx context.Context, session queries.AnsweringSessionRow, answer pilotpoint.Answer, stopped bool) {
	parent, err := s.Queries.AnsweringSession(ctx, session.ParentID.Bytes)
	if err != nil {
		log.Printf("The parent of a sub session could not be read: %v", err)
		return
	}
	text := engine.SubResult(session.Title, answer.Text, answer.Failed)
	until, err := s.Queries.LastMessage(ctx, session.ID)
	if err == nil {
		err = s.Queries.AddSubResult(ctx, queries.AddSubResultParams{SessionID: parent.ID, Content: engine.Said(text).Content, Text: text, Refers: session.ID, Until: until})
	}
	if err != nil {
		log.Printf("The result of a sub session could not be kept: %v", err)
	}
	if surface, _ := pilotpoint.Lookup(parent.Surface); !surface.Shows.Workings {
		s.postEndResult(ctx, parent, session.ID, session.Place)
		return
	} else if stopped {
		return
	}
	s.Post(ctx, parent.Surface, 0, pilotpoint.Post{Session: parent.ID, Person: parent.PersonID, Origin: session.Place, Place: parent.Place,
		Answer: pilotpoint.Answer{Session: parent.ID, Asked: session.Title, Text: text, Failed: answer.Failed, After: true, Private: answer.Private}})
}

// postEndResult posts the end result of the sub sessions asked for at a place, when it is ready. A sub session calls
// it as it ends, and their parent as its answer ends, because that answer may still open more of them: ended is the
// sub session that ends, or none.
func (s Service) postEndResult(ctx context.Context, parent queries.AnsweringSessionRow, ended uuid.UUID, place []byte) {
	if result, ready := s.endResult(ctx, parent.ID, ended, place); ready {
		result.Session, result.After = parent.ID, true
		s.Post(ctx, parent.Surface, 0, pilotpoint.Post{Session: parent.ID, Person: parent.PersonID, Origin: place, Place: parent.Place, Answer: result})
	}
}

// endResult is the one message a place gets for the sub sessions of a question, once the last of them has ended: it
// is not ready while another still works, nor while their parent's answer runs. Each result is posted once. It is
// private when one of them read what was said in a private place.
func (s Service) endResult(ctx context.Context, parent, ended uuid.UUID, place []byte) (result pilotpoint.Answer, ready bool) {
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := q.LockSubResults(ctx, parent); err != nil {
			return err
		}
		subs, err := q.SubResultsToPost(ctx, queries.SubResultsToPostParams{Parent: parent, Ended: ended, Place: place})
		if err != nil {
			return err
		}
		var ends []engine.SubEnd
		var requests []int64
		for _, sub := range subs {
			if sub.Working || sub.ParentWorking {
				return nil
			}
			if !sub.Ended {
				continue
			}
			ends = append(ends, engine.SubEnd{Task: sub.Title, Kept: sub.Result})
			result.Private = result.Private || sub.Private
			if sub.Request != 0 {
				requests = append(requests, sub.Request)
			}
		}
		if len(ends) == 0 {
			return nil
		}
		// Nothing is posted when the person stopped them all; they still count as done with.
		result.Text, result.Failed = engine.EndResult(ends)
		result.Asked, ready = ends[0].Task, result.Text != ""
		return q.SubResultsPosted(ctx, requests)
	})
	if err != nil {
		log.Printf("The results of sub sessions could not be put together: %v", err)
		return pilotpoint.Answer{}, false
	}
	return result, ready
}

// progress says where the person asked that a sub session still works, every so often until it ends, in a place that
// shows how Pilot works. Any other place hears nothing until the result.
func (s Service) progress(ctx context.Context, session queries.AnsweringSessionRow, every time.Duration) {
	if parent, err := s.Queries.AnsweringSession(ctx, session.ParentID.Bytes); err != nil {
		log.Printf("The parent of a sub session could not be read: %v", err)
		return
	} else if surface, _ := pilotpoint.Lookup(parent.Surface); !surface.Shows.Workings {
		return
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			parent, err := s.Queries.AnsweringSession(ctx, session.ParentID.Bytes)
			if err != nil {
				log.Printf("The parent of a sub session could not be read: %v", err)
				return
			}
			s.Post(ctx, parent.Surface, 0, pilotpoint.Post{Session: parent.ID, Person: parent.PersonID, Origin: session.Place, Place: parent.Place,
				Answer: pilotpoint.Answer{Session: parent.ID, Asked: session.Title, Text: fmt.Sprintf("The sub session “%s” is still working…", session.Title), After: true, Progress: true}})
		}
	}
}
