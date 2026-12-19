package pilot

import (
	"context"
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// What Pilot is used for and how well it works, for people who manage AI. The counts hold no names and no questions.

func (s Handlers) Numbers(c *gin.Context) {
	days, ok := numberOfDays(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	daily, err := s.Queries.AIRequestsByDay(ctx, int32(days))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	by, err := s.Queries.AIRequestsBy(ctx, queries.AIRequestsByParams{Days: int32(days), Actor: base.Me(c).ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	counts, err := s.Queries.PilotCounts(ctx, int32(days))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	unclear, err := s.Queries.UnclearMessages(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	ratings, err := s.Queries.AnswerRatings(ctx, int32(days))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	notes, err := s.Queries.RatingNotes(ctx, int32(days))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	groups := make([]AIRequestsBy, len(by))
	for i, row := range by {
		groups[i] = AIRequestsBy(row)
	}
	shown := make([]PilotCount, len(counts))
	for i, row := range counts {
		shown[i] = PilotCount(row)
	}
	c.JSON(200, NumbersAnswer{Daily: daily, By: groups, Counts: shown, Unclear: unclear, Ratings: ratings, Notes: notes})
}

// The use of each person, kept apart from the numbers above so that those stay without names. It shows no more than the
// usage per person on the settings page does.
func (s Handlers) NumbersByPerson(c *gin.Context) {
	days, ok := numberOfDays(c)
	if !ok {
		return
	}
	people, err := s.Queries.AIRequestsByPerson(c.Request.Context(), int32(days))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, people, "")
}

func numberOfDays(c *gin.Context) (int, bool) {
	days, err := strconv.Atoi(c.DefaultQuery("days", "30"))
	if err != nil || days < 1 || days > 366 {
		base.Problem(c, base.BadRequest, "")
		return 0, false
	}
	return days, true
}

func (s Handlers) ForgetUnclear(c *gin.Context) {
	if s.SettingsChange(c, "Deleted the Slack messages that Pilot did not understand", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return "", q.ForgetUnclearMessages(ctx)
	}) {
		c.Status(204)
	}
}

// AIRequestsBy is the requests of one feature, provider, model or project. A project the reader cannot open has no
// name. Cost is in US dollars: the sum of what providers reported, for the Priced requests only.
type AIRequestsBy struct {
	Kind         string  `json:"kind" enum:"feature,provider,model,project"`
	Name         string  `json:"name"`
	Requests     int64   `json:"requests"`
	Failed       int64   `json:"failed"`
	InputTokens  int64   `json:"inputTokens"`
	OutputTokens int64   `json:"outputTokens"`
	Cost         float64 `json:"cost"`
	Priced       int64   `json:"priced"`
}

// PilotCount is how often something happened with Pilot, such as an outcome in Slack.
type PilotCount struct {
	Topic string `json:"topic" enum:"slack,request,suggestion"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// NumbersAnswer is how Pilot was used in the days asked for, without names of people.
type NumbersAnswer struct {
	Daily   []queries.AIRequestsByDayRow `json:"daily"`
	By      []AIRequestsBy               `json:"by"`
	Counts  []PilotCount                 `json:"counts"`
	Unclear []queries.UnclearMessagesRow `json:"unclear"`
	Ratings []queries.AnswerRatingsRow   `json:"ratings"`
	Notes   []queries.RatingNotesRow     `json:"notes"`
}

// DaysQuery is how many days back the numbers go, 1 to 366. Without it, 30.
type DaysQuery struct {
	Days int `json:"days,omitempty"`
}
