package database

import (
	"encoding/json"
	"testing"
)

// The registry of AI models: only who manages AI reaches it, a provider's defaults fill it once, and a model without a
// price cannot be on.
func testAIRegistry(t *testing.T, s suggestionTest) {
	const registry = "/integrations/ai/registry"
	s.call("member", "GET", registry+"/claude", "", 403)
	s.call("member", "POST", registry+"/claude/defaults", "", 403)
	s.call("owner", "GET", registry+"/nobody", "", 404)

	s.call("owner", "POST", registry+"/claude/defaults", "", 200)
	s.check(s.call("owner", "POST", registry+"/claude/defaults", "", 200), true, `"added":0`)
	list := s.call("owner", "GET", registry+"/claude", "", 200)
	s.check(list, true, `"model":"claude-opus-5-5"`, `"origin":"default"`, `"enabled":true`, `"minPromptTokens":100000`)
	s.check(s.call("owner", "GET", registry+"/openai", "", 200), false, `claude-opus-5-5`)

	s.call("owner", "POST", registry+"/claude", `{"model":"has space"}`, 422)
	s.check(s.call("owner", "POST", registry+"/claude", `{"model":"fixture-model","enabled":true}`, 422), true, "Set the input and output price first.")
	s.call("owner", "POST", registry+"/claude", `{"model":"claude-opus-5-5","inputPrice":1,"outputPrice":2}`, 409)
	var added struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("owner", "POST", registry+"/claude", `{"model":"fixture-model","name":"Fixture","inputPrice":1,"outputPrice":2,"enabled":true,"effortLevels":[]}`, 201)), &added); err != nil || added.ID == "" {
		t.Fatal("no id of the added model", err)
	}
	one := registry + "/claude/models/" + added.ID
	s.call("member", "POST", one, `{"name":"Theirs"}`, 403)
	s.call("owner", "POST", registry+"/openai/models/"+added.ID, `{"name":"Wrong provider"}`, 404)
	s.check(s.call("owner", "POST", one, `{"name":"Fixture","inputPrice":1,"enabled":true}`, 422), true, "Set the input and output price first.")
	// Taking a price away turns the model off in the same save.
	s.call("owner", "POST", one, `{"name":"Fixture two","inputPrice":1}`, 204)
	var name, origin string
	var enabled bool
	var levels *string
	if err := s.db.QueryRow(t.Context(), "SELECT name,origin,enabled,effort_levels::text FROM ai_models WHERE id=$1", added.ID).Scan(&name, &origin, &enabled, &levels); err != nil {
		t.Fatal(err)
	}
	if name != "Fixture two" || origin != "manual" || enabled || levels != nil {
		t.Fatalf("the changed model is %q %q on=%v levels=%v", name, origin, enabled, levels)
	}
	if _, err := s.db.Exec(t.Context(), "UPDATE ai_models SET enabled=true WHERE id=$1", added.ID); err == nil {
		t.Fatal("the database turned on a model without an output price")
	}
	s.call("owner", "POST", one+"/remove", "", 204)
	s.call("owner", "POST", one+"/remove", "", 404)
	// A default that was removed comes back only when the defaults are loaded again.
	var opus string
	if err := s.db.QueryRow(t.Context(), "DELETE FROM ai_models WHERE provider='claude' AND model='claude-opus-5-5' RETURNING id::text").Scan(&opus); err != nil {
		t.Fatal(err)
	}
	s.check(s.call("owner", "POST", registry+"/claude/defaults", "", 200), true, `"added":1`)
}
