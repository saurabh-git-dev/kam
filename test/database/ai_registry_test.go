package database

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"kam/test/fakes"
)

// The registry of AI models: only who manages AI reaches it, a provider's defaults fill it once, and a model without a
// price cannot be on.
func testAIRegistry(t *testing.T, s suggestionTest) {
	const registry = "/integrations/ai/registry"
	s.call("member", "GET", registry+"/anthropic", "", 403)
	s.call("member", "POST", registry+"/anthropic/defaults", "", 403)
	s.call("owner", "GET", registry+"/nobody", "", 404)

	s.call("owner", "POST", registry+"/anthropic/defaults", "", 200)
	s.check(s.call("owner", "POST", registry+"/anthropic/defaults", "", 200), true, `"added":0`)
	list := s.call("owner", "GET", registry+"/anthropic", "", 200)
	s.check(list, true, `"model":"claude-opus-5-5"`, `"origin":"default"`, `"enabled":true`, `"minPromptTokens":100000`)
	s.check(s.call("owner", "GET", registry+"/openai", "", 200), false, `claude-opus-5-5`)

	s.call("owner", "POST", registry+"/anthropic", `{"model":"has space"}`, 422)
	s.check(s.call("owner", "POST", registry+"/anthropic", `{"model":"fixture-model","enabled":true}`, 422), true, "Set the input and output price first.")
	s.call("owner", "POST", registry+"/anthropic", `{"model":"claude-opus-5-5","inputPrice":1,"outputPrice":2}`, 409)
	var added struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("owner", "POST", registry+"/anthropic", `{"model":"fixture-model","name":"Fixture","inputPrice":1,"outputPrice":2,"enabled":true,"effortLevels":[]}`, 201)), &added); err != nil || added.ID == "" {
		t.Fatal("no id of the added model", err)
	}
	one := registry + "/anthropic/models/" + added.ID
	// What a model reads is not known until it is set, and every entry is kept as it was given.
	s.check(list, true, `"reads":[{"types":["image/png","image/jpeg","image/gif","image/webp"],"maxSize":7500000},{"types":["application/pdf"],"maxPages":600}]`)
	s.check(s.call("owner", "GET", registry+"/anthropic", "", 200), true, `"reads":null`)
	for _, wrong := range []string{`{"types":[]}`, `{"types":["png"]}`, `{"types":["image/png"],"maxSize":-1}`} {
		s.check(s.call("owner", "POST", one, `{"name":"Fixture","reads":[`+wrong+`]}`, 422), true, `"pointer":"#/reads/0"`)
	}
	many := `{"types":["image/png"` + strings.Repeat(`,"image/png"`, 20) + `]}`
	s.check(s.call("owner", "POST", one, `{"name":"Fixture","reads":[`+many+`]}`, 422), true, `"pointer":"#/reads/0/types"`)
	const office = `"reads":[{"types":["application/vnd.openxmlformats-officedocument.wordprocessingml.document"],"maxSize":5}]`
	s.call("owner", "POST", one, `{"name":"Fixture",`+office+`}`, 204)
	s.check(s.call("owner", "GET", registry+"/anthropic", "", 200), true, office)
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
	if err := s.db.QueryRow(t.Context(), "DELETE FROM ai_models WHERE provider='anthropic' AND model='claude-opus-5-5' RETURNING id::text").Scan(&opus); err != nil {
		t.Fatal(err)
	}
	s.check(s.call("owner", "POST", registry+"/anthropic/defaults", "", 200), true, `"added":1`)
	testAIAccounts(t, s, registry)
}

