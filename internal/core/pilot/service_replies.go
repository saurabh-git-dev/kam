package pilot

import (
	"context"
	"errors"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"

	"kam/internal/core/access"
	"kam/internal/core/app"
	"kam/internal/core/items"
	"kam/internal/core/notifications"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Someone mentions Pilot in a comment, and Pilot answers in two parts: a public one, written from what everyone on the
// item may read and posted as its comment, and a private one under it for the person who asked, read with their whole
// access, with the actions. Both live in that person's session for the item.

// AskPilot starts an answer to a comment. It never fails the comment itself, which is saved already.
// Nothing starts for someone who was not offered Pilot in the first place.
func (s Service) AskPilot(ctx context.Context, person app.Person, scope items.ItemDetailsParams, comment int64, text string) {
	if !person.Web || !access.Can(person.Permissions, "pilot.use") {
		return
	}
	if off, err := s.PlaceTurnedOff(ctx, CommentSurface); err != nil || off {
		if err != nil {
			log.Printf("Pilot could not read where it is turned off: %v", err)
		}
		return
	}
	ctx = context.WithoutCancel(ctx)
	text = strings.TrimSpace(pilotLinks.ReplaceAllString(text, "$1"))
	reply := commentReply{s: s, person: person, scope: scope, comment: comment, text: text}
	started := false
	err := s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		// One session for each person on each item: their next question there goes on in it.
		place := scope.ItemID.String()
		reply.chat, err = q.SessionAt(ctx, queries.SessionAtParams{Actor: person.ID, Surface: CommentSurface, PlaceKey: place})
		if errors.Is(err, pgx.ErrNoRows) {
			reply.created = true
			reply.chat, err = q.CreateSession(ctx, queries.CreateSessionParams{Actor: person.ID, ItemID: pgtype.UUID{Bytes: scope.ItemID, Valid: true},
				Surface: CommentSurface, PlaceKey: place})
		}
		if err != nil {
			return err
		}
		if err := q.TouchSession(ctx, queries.TouchSessionParams{ID: reply.chat, Title: SessionTitle(strings.ReplaceAll(text, "@Pilot", ""))}); err != nil {
			return err
		}
		count, err := q.StartPilotReply(ctx, queries.StartPilotReplyParams{QuestionID: comment, ItemID: scope.ItemID, PersonID: person.ID})
		if err == nil && count == 0 {
			err = pgx.ErrNoRows // AI is off here.
		}
		if err == nil {
			err = q.AnnounceReply(ctx, comment)
		}
		started = err == nil
		return err
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		log.Printf("Pilot could not start an answer: %v", err)
	}
	if started && err == nil {
		go reply.write(ctx)
	}
}

type commentReply struct {
	s       Service
	person  app.Person
	scope   items.ItemDetailsParams
	comment int64
	text    string
	chat    uuid.UUID
	// created says the question started the session, and before is its last message before the question.
	created bool
	before  int64
}

func (r commentReply) write(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, r.s.answerTime(ctx, false, false))
	defer cancel()
	var public, private string
	var request *int64
	var err error
	if r.before, err = r.s.Queries.LastMessage(ctx, r.chat); err == nil {
		public, private, request, err = r.answer(ctx)
	}
	save, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer done()
	if err == nil {
		err = r.s.Tx(save, func(tx pgx.Tx) error {
			q := r.s.Queries.WithTx(tx)
			ready, err := q.ReadyPilotReply(save, r.comment)
			if err != nil {
				return err
			}
			var answer *int64
			if public != "" {
				id, err := items.AddComment(save, tx, items.AddCommentParams{ItemID: ready.ItemID, Author: ready.Pilot, Body: public, ReplyTo: &r.comment})
				if err != nil {
					return err
				}
				if _, err := notifications.AddEntry(save, tx, notifications.Entry{Recipient: r.person.ID, Activity: id}); err != nil {
					return err
				}
				answer = &id
			}
			// The last private message is the private part, also when it says there is none.
			if request != nil {
				if err := q.SetPrivateAnswerText(save, queries.SetPrivateAnswerTextParams{RequestID: *request, Body: private}); err != nil {
					return err
				}
			}
			if err := q.FinishPilotReply(save, queries.FinishPilotReplyParams{QuestionID: r.comment, AnswerID: answer, RequestID: request}); err != nil {
				return err
			}
			return q.AnnounceReply(save, r.comment)
		})
	}
	if err == nil || errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err := r.failed(save, request, WhyNoAnswer(err, "comment")); err != nil {
		log.Print("A failed answer could not be recorded")
	}
	r.s.dropFailed(save, r.chat, r.person.ID, r.created, r.before)
}

