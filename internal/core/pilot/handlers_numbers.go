package pilot

import (
	"context"
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// What Pilot is used for and how well it works, for people who manage AI. The counts hold no names and no questions.

func (s Handlers) Numbers(c *gin.Context) {
	filter, ok := usageFilter(c)
	if !ok {
		return
	}
	days := filter.Days
	ctx := c.Request.Context()
	daily, err := s.Queries.AIRequestsByDay(ctx, filter)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	by, err := s.Queries.AIRequestsBy(ctx, queries.AIRequestsByParams(filter))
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
	filter, ok := usageFilter(c)
	if !ok {
		return
	}
	people, err := s.Queries.AIRequestsByPerson(c.Request.Context(), queries.AIRequestsByPersonParams{Project: filter.Project, Days: filter.Days, Actor: filter.Actor, Feature: filter.Feature, Task: filter.Task, Person: filter.Person, Model: filter.Model})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, people, "")
}

// usageFilter reads which requests to count: those of the last so many days, narrowed by each filter that is given.
func usageFilter(c *gin.Context) (queries.AIRequestsByDayParams, bool) {
	days, err := strconv.Atoi(c.DefaultQuery("days", "30"))
	filter := queries.AIRequestsByDayParams{Days: int32(days), Actor: base.Me(c).ID, Feature: c.Query("feature"), Task: c.Query("task"),
		Model: c.Query("model"), Project: c.Query("project")}
	if one := c.Query("person"); one != "" && err == nil {
		var id uuid.UUID
		id, err = uuid.Parse(one)
		filter.Person = pgtype.UUID{Bytes: id, Valid: true}
	}
	if err != nil || days < 1 || days > 366 {
		base.Problem(c, base.BadRequest, "")
		return filter, false
	}
	return filter, true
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
	Kind         string  `json:"kind" enum:"feature,task,model,project"`
	Name         string  `json:"name"`
	Requests     int64   `json:"requests"`
	Failed       int64   `json:"failed"`
	InputTokens  int64   `json:"inputTokens"`
	OutputTokens int64   `json:"outputTokens"`
	Cost         float64 `json:"cost"`
	Priced       int64   `json:"priced"`
}

type PilotCount struct {
	Topic string `json:"topic" enum:"slack,request,suggestion"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type NumbersAnswer struct {
	Daily   []queries.AIRequestsByDayRow `json:"daily"`
	By      []AIRequestsBy               `json:"by"`
	Counts  []PilotCount                 `json:"counts"`
	Unclear []queries.UnclearMessagesRow `json:"unclear"`
	Ratings []queries.AnswerRatingsRow   `json:"ratings"`
	Notes   []queries.RatingNotesRow     `json:"notes"`
}

type UsageFilter struct {
	Days    int    `json:"days,omitempty" doc:"The last so many days, today included, from 1 to 366. 30 when left out."`
	Feature string `json:"feature,omitempty" doc:"Where in kam it was asked, such as chat or item_summary."`
	Task    string `json:"task,omitempty" enum:"chat,summary,general"`
	Model   string `json:"model,omitempty" doc:"The name the provider knows it by."`
	Project string `json:"project,omitempty" doc:"The key of a project."`
	Person  string `json:"person,omitempty" doc:"The id of a person."`
}