// Accounts: several keys for one provider, each checked with the provider before it is saved, with the models it may
// use taken from that provider's registry.
func testAIAccounts(t *testing.T, s suggestionTest, registry string) {
	const accounts, good = "/integrations/ai/accounts", "sk-ant-fixture-key-for-tests-1234"
	old := s.server.AIHTTP.Transport
	defer func() { s.server.AIHTTP.Transport = old }()
	s.server.AIHTTP.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		status, body := 200, `{"id":"claude-opus-5-5","type":"model","data":[{"id":"fixture-model"}]}`
		if key := req.Header.Get("X-Api-Key") + strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer "); !strings.HasSuffix(key, "1234") && !strings.HasSuffix(key, "5678") {
			status, body = 401, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	id := func(body string) string {
		t.Helper()
		var got struct{ ID string }
		if err := json.Unmarshal([]byte(body), &got); err != nil || got.ID == "" {
			t.Fatal("no id in", body)
		}
		return got.ID
	}
	var claudeModel, openaiModel string
	s.call("owner", "POST", registry+"/openai/defaults", "", 200)
	if err := s.db.QueryRow(t.Context(), "SELECT (SELECT id::text FROM ai_models WHERE provider='anthropic' ORDER BY model LIMIT 1),(SELECT id::text FROM ai_models WHERE provider='openai' ORDER BY model LIMIT 1)").Scan(&claudeModel, &openaiModel); err != nil {
		t.Fatal(err)
	}

	s.call("member", "GET", accounts+"/anthropic", "", 403)
	s.call("member", "POST", accounts+"/anthropic", `{"name":"Theirs","key":"`+good+`"}`, 403)
	s.call("owner", "GET", accounts+"/nobody", "", 404)
	s.call("owner", "POST", accounts+"/anthropic", `{"name":"No key"}`, 422)
	s.check(s.call("owner", "POST", accounts+"/anthropic", `{"name":"Wrong","key":"sk-ant-wrong-key-for-tests-0000"}`, 422), true, "rejected this API key")
	s.check(s.call("owner", "POST", accounts+"/anthropic", `{"name":"Other","key":"`+good+`","models":["`+openaiModel+`"]}`, 409), true, "Choose models of this provider.")
	first := id(s.call("owner", "POST", accounts+"/anthropic", `{"name":"  Team   one ","key":"`+good+`","allModels":true,"enabled":true}`, 201))
	s.call("owner", "POST", accounts+"/anthropic", `{"name":"Team one","key":"`+good+`"}`, 409)
	second := id(s.call("owner", "POST", accounts+"/anthropic", `{"name":"Team two","key":"sk-ant-fixture-key-for-tests-5678","models":["`+claudeModel+`"],"enabled":true}`, 201))
	list := s.call("owner", "GET", accounts+"/anthropic", "", 200)
	s.check(list, true, `"name":"Team one"`, `"keyHint":"1234"`, `"keyHint":"5678"`, `"models":["`+claudeModel+`"]`)
	s.check(list, false, good, "sealed")
	if strings.Index(list, "Team one") > strings.Index(list, "Team two") {
		t.Fatal("the accounts are not in the order they were added:", list)
	}
	s.call("owner", "POST", accounts+"/anthropic/order", `{"accounts":["`+second+`","`+first+`"]}`, 204)
	if list = s.call("owner", "GET", accounts+"/anthropic", "", 200); strings.Index(list, "Team one") < strings.Index(list, "Team two") {
		t.Fatal("the order was not saved:", list)
	}
	s.call("owner", "GET", accounts+"/openai", "", 200)
	s.call("owner", "POST", accounts+"/openai/"+first, `{"name":"Not here"}`, 404)

	// Without a key the saved one stays; a failure goes with a new key and with a check that passes.
	s.call("owner", "POST", accounts+"/anthropic/"+first, `{"name":"Team one","allModels":true}`, 204)
	if _, err := s.db.Exec(t.Context(), "UPDATE ai_accounts SET failure='balance',failed_at=now() WHERE id=$1", first); err != nil {
		t.Fatal(err)
	}
	s.call("member", "POST", accounts+"/anthropic/"+first+"/check", "", 403)
	s.call("owner", "POST", accounts+"/anthropic/"+first+"/check", "", 204)
	var failure, hint string
	var enabled bool
	if err := s.db.QueryRow(t.Context(), "SELECT failure,key_hint,enabled FROM ai_accounts WHERE id=$1", first).Scan(&failure, &hint, &enabled); err != nil {
		t.Fatal(err)
	}
	if failure != "" || hint != "1234" || enabled {
		t.Fatalf("after the check the account has failure %q, hint %q, on=%v", failure, hint, enabled)
	}
	testTaskModels(t, s, first, second, claudeModel)
	// A removed model leaves the accounts that could use it.
	if _, err := s.db.Exec(t.Context(), "DELETE FROM ai_models WHERE id=$1", claudeModel); err != nil {
		t.Fatal(err)
	}
	s.check(s.call("owner", "GET", accounts+"/anthropic", "", 200), false, claudeModel)
	s.call("owner", "POST", accounts+"/anthropic/"+second+"/remove", "", 204)
	s.call("owner", "POST", accounts+"/anthropic/"+second+"/remove", "", 404)
	s.call("owner", "POST", accounts+"/anthropic/"+first+"/remove", "", 204)
}

