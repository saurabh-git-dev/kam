package pilot

import (
	"context"
	"strings"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
)

// nearby is what the person said to Pilot a moment ago at the places near a session, in their other sessions of its
// surface, nearest first, so that an answer can read what "that" or "the work I asked here" points back at.
// One said in a private place is kept as private context.
func (s Service) nearby(ctx context.Context, session queries.AnsweringSessionRow, private *engine.Privately) (string, error) {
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
	var exchanges []engine.Exchange
	for _, row := range rows {
		if row.Asked != "" && row.Private {
			private.Read(row.Asked + "\n" + row.Said)
		}
		if row.Asked != "" {
			exchanges = append(exchanges, engine.Exchange{At: row.CreatedAt.Time, Asked: row.Asked, Said: row.Said, Changed: row.Changed, Subs: row.Subs})
		}
	}
	return engine.Nearby(exchanges, time.Now()), nil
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

// askedIn is the channel of a chat service that a session's question was asked in, and for a sub session the one its
// parent's was. A surface of a chat service has the kind of its provider, and its place key starts with the channel.
func (s Service) askedIn(ctx context.Context, session queries.AnsweringSessionRow) (engine.AskedIn, error) {
	if session.ParentID.Valid {
		parent, err := s.Queries.AnsweringSession(ctx, session.ParentID.Bytes)
		if err != nil {
			return engine.AskedIn{}, err
		}
		session = parent
	}
	channel, _, _ := strings.Cut(session.PlaceKey, "/")
	return engine.AskedIn{Source: session.Surface, Channel: channel}, nil
}

// reachOf is how far a session of a surface looks into the person's other sessions, as its surface declares.
func reachOf(surface, placeKey string) engine.Reach {
	declared, _ := pilotpoint.Lookup(surface)
	return engine.Reach{Surface: surface, All: declared.SearchesAll, Near: nearPlaces(placeKey)}
}