// failed tells the person why there is no answer. A question refused before its answer began gets a request for it.
func (r commentReply) failed(ctx context.Context, request *int64, message string) error {
	q := r.s.Queries
	var err error
	if request == nil {
		var id int64
		id, err = q.RefusedRequest(ctx, queries.RefusedRequestParams{PersonID: r.person.ID, SessionID: pgtype.UUID{Bytes: r.chat, Valid: true}, Surface: CommentSurface, Failure: message})
		request = &id
	} else {
		err = q.FailRequest(ctx, queries.FailRequestParams{ID: *request, Failure: message})
	}
	if err == nil {
		err = q.FinishPilotReply(ctx, queries.FinishPilotReplyParams{QuestionID: r.comment, RequestID: request})
	}
	if err == nil {
		err = q.AnnounceReply(ctx, r.comment)
	}
	return err
}

func WhyNoAnswer(err error, feature string) string {
	var refusal Refusal
	switch {
	case errors.As(err, &refusal):
		return refusal.Message
	case errors.Is(err, ErrEmpty):
		return "Pilot looked things up and then ended without an answer. Try again with a narrower question."
	case errors.Is(err, engine.ErrDeclined):
		return "Pilot can't help with this question."
	case errors.Is(err, engine.ErrCutOff):
		return "The answer became too long. Ask for something smaller."
	case errors.Is(err, engine.ErrKey):
		return KeyProblem
	}
	log.Printf("AI request failed (%s, %s)", feature, engine.Reason(err))
	if engine.Failure(err) == "balance" {
		return BalanceProblem
	}
	return "Pilot could not answer. Try again in a new message."
}

// answer asks the model in two stages, with the access of the person who asked: the item's own project first, then any
// other project they can read. The public part reads what some on the item can't open by its key only, and nothing
// of a project that keeps its findings out of other projects' comments. The private part follows only where it can add
// something: something was hidden, or the person may change work.
func (r commentReply) answer(ctx context.Context) (public, private string, request *int64, err error) {
	q := r.s.Queries
	projects, err := q.PilotProjects(ctx, queries.PilotProjectsParams{Actor: r.person.ID, Key: r.scope.Key})
	if err != nil {
		return "", "", nil, err
	}
	wiki, err := q.PilotWikiOpen(ctx, r.scope.Key)
	if err != nil {
		return "", "", nil, err
	}
	who := engine.Caller{Person: r.person.ID, Shared: true, WikiHidden: !wiki}
	var names, suggests, acts []string
	for _, p := range projects {
		if !p.OpenToAll || p.Key != r.scope.Key && !p.InComments {
			who.Hidden = append(who.Hidden, p.Key)
		}
		who.Projects = append(who.Projects, p.Key)
		if p.Archived {
			who.Archived = append(who.Archived, p.Key)
		} else {
			names = append(names, p.Name+" ("+p.Key+")")
		}
		if p.ReadFiles {
			who.Files = append(who.Files, p.Key)
		}
		if p.ReadCode {
			who.Code = append(who.Code, p.Key)
		}
		if p.ReadSource {
			who.Source = append(who.Source, p.Key)
		}
		if (p.Allowed == "propose" || p.Allowed == "act") && p.CanEdit {
			suggests = append(suggests, p.Key)
			if p.Allowed == "act" {
				acts = append(acts, p.Key)
			}
		}
	}
	session, err := q.Session(ctx, queries.SessionParams{ID: r.chat, Actor: r.person.ID})
	if err != nil {
		return "", "", nil, err
	}
	item := session.Item
	if item == "" || !slices.Contains(who.Projects, r.scope.Key) {
		return "", "", nil, Refusal{409, "AI is turned off in this project."}
	}
	who.Reach = reachOf(CommentSurface, "")
	a := Answer{Service: r.s, Who: who, Chat: r.chat, Sources: &Sources{Service: r.s, Person: r.person}, Emit: func(any) {}, Audience: "public"}
	if a.Web, err = r.s.Web(ctx); err != nil {
		return "", "", nil, err
	}
	if a.Outside, err = r.s.OutsideFor(ctx, who, true, nil); err != nil {
		return "", "", nil, err
	}
	defer a.Outside.Close()
	more := len(suggests) > 0 || len(who.Hidden) > 0 || who.WikiHidden
	place := engine.InComment(item, r.person.Name, more) + a.Web.Context() + a.Outside.Context()
	question := engine.Question(r.text, r.s.Today(ctx, r.person.ID), r.person.Name, names, nil, nil, place, nil)
	if !r.created {
		if a.History, err = r.s.goOnIn(ctx, r.chat, r.person.ID); err != nil {
			return "", "", nil, err
		}
	}
	a.History = append(a.History, question)
	err = a.Once(ctx, CommentSurface, func() error {
		public = postable(a.Final)
		if !more {
			return nil
		}
		a.Who.Shared, a.Who.Hidden, a.Who.WikiHidden, a.Who.Suggests, a.Who.Acts = false, nil, false, suggests, acts
		a.Audience = "private"
		ask := engine.PrivatePart(r.person.Name, suggests, acts)
		a.History = append(a.History, engine.Said(a.Final), ask)
		if err := q.AddMessage(ctx, queries.AddMessageParams{SessionID: r.chat, Role: "user", Content: ask.Content, RequestID: a.Asking.Request(), Audience: a.Audience}); err != nil {
			return err
		}
		if _, err := a.Run(ctx); err != nil {
			return err
		}
		if private = postable(a.Final); private == engine.NothingPrivate {
			private = ""
		}
		return nil
	})
	return public, private, a.Asking.Request(), err
}

