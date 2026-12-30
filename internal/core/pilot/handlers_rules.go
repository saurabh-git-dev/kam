package pilot

import (
	"context"
	"slices"
	"strings"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
)

// The team's rules for Pilot, the parts of Pilot settings besides models, web reading and instructions: the places
// where Pilot answers, the highest mode a project can have, the limits, memory and the small numbers.

// Place is where people talk with Pilot, as the Places part lists it, by the first of its surfaces. One place can stand
// for several surfaces, such as the ways a web chat starts; turning the place off turns them all off.
type Place struct {
	Surface string `json:"surface"`
	Place   string `json:"place"`
	Off     bool   `json:"off"`
}

type Rules struct {
	Places               []Place `json:"places"`
	HighestMode          string  `json:"highestMode" enum:"read,propose,act"`
	Memory               bool    `json:"memory"`
	MemoryLimit          int32   `json:"memoryLimit"`
	SessionsAtOnce       int32   `json:"sessionsAtOnce"`
	SubSessions          int32   `json:"subSessions"`
	AdvisorAtOnce        int32   `json:"advisorAtOnce"`
	AnswerMinutes        int32   `json:"answerMinutes"`
	CollectorMinutes     int32   `json:"collectorMinutes"`
	HelperTokens         int64   `json:"helperTokens"`
	AnswerLookups        int32   `json:"answerLookups"`
	SubSessionLookups    int32   `json:"subSessionLookups"`
	AnswerTokens         int64   `json:"answerTokens"`
	SubSessionMinutes    int32   `json:"subSessionMinutes"`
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
	PlacesOff            []string `json:"placesOff,omitempty" check:"max=50" doc:"The surfaces of the places to turn off, from places; every other place is on."`
	HighestMode          *string  `json:"highestMode,omitempty" enum:"read,propose,act"`
	Memory               *bool    `json:"memory,omitempty"`
	MemoryLimit          *int32   `json:"memoryLimit,omitempty" check:"min=1,max=2000"`
	SessionsAtOnce       *int32   `json:"sessionsAtOnce,omitempty" check:"min=1,max=100"`
	SubSessions          *int32   `json:"subSessions,omitempty" check:"min=0,max=20"`
	AdvisorAtOnce        *int32   `json:"advisorAtOnce,omitempty" check:"min=0,max=20"`
	AnswerMinutes        *int32   `json:"answerMinutes,omitempty" check:"min=1,max=60"`
	CollectorMinutes     *int32   `json:"collectorMinutes,omitempty" check:"min=1,max=120"`
	HelperTokens         *int64   `json:"helperTokens,omitempty" check:"min=0,max=100000000" doc:"Tokens the collectors and the advisor may use for one question together. 0 turns them off."`
	AnswerLookups        *int32   `json:"answerLookups,omitempty" check:"min=1,max=200" doc:"Lookups one answer may make. Research mode makes at least 40."`
	SubSessionLookups    *int32   `json:"subSessionLookups,omitempty" check:"min=1,max=1000" doc:"Lookups one answer of a sub session or a collector may make."`
	AnswerTokens         *int64   `json:"answerTokens,omitempty" check:"min=100000,max=100000000" doc:"Tokens one answer may use, not counting what the provider read from its cache."`
	SubSessionMinutes    *int32   `json:"subSessionMinutes,omitempty" check:"min=1,max=240"`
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
	for _, one := range pilotpoint.Surfaces.All() {
		if one.Kind == SubSurface || one.Kind == "summary" || slices.ContainsFunc(out, func(p Place) bool { return p.Place == one.Impl.Label }) {
			continue
		}
		out = append(out, Place{Surface: one.Kind, Place: one.Impl.Label, Off: placeOff(off, one.Kind)})
	}
	slices.SortFunc(out, func(a, b Place) int { return strings.Compare(a.Place, b.Place) })
	return out
}

// placeOff says whether a surface is turned off, by its own kind or by another of the same label.
func placeOff(off []string, kind string) bool {
	surface, _ := pilotpoint.Lookup(kind)
	return slices.ContainsFunc(off, func(one string) bool {
		other, known := pilotpoint.Lookup(one)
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
		SessionsAtOnce: row.SessionsAtOnce, SubSessions: row.SubSessions, AdvisorAtOnce: row.AdvisorAtOnce, AnswerMinutes: row.AnswerMinutes,
		CollectorMinutes: row.CollectorMinutes, HelperTokens: row.HelperTokens, AnswerLookups: row.AnswerLookups, SubSessionLookups: row.SubSessionLookups,
		AnswerTokens: row.AnswerTokens, SubSessionMinutes: row.SubSessionMinutes, ProgressMinutes: row.ProgressMinutes, WaitingMessages: row.WaitingMessages,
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
	var off []string
	if input.SetPlaces {
		off = []string{}
		for _, kind := range input.PlacesOff {
			if _, known := pilotpoint.Lookup(kind); !known {
				problems = append(problems, base.FieldError{Pointer: "#/placesOff", Detail: "There is no place " + kind + "."})
			} else if !slices.Contains(off, kind) {
				off = append(off, kind)
			}
		}
	}
	if base.Refuse(c, problems...) {
		return
	}
	err := s.Queries.SavePilotRules(ctx, queries.SavePilotRulesParams{SurfacesOff: off, HighestMode: input.HighestMode, Memory: input.Memory,
		MemoryLimit: input.MemoryLimit, SessionsAtOnce: input.SessionsAtOnce, SubSessions: input.SubSessions, AdvisorAtOnce: input.AdvisorAtOnce,
		AnswerMinutes: input.AnswerMinutes, CollectorMinutes: input.CollectorMinutes, HelperTokens: input.HelperTokens, AnswerLookups: input.AnswerLookups,
		SubSessionLookups: input.SubSessionLookups, AnswerTokens: input.AnswerTokens, SubSessionMinutes: input.SubSessionMinutes, ProgressMinutes: input.ProgressMinutes,
		WaitingMessages: input.WaitingMessages, SessionGapHours: input.SessionGapHours, PostRetryMinutes: input.PostRetryMinutes,
		RestartResumeMinutes: input.RestartResumeMinutes, CreateCardHours: input.CreateCardHours, CardHours: input.CardHours,
		CardRefreshMinutes: input.CardRefreshMinutes, NearbyExchanges: input.NearbyExchanges, NearbyHours: input.NearbyHours})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}
