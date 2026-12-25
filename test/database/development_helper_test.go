package database

import (
	"encoding/json"
	"testing"

	"kam/internal/core/codehosts"
)

// development is what an item's development answer says of the hosts of one kind, together: their links, hidden
// links and activity, with the status of the first of them.
type development struct {
	Status     string
	Unverified bool
	Links      []codehosts.DevelopmentLink
	Hidden     []codehosts.HiddenLink
	Activity   []codehosts.DevelopmentEvent
	Hosts      []codehosts.CodeHostView
}

func developmentAt(t *testing.T, body []byte, kind string) development {
	t.Helper()
	var answer codehosts.ItemDevelopmentAnswer
	if err := json.Unmarshal(body, &answer); err != nil {
		t.Fatalf("development %s: %v", body, err)
	}
	found := development{Links: []codehosts.DevelopmentLink{}, Hidden: []codehosts.HiddenLink{}, Activity: []codehosts.DevelopmentEvent{}}
	for _, host := range answer.Hosts {
		if host.Kind != kind {
			continue
		}
		if len(found.Hosts) == 0 {
			found.Status, found.Unverified = host.Status, host.Unverified
		}
		found.Hosts = append(found.Hosts, host)
		found.Links = append(found.Links, host.Links...)
		found.Hidden = append(found.Hidden, host.Hidden...)
	}
	for _, event := range answer.Activity {
		if event.HostKind == kind {
			found.Activity = append(found.Activity, event)
		}
	}
	return found
}
