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
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Someone mentions Pilot in a comment, and Pilot answers with a comment that everyone on the item reads.
// Behind each answer is a private chat of the person who asked. It holds the lookups and the suggested changes,
// so only that person sees and applies those.

// AskPilot starts an answer to a comment. It never fails the comment itself, which is saved already.
// Nothing starts for someone who was not offered Pilot in the first place.
func (s Service) AskPilot(ctx context.Context, person app.Person, scope items.ItemDetailsParams, comment int64, text string) {
	if !person.Web || !access.Can(person.Permissions, "ai.use") {
		return
	}
	ctx = context.WithoutCancel(ctx)
	text = strings.TrimSpace(pilotLinks.ReplaceAllString(text, "$1"))
	reply := commentReply{s: s, person: person, scope: scope, comment: comment, text: text}
	started := false
	err := s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		reply.chat, err = q.CreateAIChat(ctx, queries.CreateAIChatParams{Actor: person.ID, ItemID: pgtype.UUID{Bytes: scope.ItemID, Valid: true}, Surface: CommentCategory})
		if err != nil {
			return err
		}
		if err := q.TouchAIChat(ctx, queries.TouchAIChatParams{ID: reply.chat, Title: ChatTitle(strings.ReplaceAll(text, "@Pilot", ""))}); err != nil {
			return err
		}
		count, err := q.StartPilotReply(ctx, queries.StartPilotReplyParams{QuestionID: comment, ItemID: scope.ItemID, PersonID: person.ID, SessionID: reply.chat})
		if err == nil && count == 0 {
			err = pgx.ErrNoRows // AI is off here.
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
}

func (r commentReply) write(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, AnswerTimeout)
	defer cancel()
	text, private, err := r.answer(ctx)
	save, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer done()
	if err == nil && private {
		// Nothing is saved when the question was deleted, or when the person lost access meanwhile.
		var count int64
		if count, err = r.s.Queries.KeepPrivateReply(save, queries.KeepPrivateReplyParams{QuestionID: r.comment, Body: text}); err == nil && count == 0 {
			err = pgx.ErrNoRows
		}
	} else if err == nil {
		err = r.s.Tx(save, func(tx pgx.Tx) error {
			q := r.s.Queries.WithTx(tx)
			ready, err := q.ReadyPilotReply(save, r.comment)
			if err != nil {
				return err
			}
			answer, err := items.AddComment(save, tx, items.AddCommentParams{ItemID: ready.ItemID, Author: ready.Pilot, Body: text, ReplyTo: &r.comment})
			if err != nil {
				return err
			}
			if err := q.FinishPilotReply(save, queries.FinishPilotReplyParams{QuestionID: r.comment, AnswerID: answer}); err != nil {
				return err
			}
			_, err = notifications.AddEntry(save, tx, notifications.Entry{Recipient: r.person.ID, Activity: answer})
			return err
		})
	}
	if err == nil || errors.Is(err, pgx.ErrNoRows) {
		return
	}
	message := WhyNoAnswer(err, "comment")
	if err := r.s.Queries.FailPilotReply(save, queries.FailPilotReplyParams{QuestionID: r.comment, Message: message}); err != nil {
		log.Print("A failed answer could not be recorded")
	}
	// Without an answer, the chat would only be an empty entry in the person's list.
	if _, err := r.s.Queries.DeleteAIChat(save, queries.DeleteAIChatParams{ID: r.chat, Actor: r.person.ID}); err != nil {
		log.Print("The chat of a failed answer could not be deleted")
	}
}

func WhyNoAnswer(err error, feature string) string {
	var refusal Refusal
	switch {
	case errors.As(err, &refusal):
		return refusal.Message
	case errors.Is(err, assistant.ErrDeclined):
		return "Pilot can't help with this question."
	case errors.Is(err, assistant.ErrCutOff):
		return "The answer became too long. Ask for something smaller."
	case errors.Is(err, assistant.ErrKey):
		return KeyProblem
	}
	log.Printf("AI request failed (%s, %s)", feature, assistant.Reason(err))
	if assistant.Failure(err) == "balance" {
		return BalanceProblem
	}
	return "Pilot could not answer. Try again in a new message."
}

