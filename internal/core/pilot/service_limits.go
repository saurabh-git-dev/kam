package pilot

import (
	"cmp"
	"context"
	"errors"
	"log"
	"math"
	"slices"
	"time"

	"kam/internal/core/ai"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const KeyProblem = "The AI provider rejected the API key of this workspace. Someone who manages AI needs to check it."

const BalanceProblem = "The AI provider has no balance left, or its spending limit is reached. Someone who manages AI needs to check it there."

type Refusal struct {
	Status  int
	Message string
}

func (e Refusal) Error() string { return e.Message }

func (s Service) Web(ctx context.Context) (engine.Web, error) {
	settings, err := s.Queries.Settings(ctx)
	web := engine.Web{On: err == nil && settings.WebMode != "off"}
	if settings.WebMode == "list" {
		web.Sites = settings.WebSites
		// An empty list would otherwise mean any website.
		web.On = web.On && len(web.Sites) > 0
	}
	return web, err
}

func AllowProjects(who *engine.Caller, projects []queries.ProjectSettingsRow) {
	for _, p := range projects {
		if p.Mode == "off" {
			continue
		}
		who.Projects = append(who.Projects, p.Key)
		if p.ReadFiles {
			who.Files = append(who.Files, p.Key)
		}
		if p.ReadCode {
			who.Code = append(who.Code, p.Key)
		}
		if p.ReadSource {
			who.Source = append(who.Source, p.Key)
		}
	}
}

// LeaveOutArchived keeps the work of archived projects out of what Pilot searches and lists, such as when it looks
// for work that already exists. Agents over MCP list them as before.
func LeaveOutArchived(who *engine.Caller, projects []queries.ProjectSettingsRow) {
	for _, p := range projects {
		if p.Archived && slices.Contains(who.Projects, p.Key) {
			who.Archived = append(who.Archived, p.Key)
		}
	}
}

// AllowChanges lets Pilot suggest changes to a project the person may edit where the project allows it, and make
// clear ones itself where it lets Pilot act.
func AllowChanges(who *engine.Caller, p queries.ProjectSettingsRow) {
	if (p.Allowed == "propose" || p.Allowed == "act") && p.CanEdit {
		who.Suggests = append(who.Suggests, p.Key)
		if p.Allowed == "act" {
			who.Acts = append(who.Acts, p.Key)
		}
	}
}

// What a request does.
const (
	KindAnswer  = "answer"
	KindSummary = "summary"
	KindCompact = "compact"
	// KindAdvice is the advisor's answer to a question of an answer.
	KindAdvice = "advice"
)

// Request is what a person asks Pilot, for which project and session. It is counted by the surface of its session.
type Request struct {
	// Surface is given for a request that has no session yet, such as a summary of an item.
	Surface string
	// Kind is what it does: answer, summary or compact.
	Kind string
	// Research says it answers in research mode.
	Research bool
	Project  pgtype.UUID
	Chat     uuid.UUID
	// Trigger is what started it: message, choice, schedule or again. Empty is a message.
	Trigger string
	// ModelList is the list its model came from: chat, main, collector or advisor. Empty is chat.
	ModelList string
}

// Asking is a request that is being answered. Each call the providers make for it is written down by the AI service
// and named here.
type Asking struct {
	s      Service
	person uuid.UUID
	// Number names the request.
	Number int64
	// session is the session whose answers this request writes, which keeps how much of its model's window it fills.
	session uuid.UUID
}

// Begin lets a request start when AI is on, the person is not being answered already and their allowance is not
// used up. Every call the providers make for it is then written down. End closes it.
func (s Service) Begin(ctx context.Context, providers *engine.Providers, who engine.Caller, asked Request) (*Asking, error) {
	a := &Asking{s: s, person: who.Person}
	if asked.Kind == KindAnswer {
		a.session = asked.Chat
	}
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		limits, err := q.LockSettings(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return Refusal{409, "AI is turned off in this " + product.Name + "."}
		}
		if err != nil {
			return err
		}
		running, err := q.RunningRequests(ctx, who.Person)
		if err != nil {
			return err
		}
		// Pilot answers in several of a person's sessions at once, each one at a time. Longer research runs next to
		// them, but only one at a time.
		answering := 0
		for _, one := range running {
			if one.Research && asked.Research {
				return Refusal{409, "Pilot is still looking into something else for you. Wait until it finishes, or stop it."}
			}
			// Sub sessions and the advisor have limits of their own.
			if !one.Research && !one.Old && !one.Sub && one.ModelList != TaskAdvisor {
				answering++
			}
		}
		if !asked.Research && answering >= int(limits.SessionsAtOnce) {
			return Refusal{409, "Pilot is answering you in too many places at once. Try again when one of them finishes."}
		}
		if err := spent(ctx, tx, who.Person, limits.PersonDailyAllowance, limits.PersonMonthlyAllowance, limits.TeamMonthlyAllowance); err != nil {
			return err
		}
		a.Number, err = q.OpenRequest(ctx, queries.OpenRequestParams{PersonID: who.Person, ProjectID: asked.Project, SessionID: support.Maybe(asked.Chat),
			Surface: asked.Surface, Kind: asked.Kind, Research: asked.Research, Trigger: asked.Trigger, ModelList: asked.ModelList})
		return err
	})
	if err != nil {
		return nil, err
	}
	providers.Used = a.recorder(a.session)
	return a, nil
}

