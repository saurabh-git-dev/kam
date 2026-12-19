package pilot

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
)

// KeyProblem is shown when no provider accepts its key.
const KeyProblem = "The AI provider rejected the API key of this workspace. Someone who manages AI needs to check it."

// BalanceProblem is shown when the AI provider takes no more requests until someone pays or raises the limit there.
const BalanceProblem = "The AI provider has no balance left, or its spending limit is reached. Someone who manages AI needs to check it there."

// Refusal is a reason the person can act on. Other failures stay generic.
type Refusal struct {
	Status  int
	Message string
}

func (e Refusal) Error() string { return e.Message }

func (s Service) Web(ctx context.Context) (assistant.Web, error) {
	settings, err := s.Queries.AISettings(ctx)
	web := assistant.Web{On: err == nil && settings.WebMode != "off"}
	if settings.WebMode == "list" {
		web.Sites = settings.WebSites
		// An empty list would otherwise mean any website.
		web.On = web.On && len(web.Sites) > 0
	}
	return web, err
}

// AllowProjects adds the projects where AI is on, with what may be read there.
func AllowProjects(who *assistant.Caller, projects []queries.AIProjectsRow) {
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

// ReserveAI holds the most tokens that a call may use, when that stays within the limits. FinishAI settles it.
func (s Service) ReserveAI(ctx context.Context, who assistant.Caller, project pgtype.UUID, feature string, tokens int64) (int64, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	limits, err := q.LockAISettings(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, Refusal{409, "AI is turned off in this " + product.Name + "."}
	}
	if err != nil {
		return 0, err
	}
	spend, err := q.AISpend(ctx, who.Person)
	if err != nil {
		return 0, err
	}
	switch {
	case feature == Research && spend.Researching > 0:
		return 0, Refusal{409, "Pilot is still looking into something else for you. Wait until it finishes, or stop it."}
	case feature != Research && spend.Running > 0:
		return 0, Refusal{409, "Pilot is still working on your last request. Try again when it finishes."}
	case spend.PersonToday+tokens > limits.PersonDailyTokens:
		return 0, Refusal{429, "You have reached today's AI limit. It resets at midnight UTC."}
	case spend.KamMonth+tokens > limits.MonthlyTokens:
		return 0, Refusal{429, "This " + product.Name + " has reached this month's AI limit. An admin can raise it."}
	}
	id, err := q.ReserveAIUsage(ctx, queries.ReserveAIUsageParams{PersonID: who.Person, ProjectID: project, Feature: feature, ReservedTokens: tokens})
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// FinishAI records what a call used. Held tokens keep counting against the limits, for a call that failed when it is
// unknown whether it was billed. It goes on when the request was cancelled, because the call was made either way.
func (s Service) FinishAI(ctx context.Context, usage int64, status, model string, used assistant.Usage, held int64) {
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	row := queries.FinishAIUsageParams{ID: usage, Status: status, Provider: used.Provider, Model: model, InputTokens: used.Input,
		OutputTokens: used.Output, CacheReadTokens: used.CacheRead, CacheWriteTokens: used.CacheWrite, HeldTokens: held}
	if used.Cost != nil {
		row.InputCost, row.OutputCost, row.TotalCost = used.Cost.Input, used.Cost.Output, &used.Cost.Total
	}
	if err := s.Queries.FinishAIUsage(finish, row); err != nil {
		log.Print("AI usage could not be recorded")
	}
}