// Once answers the last message of the history. then, if given, goes on within the same request after the first
// answer, such as the private part of an answer in a comment.
func (a *Answer) Once(ctx context.Context, surface string, then ...func() error) (err error) {
	q := a.Service.Queries
	// A comment is answered like a chat. What other places ask goes to the main list. A sub session has the model of
	// its web chat.
	task := TaskMain
	switch {
	case a.Collector:
		task = TaskCollector
	case a.Model != nil, surface == CommentSurface:
		task = TaskChat
	}
	if a.Model != nil && !a.Collector {
		a.Providers, err = a.Service.SessionProviders(ctx, a.Model.Model, a.Model.Effort)
	} else {
		a.Providers, err = a.Service.Providers(ctx, task, "")
	}
	if err != nil {
		return err
	}
	// Where no chat set it, the window is the model's that the list tries first.
	if a.Window == 0 {
		a.Window = a.Providers.Window
	}
	if a.Asking, err = a.Service.Begin(ctx, &a.Providers, a.Who, Request{Kind: KindAnswer, Chat: a.Chat, Trigger: a.Trigger, ModelList: task}); err != nil {
		return err
	}
	defer func() { a.Asking.End(ctx, Ended(err)) }()
	// The question is the last message: a chat that goes on has what came before it. Messages that waited are saved
	// already, and the answer takes them.
	question := a.History[len(a.History)-1].Content
	if n := len(a.Taken); n > 0 {
		// Both or neither: a taken message without its question would be answered without what kam tells the model.
		err = a.Service.Tx(ctx, func(tx pgx.Tx) error {
			q := q.WithTx(tx)
			taken, err := q.TakeMessages(ctx, queries.TakeMessagesParams{Ids: a.Taken, RequestID: a.Asking.Request()})
			if err != nil {
				return err
			}
			if len(taken) != n {
				return pgx.ErrNoRows
			}
			slices.Sort(taken)
			a.Taken = taken
			for i, message := range a.History[len(a.History)-n:] {
				if err := q.SetTakenContent(ctx, queries.SetTakenContentParams{ID: taken[i], Content: message.Content}); err != nil {
					return err
				}
			}
			return nil
		})
	} else {
		err = q.AddMessage(ctx, queries.AddMessageParams{SessionID: a.Chat, Role: "user", Content: question, Origin: a.Origin, Audience: a.Audience})
	}
	if err != nil {
		return err
	}
	if _, err = a.Run(ctx); err != nil {
		return err
	}
	for _, next := range then {
		if err = next(); err != nil {
			return err
		}
	}
	return nil
}

// A mention made by Pilot would notify people, and a file link could open a file of other work. Only their names stay.
var pilotLinks = regexp.MustCompile(`!?\[([^\]\n]*)\]\((?:person|file):[^)\s]*\)`)

func postable(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(pilotLinks.ReplaceAllString(text, "$1"), "\x00", ""))
	if runes := []rune(text); len(runes) > items.ItemTextLimit {
		text = strings.TrimSpace(string(runes[:items.ItemTextLimit-1])) + "…"
	}
	return text
}

// dropFailed takes back a question that got no answer. A new session would only be an empty entry in the person's
// list; one that went on keeps what came before, so the next question there goes on from its last answer.
func (s Service) dropFailed(ctx context.Context, session, person uuid.UUID, created bool, before int64) {
	if created {
		if _, err := s.Queries.DeleteSession(ctx, queries.DeleteSessionParams{ID: session, Actor: person}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Print("The session of a failed answer could not be deleted")
		}
		return
	}
	if err := s.Queries.DropUnfinishedAnswer(ctx, queries.DropUnfinishedAnswerParams{SessionID: session, First: before + 1}); err != nil {
		log.Print("The question of a failed answer could not be taken back")
	}
}
