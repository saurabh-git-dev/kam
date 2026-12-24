package ai

import (
	"strconv"
	"time"

	"kam/internal/core/ai/queries"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type UsageQuery struct {
	Days     int    `json:"days,omitempty" doc:"The last so many days, today included, from 1 to 366. 30 when left out."`
	Provider string `json:"provider,omitempty"`
	Account  string `json:"account,omitempty" doc:"The id of an account."`
	Model    string `json:"model,omitempty" doc:"The name the provider knows it by."`
}

// UsageAnswer is what the calls to the providers used and cost, as the AI service wrote them down. It knows nothing
// of who asked.
type UsageAnswer struct {
	Totals   queries.AIUsageTotalsRow    `json:"totals"`
	Previous queries.AIUsageTotalsRow    `json:"previous" doc:"The same number of days just before."`
	Daily    []queries.AIUsageDailyRow   `json:"daily"`
	Groups   []UsageGroup                `json:"groups"`
	Calls    []queries.AIUsageCallsRow   `json:"calls" doc:"The newest 100."`
	Choices  []queries.AIUsageChoicesRow `json:"choices" doc:"Every provider, account and model that was ever used."`
}

type UsageGroup struct {
	Kind  string `json:"kind" enum:"model,provider,account,effort"`
	Key   string `json:"key"`
	Label string `json:"label"`
	// Provider is the provider of a model or an account; empty for an effort, which any provider has.
	Provider     string  `json:"provider"`
	Calls        int64   `json:"calls"`
	Failed       int64   `json:"failed"`
	InputTokens  int64   `json:"inputTokens"`
	OutputTokens int64   `json:"outputTokens"`
	Cost         float64 `json:"cost"`
}

func (s Handlers) Usage(c *gin.Context) {
	days, err := strconv.Atoi(c.DefaultQuery("days", "30"))
	account := pgtype.UUID{}
	if one := c.Query("account"); one != "" && err == nil {
		var id uuid.UUID
		id, err = uuid.Parse(one)
		account = pgtype.UUID{Bytes: id, Valid: true}
	}
	if err != nil || days < 1 || days > 366 {
		base.Problem(c, base.BadRequest, "")
		return
	}
	// Days begin at midnight UTC, as Pilot's limits do.
	today := time.Now().UTC().Truncate(24 * time.Hour)
	until := today.AddDate(0, 0, 1)
	since := until.AddDate(0, 0, -days)
	at := func(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
	window := queries.AIUsageTotalsParams{Since: at(since), Until: at(until), Provider: c.Query("provider"), Account: account, Model: c.Query("model")}
	ctx := c.Request.Context()
	var answer UsageAnswer
	before := window
	before.Since, before.Until = at(since.AddDate(0, 0, -days)), at(since)
	if answer.Totals, err = s.Queries.AIUsageTotals(ctx, window); err == nil {
		answer.Previous, err = s.Queries.AIUsageTotals(ctx, before)
	}
	if err == nil {
		answer.Daily, err = s.Queries.AIUsageDaily(ctx, queries.AIUsageDailyParams(window))
	}
	var groups []queries.AIUsageGroupsRow
	if err == nil {
		groups, err = s.Queries.AIUsageGroups(ctx, queries.AIUsageGroupsParams(window))
	}
	if err == nil {
		answer.Calls, err = s.Queries.AIUsageCalls(ctx, queries.AIUsageCallsParams(window))
	}
	if err == nil {
		answer.Choices, err = s.Queries.AIUsageChoices(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer.Groups = make([]UsageGroup, len(groups))
	for i, g := range groups {
		answer.Groups[i] = UsageGroup(g)
	}
	c.JSON(200, answer)
}
