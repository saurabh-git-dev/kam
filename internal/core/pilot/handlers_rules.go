package pilot

import (
	"context"
	"slices"
	"strings"

	asked "kam/internal/contracts/assistant"
	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
)

// The team's rules for Pilot, the parts of Pilot settings besides models, web reading and instructions: the places
// where Pilot answers, the highest mode a project can have, the limits, memory and the small numbers.

// Place is where people talk with Pilot, as the Places part lists it. One label can stand for several surfaces, such
// as the ways a web chat starts; turning the place off turns them all off.
type Place struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Off   bool   `json:"off"`
}

type Rules struct {
	Places               []Place `json:"places"`
	HighestMode          string  `json:"highestMode" enum:"read,propose,act"`
	Memory               bool    `json:"memory"`
	MemoryLimit          int32   `json:"memoryLimit"`
	SessionsAtOnce       int32   `json:"sessionsAtOnce"`
	SubSessions          int32   `json:"subSessions"`
	ReasoningAtOnce      int32   `json:"reasoningAtOnce"`
	AnswerMinutes        int32   `json:"answerMinutes"`
	ReasoningMinutes     int32   `json:"reasoningMinutes"`
	ProgressMinutes      int32   `json:"progressMinutes"`
	WaitingMessages      int32   `json:"waitingMessages"`
	SessionGapHours      int32   `json:"sessionGapHours"`
	PostRetryMinutes     int32   `json:"postRetryMinutes"`
	RestartResumeMinutes int32   `json:"restartResumeMinutes"`
	CreateCardHours      int32   `json:"createCardHours"`
	CardHours            int32   `json:"cardHours"`
	CardRefreshMinutes   int32   `json:"cardRefreshMinutes"`
	NearbyExchanges      int32   `json:"nearbyExchanges"`
	NearbyHours          int32   `json:"nearbyHours"`
}

// RulesInput saves the rules it gives; one left out keeps what was saved.
type RulesInput struct {
	PlacesOff            []string `json:"placesOff,omitempty" check:"max=50" doc:"The kinds of the places to turn off, from places; every other place is on."`
	HighestMode          *string  `json:"highestMode,omitempty" enum:"read,propose,act"`
	Memory               *bool    `json:"memory,omitempty"`
	MemoryLimit          *int32   `json:"memoryLimit,omitempty" check:"min=1,max=2000"`
	SessionsAtOnce       *int32   `json:"sessionsAtOnce,omitempty" check:"min=1,max=100"`
	SubSessions          *int32   `json:"subSessions,omitempty" check:"min=0,max=20"`
	ReasoningAtOnce      *int32   `json:"reasoningAtOnce,omitempty" check:"min=0,max=20" doc:"At most subSessions."`
	AnswerMinutes        *int32   `json:"answerMinutes,omitempty" check:"min=1,max=60"`
	ReasoningMinutes     *int32   `json:"reasoningMinutes,omitempty" check:"min=1,max=120"`
	ProgressMinutes      *int32   `json:"progressMinutes,omitempty" check:"min=0,max=60" doc:"0 posts no progress lines."`
	WaitingMessages      *int32   `json:"waitingMessages,omitempty" check:"min=1,max=100"`
	SessionGapHours      *int32   `json:"sessionGapHours,omitempty" check:"min=1,max=720"`
	PostRetryMinutes     *int32   `json:"postRetryMinutes,omitempty" check:"min=0,max=60"`
	RestartResumeMinutes *int32   `json:"restartResumeMinutes,omitempty" check:"min=0,max=60"`
	CreateCardHours      *int32   `json:"createCardHours,omitempty" check:"min=1,max=720"`
	CardHours            *int32   `json:"cardHours,omitempty" check:"min=1,max=720"`
	CardRefreshMinutes   *int32   `json:"cardRefreshMinutes,omitempty" check:"min=1,max=1440"`
	NearbyExchanges      *int32   `json:"nearbyExchanges,omitempty" check:"min=0,max=10" doc:"How many of the person's last exchanges with Pilot near a place come with a question there. 0 sends none."`
	NearbyHours          *int32   `json:"nearbyHours,omitempty" check:"min=1,max=720" doc:"How old those exchanges may be."`
	// SetPlaces says placesOff is given, so that an empty list turns every place on.
	SetPlaces bool `json:"setPlaces,omitempty"`
}