// Answer asks the model. Pilot looks with the access of the person who asked: the item's own project first, then any other
// project they can read. An answer that read a project which keeps its findings out of other projects' comments is private:
// only the person who asked reads it. Otherwise everyone on the item does.
func (r commentReply) answer(ctx context.Context) (text string, private bool, err error) {
	q := r.s.Queries
	projects, err := q.PilotProjects(ctx, queries.PilotProjectsParams{Actor: r.person.ID, Key: r.scope.Key})
	if err != nil {
		return "", false, err
	}
	wiki, err := q.PilotWikiOpen(ctx, r.scope.Key)
	if err != nil {
		return "", false, err
	}
	who := assistant.Caller{Person: r.person.ID, Shared: true, WikiHidden: !wiki}
	var names, others, closed []string
	item := ""
	for _, p := range projects {
		if p.Key != r.scope.Key && !p.InComments {
			closed = append(closed, p.Key)
			others = append(others, p.Name+" ("+p.Key+")")
		}
		who.Projects = append(who.Projects, p.Key)
		names = append(names, p.Name+" ("+p.Key+")")
		if p.ReadFiles {
			who.Files = append(who.Files, p.Key)
		}
		if p.ReadCode {
			who.Code = append(who.Code, p.Key)
		}
		if p.ReadSource {
			who.Source = append(who.Source, p.Key)
		}
		if p.Mode == "propose" && p.CanEdit {
			who.Suggests = append(who.Suggests, p.Key)
		}
	}
	chat, err := q.AIChat(ctx, queries.AIChatParams{ID: r.chat, Actor: r.person.ID})
	if err != nil {
		return "", false, err
	}
	if item = chat.Item; item == "" || !slices.Contains(who.Projects, r.scope.Key) {
		return "", false, Refusal{409, "AI is turned off in this project."}
	}
	a := Answer{Service: r.s, Who: who, Chat: r.chat, Sources: &Sources{Service: r.s, Person: r.person}, Emit: func(any) {}}
	if a.Web, err = r.s.Web(ctx); err != nil {
		return "", false, err
	}
	if a.Outside, err = r.s.OutsideFor(ctx, who, true, nil); err != nil {
		return "", false, err
	}
	defer a.Outside.Close()
	place := assistant.InComment(item, r.person.Name) + assistant.PrivateIfRead(others, r.person.Name) + a.Web.Context() + a.Outside.Context()
	a.History = []assistant.Message{assistant.Question(r.text, r.s.Today(ctx, r.person.ID), r.person.Name, names, who.Suggests, place, nil)}
	if err := a.Once(ctx, CommentCategory); err != nil {
		return "", false, err
	}
	if chat, err = q.AIChat(ctx, queries.AIChatParams{ID: r.chat, Actor: r.person.ID}); err != nil {
		return "", false, err
	}
	private = slices.ContainsFunc(chat.ReadProjects, func(key string) bool { return slices.Contains(closed, key) })
	return postable(a.Final), private, nil
}

func (a *Answer) Once(ctx context.Context, category string) (err error) {
	q := a.Service.Queries
	// A comment is answered like a chat. What other places ask is a general question.
	task := TaskGeneral
	if category == CommentCategory {
		task = TaskChat
	}
	if a.Providers, err = a.Service.Providers(ctx, task, ""); err != nil {
		return err
	}
	if a.Asking, err = a.Service.Begin(ctx, &a.Providers, a.Who, Request{Kind: KindAnswer, Chat: a.Chat}); err != nil {
		return err
	}
	defer func() { a.Asking.End(ctx, Ended(err)) }()
	// The question is the last message: a chat that goes on has what came before it.
	if err := q.AddAIMessage(ctx, queries.AddAIMessageParams{SessionID: a.Chat, Role: "user", Content: a.History[len(a.History)-1].Content, Origin: a.Origin}); err != nil {
		return err
	}
	_, err = a.Run(ctx)
	return err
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
