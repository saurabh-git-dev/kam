package pilot

import (
	"context"
	"strings"
	"time"

	asked "kam/internal/contracts/assistant"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
)

// nearby is what the person said to Pilot a moment ago at the places near a session, in their other sessions of its
// surface, nearest first, so that an answer can read what "that" or "the work I asked here" points back at.
// One said in a private place is kept as private context.
func (s Service) nearby(ctx context.Context, session queries.AnsweringSessionRow, private *assistant.Privately) (string, error) {
	near := nearPlaces(session.PlaceKey)
	if len(near) == 0 {
		return "", nil
	}
	rules, err := s.Queries.PilotRules(ctx)
	if err != nil || rules.NearbyExchanges == 0 {
		return "", err
	}
	rows, err := s.Queries.NearbyExchanges(ctx, queries.NearbyExchangesParams{Near: near, Actor: session.PersonID, Surface: session.Surface,
		Current: session.ID, Hours: rules.NearbyHours, Max: rules.NearbyExchanges})
	if err != nil {
		return "", err
	}
	var exchanges []assistant.Exchange
	for _, row := range rows {
		if row.Asked != "" && row.Private {
			private.Read(row.Asked + "\n" + row.Said)
		}
		if row.Asked != "" {
			exchanges = append(exchanges, assistant.Exchange{At: row.CreatedAt.Time, Asked: row.Asked, Said: row.Said, Changed: row.Changed, Subs: row.Subs})
		}
	}
	return assistant.Nearby(exchanges, time.Now()), nil
}

// nearPlaces are the places near a place key, nearest first: the key, then each shorter path of it.
func nearPlaces(key string) []string {
	var near []string
	for key != "" {
		near = append(near, key)
		cut := strings.LastIndexByte(key, '/')
		if cut < 0 {
			break
		}
		key = key[:cut]
	}
	return near
}

// reachOf is how far a session of a surface looks into the person's other sessions, as its surface declares.
func reachOf(surface, placeKey string) assistant.Reach {
	declared, _ := asked.Lookup(surface)
	return assistant.Reach{Surface: surface, All: declared.SearchesAll, Near: nearPlaces(placeKey)}
}
