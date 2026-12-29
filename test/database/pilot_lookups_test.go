package database

import (
	"encoding/json"
	"strings"
	"testing"
)

// testPilotLookups reads one of the person's sessions from another when asked: search, then read, and what was read
// is kept as a reference message, so that the next read gives only what came after. Nobody else's sessions are found.
func testPilotLookups(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	chat := func(as string) string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(s.call(as, "POST", "/pilot/sessions", `{}`, 201)), &made); err != nil {
			t.Fatal(err)
		}
		return made.ID
	}
	results := func() string {
		t.Helper()
		all := sent()
		var request struct{ Messages []json.RawMessage }
		if err := json.Unmarshal([]byte(all[len(all)-1]), &request); err != nil {
			t.Fatal(err)
		}
		return string(request.Messages[len(request.Messages)-1])
	}
	earlier, others := chat("owner"), chat("member")
	script(scripted("end_turn", block{"text", "Noted: the deploy key rotates on Fridays.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+earlier+"/messages", `{"text":"Remember that the deploy key rotates on Fridays"}`, 200)
	script(scripted("end_turn", block{"text", "Fine.", ""}))
	s.call("member", "POST", "/pilot/sessions/"+others+"/messages", `{"text":"The deploy key of Jordan is secret"}`, 200)

	// A web chat reaches the person's sessions of every place, such as one in a chat service.
	s.exec(`WITH c AS (INSERT INTO pilot_sessions(person_id,surface,place_key,title) SELECT person_id,'elsewhere','E1/T1','Elsewhere' FROM pilot_sessions WHERE id=$1 RETURNING id)
		INSERT INTO pilot_messages(session_id,role,content,text) SELECT id,'user','[]','The deploy key moved to the vault' FROM c`, earlier)
	now := chat("owner")
	script(scripted("tool_use", block{"tool", "search_sessions", `{"query":"deploy key"}`}), scripted("end_turn", block{"text", "Found it.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+now+"/messages", `{"text":"When does the deploy key rotate?"}`, 200)
	s.check(results(), true, earlier, "rotates on Fridays", "You: Noted", "moved to the vault")
	s.check(results(), false, others, "Jordan")

	// Not every word needs to match, and those that match the most words come first.
	script(scripted("tool_use", block{"tool", "search_sessions", `{"query":"vault deploy key quantum"}`}), scripted("end_turn", block{"text", "Found it.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+now+"/messages", `{"text":"Where is the deploy key now?"}`, 200)
	if got := results(); !strings.Contains(got, "rotates on Fridays") || strings.Index(got, "moved to the vault") > strings.Index(got, "rotates on Fridays") {
		t.Fatalf("the best match should come first: %s", got)
	}

	read := block{"tool", "read_session", `{"session":"` + earlier + `"}`}
	script(scripted("tool_use", read), scripted("end_turn", block{"text", "Fridays.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+now+"/messages", `{"text":"Read it"}`, 200)
	s.check(results(), true, "part 1 of 1", "The person: Remember that the deploy key")
	if n := s.number("SELECT count(*) FROM pilot_messages WHERE session_id=$1 AND role='reference' AND refers_session_id=$2 AND refers_until_id>0", now, earlier); n != 1 {
		t.Fatalf("%d reference messages", n)
	}
	shown := s.call("owner", "GET", "/pilot/sessions/"+now, "", 200)
	s.check(shown, true, `"session":"`+earlier+`"`, "Read an earlier session")
	s.check(shown, false, `"role":"reference"`)

	// Read again, only what was said since comes.
	script(scripted("tool_use", read), scripted("end_turn", block{"text", "Same.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+now+"/messages", `{"text":"Anything new?"}`, 200)
	s.check(results(), true, "Nothing was said there since")
	script(scripted("end_turn", block{"text", "It also rotates after an incident.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+earlier+"/messages", `{"text":"And after an incident?"}`, 200)
	script(scripted("tool_use", read), scripted("end_turn", block{"text", "Also after incidents.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+now+"/messages", `{"text":"And now?"}`, 200)
	got := results()
	s.check(got, true, "from where you read it before", "after an incident")
	s.check(got, false, "The person: Remember that the deploy key")

	// Someone else's session is not there.
	script(scripted("tool_use", block{"tool", "read_session", `{"session":"` + others + `"}`}), scripted("end_turn", block{"text", "No.", ""}))
	s.call("owner", "POST", "/pilot/sessions/"+now+"/messages", `{"text":"Read Jordan's"}`, 200)
	if got := results(); !strings.Contains(got, "Not found") {
		t.Fatal(got)
	}
}