// Track writes down the calls of other providers for the same request, such as the summary models while a chat is
// answered. Their calls say nothing of how full the chat is.
func (a *Asking) Track(providers *engine.Providers) { providers.Used = a.recorder(uuid.Nil) }

func (a *Asking) recorder(session uuid.UUID) func(context.Context, engine.Provider, string, engine.Usage, time.Duration, error) {
	return func(ctx context.Context, one engine.Provider, model string, used engine.Usage, took time.Duration, failure error) {
		a.called(ctx, session, one, model, used, took, failure)
	}
}

// spent refuses when an allowance is used up. An allowance that is not set is no limit. The call that passes one is
// still answered, because what a call costs is only known after it.
func spent(ctx context.Context, db pgx.Tx, person uuid.UUID, daily, monthly, team *float64) error {
	mine, err := queries.New(db).PersonSpent(ctx, person)
	var all float64
	if err == nil {
		all, err = ai.SpentThisMonth(ctx, db)
	}
	switch {
	case err != nil:
		return err
	case daily != nil && mine.Today >= *daily:
		return Refusal{429, "You have reached today's AI limit. It resets at midnight UTC."}
	case monthly != nil && mine.Month >= *monthly:
		return Refusal{429, "You have reached this month's AI limit. It resets when the month ends."}
	case team != nil && all >= *team:
		return Refusal{429, "This " + product.Name + " has reached this month's AI limit. An admin can raise it."}
	}
	return nil
}

// Within says whether the answer may go on with another call: AI is still on and no allowance is used up.
func (a *Asking) Within(ctx context.Context) error {
	limits, err := a.s.Queries.Allowances(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return Refusal{409, "AI was turned off in this " + product.Name + "."}
	}
	if err != nil {
		return err
	}
	var refusal Refusal
	err = a.s.Tx(ctx, func(tx pgx.Tx) error {
		return spent(ctx, tx, a.person, limits.PersonDailyAllowance, limits.PersonMonthlyAllowance, limits.TeamMonthlyAllowance)
	})
	if errors.As(err, &refusal) {
		return Refusal{429, "The AI limit was reached before this answer was finished. A workspace admin can raise it."}
	} else if err != nil {
		return err
	}
	return nil
}

// called writes a call down and names it as one of this request's, at once. It goes on when the request was
// cancelled, because the call was made either way.
func (a *Asking) called(ctx context.Context, session uuid.UUID, one engine.Provider, model string, used engine.Usage, took time.Duration, failure error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	call := ai.Called{Account: one.Account, Provider: one.Kind, Model: one.ModelID, Answered: cmp.Or(model, one.Model), Effort: one.Effort,
		Status: "done", Reported: used.Tokens() > 0 || used.CacheRead > 0 || used.CacheWrite > 0, Usage: used, Duration: took}
	switch {
	case errors.Is(failure, context.Canceled):
		call.Status = "stopped"
	case failure != nil:
		call.Status, call.Failure = "failed", engine.Failure(failure)
		if detail := engine.Explain(failure); detail != nil {
			call.Detail = support.Cut(detail.Error(), 1000)
		}
	}
	err := a.s.Tx(ctx, func(tx pgx.Tx) error {
		id, err := a.s.AI.Record(ctx, tx, call)
		if err != nil {
			return err
		}
		q := a.s.Queries.WithTx(tx)
		if session != uuid.Nil && failure == nil && used.Input > 0 {
			// The next call reads this prompt and this answer again.
			if err := q.SetSessionContext(ctx, queries.SetSessionContextParams{Tokens: int32(min(used.Input+used.Output, math.MaxInt32)), ID: session}); err != nil {
				return err
			}
		}
		return q.AddRequestCall(ctx, queries.AddRequestCallParams{UsageID: id, RequestID: a.Number})
	})
	if err != nil {
		log.Print("AI usage could not be recorded")
	}
}

// Ended says how a request ended: done when it answered, stopped when the person stopped it, else failed.
func Ended(err error) string {
	switch {
	case err == nil:
		return "done"
	case errors.Is(err, context.Canceled) || errors.Is(err, ErrStopped):
		return "stopped"
	}
	return "failed"
}

// End closes the request with how it ended. It goes on when the request was cancelled.
func (a *Asking) End(ctx context.Context, status string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := a.s.Queries.EndRequest(ctx, queries.EndRequestParams{ID: a.Number, Status: status}); err != nil {
		log.Print("the end of an AI request could not be recorded")
	}
}

// Request is the request that wrote a message of Pilot.
func (a *Asking) Request() *int64 {
	if a == nil {
		return nil
	}
	return &a.Number
}
