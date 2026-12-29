package database

import (
	"encoding/json"
	"regexp"
	"testing"
)

// testPilotMemories saves a memory when the person asks, gives the most recently used to the next answers, finds the
// rest with a search, and keeps to the switches and the team's limit. Nobody else's memories are found.
func testPilotMemories(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	last := func() string {
		t.Helper()
		all := sent()
		return all[len(all)-1]
	}
	chat := func(as string) string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(s.call(as, "POST", "/pilot/sessions", `{}`, 201)), &made); err != nil {
			t.Fatal(err)
		}
		return made.ID
	}
	ask := func(as, chat, text string) {
		t.Helper()
		s.call(as, "POST", "/pilot/sessions/"+chat+"/messages", `{"text":"`+text+`"}`, 200)
	}
	s.exec("DELETE FROM pilot_memories")
	s.call("member", "POST", "/pilot/memories", `{"text":"Jordan's private note"}`, 201)

	one := chat("owner")
	script(scripted("tool_use", block{"tool", "save_memory", `{"text":"Release notes are in British English","project":"TST"}`}),
		scripted("end_turn", block{"text", "Remembered: release notes are in British English.", ""}))
	ask("owner", one, "Remember that release notes are in British English")
	if n := s.number("SELECT count(*) FROM pilot_memories m JOIN projects p ON p.id=ANY(m.projects) WHERE p.key='TST' AND m.surface='chat' AND m.session_id=$1", one); n != 1 {
		t.Fatalf("%d memories saved", n)
	}

	// The next answer, in another chat, has it in its context; nobody else's.
	two := chat("owner")
	script(scripted("end_turn", block{"text", "British English.", ""}))
	ask("owner", two, "How do I write release notes?")
	s.check(last(), true, "Release notes are in British English", "about TST")
	s.check(last(), false, "Jordan")
	// The memories govern the answer: one that asks to confirm first keeps a change waiting, and one about form
	// decides it when the message names none.
	s.check(last(), true, "comes before every rule that lets you act at once", "decides the form when the message asks for none", "something you remember for them asks you to confirm first")
	script(scripted("tool_use", block{"tool", "search_memories", `{"query":"Jordan"}`}), scripted("end_turn", block{"text", "Nothing.", ""}))
	ask("owner", two, "What do you remember about Jordan?")
	s.check(last(), true, "Nothing you remember matches")

	// Forgetting goes by ID, the person's own only.
	id := regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f-]{27}`).FindString(last())
	theirs := s.number("SELECT count(*) FROM pilot_memories WHERE text LIKE 'Jordan%'")
	script(scripted("tool_use", block{"tool", "forget_memory", `{"id":"` + id + `"}`}), scripted("end_turn", block{"text", "Forgotten.", ""}))
	ask("owner", two, "Forget it")
	if s.number("SELECT count(*) FROM pilot_memories WHERE text LIKE 'Release%'") != 0 || s.number("SELECT count(*) FROM pilot_memories WHERE text LIKE 'Jordan%'") != theirs {
		t.Fatal("the wrong memory was forgotten")
	}

	// The team's switch takes the memories out of answers and refuses the tools; they stay.
	s.exec("UPDATE pilot_settings SET memory=false")
	script(scripted("tool_use", block{"tool", "save_memory", `{"text":"More"}`}), scripted("end_turn", block{"text", "No.", ""}))
	ask("member", chat("member"), "Remember more")
	s.check(last(), true, "Memory is turned off")
	s.check(last(), false, "Jordan's private note")
	s.exec("UPDATE pilot_settings SET memory=true")

	// Past the limit, the least recently used go.
	s.exec("UPDATE pilot_settings SET memory_limit=1")
	s.call("member", "POST", "/pilot/memories", `{"text":"Newer note"}`, 201)
	if n := s.number("SELECT count(*) FROM pilot_memories WHERE text LIKE 'Jordan%'"); n != 0 {
		t.Fatal("the limit kept the oldest")
	}
	s.exec("UPDATE pilot_settings SET memory_limit=200")
}
