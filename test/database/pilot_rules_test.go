package database

import (
	"encoding/json"
	"testing"
)

// testPilotRules saves the team's rules in parts: what is left out stays, the limits hold together, and a place that is
// turned off gets no answer.
func testPilotRules(t *testing.T, s suggestionTest) {
	var rules struct {
		Places []struct {
			Surface, Place string
			Off            bool
		}
		SubSessions, AdvisorAtOnce, MemoryLimit int
		HighestMode                             string
	}
	read := func() {
		t.Helper()
		if err := json.Unmarshal([]byte(s.call("owner", "GET", "/pilot/settings/rules", "", 200)), &rules); err != nil {
			t.Fatal(err)
		}
	}
	read()
	if rules.SubSessions != 5 || rules.AdvisorAtOnce != 3 || rules.HighestMode != "act" {
		t.Fatalf("the defaults: %+v", rules)
	}
	labels := map[string]int{}
	for _, one := range rules.Places {
		labels[one.Place]++
		if one.Surface == "sub" || one.Surface == "summary" {
			t.Fatalf("%s is not a place of its own", one.Surface)
		}
	}
	if labels["Pilot Chat"] != 1 || labels["Comments"] != 1 {
		t.Fatalf("the places: %+v", rules.Places)
	}
	s.call("member", "POST", "/pilot/settings/rules", `{"memoryLimit":50}`, 403)
	s.call("owner", "POST", "/pilot/settings/rules", `{"advisorAtOnce":21}`, 422)
	s.call("owner", "POST", "/pilot/settings/rules", `{"subSessions":2,"advisorAtOnce":1,"highestMode":"propose"}`, 204)
	s.call("owner", "POST", "/pilot/settings/rules", `{"memoryLimit":50}`, 204)
	read()
	if rules.SubSessions != 2 || rules.AdvisorAtOnce != 1 || rules.MemoryLimit != 50 || rules.HighestMode != "propose" {
		t.Fatalf("saved: %+v", rules)
	}
	s.call("owner", "POST", "/pilot/settings/rules", `{"setPlaces":true,"placesOff":["nowhere"]}`, 422)

	// Turning Pilot Chat off by one of its kinds turns the whole place off.
	s.call("owner", "POST", "/pilot/settings/rules", `{"setPlaces":true,"placesOff":["plan"]}`, 204)
	var made struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("member", "POST", "/pilot/sessions", `{}`, 201)), &made); err != nil {
		t.Fatal(err)
	}
	s.check(s.call("member", "POST", "/pilot/sessions/"+made.ID+"/messages", `{"text":"Hello"}`, 409), true, "turned Pilot off here")
	read()
	for _, one := range rules.Places {
		if one.Off != (one.Place == "Pilot Chat") {
			t.Fatalf("the places: %+v", rules.Places)
		}
	}
	s.call("owner", "POST", "/pilot/settings/rules", `{"setPlaces":true,"subSessions":5,"advisorAtOnce":3,"highestMode":"act","memoryLimit":200}`, 204)
	read()
	for _, one := range rules.Places {
		if one.Off {
			t.Fatalf("still off: %+v", one)
		}
	}
}