// Pilot's models per task: only models that can answer now, a chat takes one, and an account that is off takes its
// models out of what can be chosen.
func testTaskModels(t *testing.T, s suggestionTest, first, second, limited string) {
	const tasks, accounts = "/pilot/settings/task-models", "/integrations/ai/accounts/anthropic/"
	s.call("member", "GET", tasks, "", 403)
	s.call("member", "POST", tasks+"/chat", `{"models":[]}`, 403)
	s.call("owner", "POST", tasks+"/nothing", `{"models":[]}`, 404)
	// Only the second account is on, and it may use one model. A task nobody set a model for has none.
	for _, task := range []string{"chat", "main", "collector", "advisor"} {
		s.call("owner", "POST", tasks+"/"+task, `{"models":[]}`, 204)
	}
	shown := s.call("owner", "GET", tasks, "", 200)
	s.check(shown, true, `"task":"chat","models":[],"uses":[]`, `"task":"main"`, `"available":[{"id":"`+limited+`"`)
	var other string
	if err := s.db.QueryRow(t.Context(), "SELECT id::text FROM ai_models WHERE provider='anthropic' AND id<>$1 AND enabled ORDER BY model LIMIT 1", limited).Scan(&other); err != nil {
		t.Fatal(err)
	}
	s.check(shown, false, other)
	s.check(s.call("owner", "POST", tasks+"/advisor", `{"models":[{"model":"`+other+`"}]}`, 422), true, "turned on and that an account may use")
	s.call("owner", "POST", accounts+first, `{"name":"Team one","allModels":true,"enabled":true}`, 204)
	s.check(s.call("owner", "POST", tasks+"/chat", `{"models":[{"model":"`+other+`"},{"model":"`+limited+`"}]}`, 422), true, "A chat starts with one model.")
	s.check(s.call("owner", "POST", tasks+"/advisor", `{"models":[{"model":"`+other+`"},{"model":"`+other+`"}]}`, 422), true, "Choose each model once.")
	s.call("owner", "POST", tasks+"/advisor", `{"models":[{"model":"`+other+`","effort":"nothing"}]}`, 422)
	s.call("owner", "POST", tasks+"/advisor", `{"models":[{"model":"`+limited+`","effort":"low"},{"model":"`+other+`"}]}`, 204)
	s.call("owner", "POST", tasks+"/advisor", `{"models":[{"model":"`+other+`"},{"model":"`+limited+`","effort":"low"}]}`, 204)
	s.check(s.call("owner", "GET", tasks, "", 200), true,
		`"task":"advisor","models":[{"model":"`+other+`","effort":"","available":true},{"model":"`+limited+`","effort":"low","available":true}]`)
	// With the first account off again, the model only it could use stays set but is not used.
	s.call("owner", "POST", accounts+first, `{"name":"Team one","allModels":true}`, 204)
	s.check(s.call("owner", "GET", tasks, "", 200), true,
		`{"model":"`+other+`","effort":"","available":false}`, `"uses":[{"model":"`+limited+`","effort":"low"}]`)
	s.call("owner", "POST", tasks+"/advisor", `{"models":[]}`, 204)
}
