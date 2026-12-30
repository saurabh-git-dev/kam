package pilot

import (
	"slices"
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// What Pilot is used for and how well it works, for people who manage AI. The counts hold no names and no questions.

func (s Handlers) PilotUsage(c *gin.Context) {
	filter, ok := usageFilter(c)
	if !ok {
		return
	}
	days := filter.Days
	ctx := c.Request.Context()
	daily, err := s.Queries.RequestsByDay(ctx, filter)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	by, err := s.Queries.RequestsBy(ctx, queries.RequestsByParams(filter))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	counts, err := s.Queries.PilotCounts(ctx, int32(days))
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
	sessions, err := s.Queries.SessionCounts(ctx, int32(days))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	groups := make([]RequestsBy, len(by))
	for i, row := range by {
		groups[i] = RequestsBy(row)
	}
	shown := make([]PilotCount, len(counts))
	for i, row := range counts {
		shown[i] = PilotCount(row)
	}
	c.JSON(200, PilotUsageAnswer{Daily: daily, By: groups, Counts: shown, Sessions: sessionCounts(sessions), Ratings: ratings, Notes: notes})
}

// sessionCounts names each place by its label, adding up the surfaces that share one, and leaves out what is none.
func sessionCounts(rows []queries.SessionCountsRow) []PilotCount {
	var out []PilotCount
	for _, row := range rows {
		if row.Count == 0 {
			continue
		}
		if row.Topic == "place" {
			row.Name = placeLabel(row.Name)
		}
		if at := slices.IndexFunc(out, func(one PilotCount) bool { return one.Topic == row.Topic && one.Name == row.Name }); at >= 0 {
			out[at].Count += row.Count
		} else {
			out = append(out, PilotCount(row))
		}
	}
	return out
}

// The use of each person, kept apart from the numbers above so that those stay without names. It shows no more than the
// usage per person on the settings page does.
func (s Handlers) PilotUsageByPerson(c *gin.Context) {
	filter, ok := usageFilter(c)
	if !ok {
		return
	}
	people, err := s.Queries.RequestsByPerson(c.Request.Context(), queries.RequestsByPersonParams{Project: filter.Project, Days: filter.Days, Actor: filter.Actor, Kind: filter.Kind, Surface: filter.Surface, Mode: filter.Mode, Person: filter.Person, Model: filter.Model})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, people, "")
}

// usageFilter reads which requests to count: those of the last so many days, narrowed by each filter that is given.
func usageFilter(c *gin.Context) (queries.RequestsByDayParams, bool) {
	days, err := strconv.Atoi(c.DefaultQuery("days", "30"))
	filter := queries.RequestsByDayParams{Days: int32(days), Actor: base.Me(c).ID, Kind: c.Query("kind"), Surface: c.Query("surface"), Mode: c.Query("mode"),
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

// RequestsBy is the requests of one mode, surface, kind, role, kind of question, model or project. A project the
// reader cannot open has no name, and so has a question whose kind the model did not say, such as one answered
// without tools. Cost is in US dollars: the sum of what providers reported, for the Priced requests only.
type RequestsBy struct {
	Kind         string  `json:"kind" enum:"mode,surface,kind,role,question,model,project"`
	Name         string  `json:"name"`
	Requests     int64   `json:"requests"`
	Failed       int64   `json:"failed"`
	InputTokens  int64   `json:"inputTokens"`
	OutputTokens int64   `json:"outputTokens"`
	Cost         float64 `json:"cost"`
	Priced       int64   `json:"priced"`
}

type PilotCount struct {
	Topic string `json:"topic" doc:"request, suggestion, or conversation: and the kind of a conversation service for how its bot understood messages."`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type PilotUsageAnswer struct {
	Daily  []queries.RequestsByDayRow `json:"daily"`
	By     []RequestsBy               `json:"by"`
	Counts []PilotCount               `json:"counts"`
	// Sessions counts how sessions went: place, session (sub sessions), lookup (by model list), answer (by how it
	// ended), action (direct, card or undone), memory (saved) and waiting (now). Counts only, never content.
	Sessions []PilotCount               `json:"sessions"`
	Ratings  []queries.AnswerRatingsRow `json:"ratings"`
	Notes    []queries.RatingNotesRow   `json:"notes"`
}

type UsageFilter struct {
	Days int `json:"days,omitempty" doc:"The last so many days, today included, from 1 to 366. 30 when left out."`
	// Mode is research for answers in research mode, else normal.
	Mode string `json:"mode,omitempty" enum:"normal,research"`
	// Surface is where the request was asked, such as chat, summary or cause.
	Surface string `json:"surface,omitempty"`
	// Kind is what the request did.
	Kind    string `json:"kind,omitempty" enum:"answer,summary,compact"`
	Model   string `json:"model,omitempty" doc:"The name the provider knows it by."`
	Project string `json:"project,omitempty" doc:"The key of a project."`
	Person  string `json:"person,omitempty" doc:"The id of a person."`
}