// places are the surfaces people talk with Pilot in, one for each label. A sub session and a summary belong to
// something else, so they are not places of their own.
func places(off []string) []Place {
	var out []Place
	for _, one := range asked.Surfaces.All() {
		if one.Kind == SubCategory || one.Kind == "summary" || slices.ContainsFunc(out, func(p Place) bool { return p.Label == one.Impl.Label }) {
			continue
		}
		out = append(out, Place{Kind: one.Kind, Label: one.Impl.Label, Off: placeOff(off, one.Kind)})
	}
	slices.SortFunc(out, func(a, b Place) int { return strings.Compare(a.Label, b.Label) })
	return out
}

// placeOff says whether a surface is turned off, by its own kind or by another of the same label.
func placeOff(off []string, kind string) bool {
	surface, _ := asked.Lookup(kind)
	return slices.ContainsFunc(off, func(one string) bool {
		other, known := asked.Lookup(one)
		return one == kind || known && other.Label == surface.Label
	})
}

// PlaceTurnedOff says whether the team turned Pilot off where a message was written.
func (s Service) PlaceTurnedOff(ctx context.Context, surface string) (bool, error) {
	rules, err := s.Queries.PilotRules(ctx)
	return err == nil && placeOff(rules.SurfacesOff, surface), err
}

func rulesOf(row queries.PilotRulesRow) Rules {
	return Rules{Places: places(row.SurfacesOff), HighestMode: row.HighestMode, Memory: row.Memory, MemoryLimit: row.MemoryLimit,
		SessionsAtOnce: row.SessionsAtOnce, SubSessions: row.SubSessions, ReasoningAtOnce: row.ReasoningAtOnce, AnswerMinutes: row.AnswerMinutes,
		ReasoningMinutes: row.ReasoningMinutes, ProgressMinutes: row.ProgressMinutes, WaitingMessages: row.WaitingMessages,
		SessionGapHours: row.SessionGapHours, PostRetryMinutes: row.PostRetryMinutes, RestartResumeMinutes: row.RestartResumeMinutes,
		CreateCardHours: row.CreateCardHours, CardHours: row.CardHours, CardRefreshMinutes: row.CardRefreshMinutes,
		NearbyExchanges: row.NearbyExchanges, NearbyHours: row.NearbyHours}
}

func (s Handlers) PilotRules(c *gin.Context) {
	row, err := s.Queries.PilotRules(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, rulesOf(row))
}

func (s Handlers) SavePilotRules(c *gin.Context) {
	var input RulesInput
	problems, ok := base.Read(c, &input, 8192)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	saved, err := s.Queries.PilotRules(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	subs, reasoning := saved.SubSessions, saved.ReasoningAtOnce
	if input.SubSessions != nil {
		subs = *input.SubSessions
	}
	if input.ReasoningAtOnce != nil {
		reasoning = *input.ReasoningAtOnce
	}
	if reasoning > subs {
		problems = append(problems, base.FieldError{Pointer: "#/reasoningAtOnce", Detail: "Allow at most as many reasoning lookups as sub sessions."})
	}
	var off []string
	if input.SetPlaces {
		off = []string{}
		for _, kind := range input.PlacesOff {
			if _, known := asked.Lookup(kind); !known {
				problems = append(problems, base.FieldError{Pointer: "#/placesOff", Detail: "There is no place " + kind + "."})
			} else if !slices.Contains(off, kind) {
				off = append(off, kind)
			}
		}
	}
	if base.Refuse(c, problems...) {
		return
	}
	err = s.Queries.SavePilotRules(ctx, queries.SavePilotRulesParams{SurfacesOff: off, HighestMode: input.HighestMode, Memory: input.Memory,
		MemoryLimit: input.MemoryLimit, SessionsAtOnce: input.SessionsAtOnce, SubSessions: input.SubSessions, ReasoningAtOnce: input.ReasoningAtOnce,
		AnswerMinutes: input.AnswerMinutes, ReasoningMinutes: input.ReasoningMinutes, ProgressMinutes: input.ProgressMinutes,
		WaitingMessages: input.WaitingMessages, SessionGapHours: input.SessionGapHours, PostRetryMinutes: input.PostRetryMinutes,
		RestartResumeMinutes: input.RestartResumeMinutes, CreateCardHours: input.CreateCardHours, CardHours: input.CardHours,
		CardRefreshMinutes: input.CardRefreshMinutes, NearbyExchanges: input.NearbyExchanges, NearbyHours: input.NearbyHours})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}
