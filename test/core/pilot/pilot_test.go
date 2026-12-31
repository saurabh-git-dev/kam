//go:build e2e

// Package pilot tests Pilot over HTTP: who may manage the AI providers, that a provider kind kam doesn't know is
// refused, that chats belong to their owner alone, and that kam asks a model only when someone asks (design D14).
// No real provider is ever reached: main_test.go routes every outside call into a wall that refuses it.
package pilot

import (
	"context"
	"slices"
	"strings"
	"testing"

	"kam/internal/core/app"
	"kam/test/harness"
)

const (
	ai       = "/api/v1/pilot/settings"
	accounts = "/api/v1/integrations/ai/accounts"
	registry = "/api/v1/integrations/ai/registry"
	chats    = "/api/v1/pilot/sessions"
	project  = "/api/v1/projects/" + harness.Project
)

const fakeKey = "sk-ant-e2e-not-a-real-key-0000"

// kinds lists the accounts of Anthropic as provider:key hint, with the id of the first.
func kinds(t *testing.T, c *harness.Client) (out []string, first string) {
	t.Helper()
	var page struct {
		Items []struct {
			ID       string `json:"id"`
			Provider string `json:"provider"`
			KeyHint  string `json:"keyHint"`
		} `json:"items"`
	}
	c.Get(t, accounts+"/anthropic").Want(200).JSON(&page)
	for _, one := range page.Items {
		out = append(out, one.Provider+":"+one.KeyHint)
	}
	if len(page.Items) > 0 {
		first = page.Items[0].ID
	}
	return out, first
}

func TestProviders(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	anyone := env.NewClient("anyone")
	account := func(key string) map[string]any {
		return map[string]any{"name": "Default", "key": key, "allModels": true, "enabled": true}
	}

	t.Run("an admin reads the AI settings and the accounts, which start empty", func(t *testing.T) {
		people.Admin.Get(t, ai).Want(200)
		if got, _ := kinds(t, people.Admin); len(got) != 0 {
			t.Errorf("accounts before any was added: %v", got)
		}
	})

	t.Run("only someone with pilot.manage reads or changes them", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			c.Get(t, ai).Want(403)
			c.Get(t, accounts+"/anthropic").Want(403)
			c.Get(t, registry+"/anthropic").Want(403)
			c.Get(t, ai+"/task-models").Want(403)
			c.Post(t, accounts+"/anthropic", account(fakeKey)).Want(403)
			c.Post(t, ai, map[string]any{"enabled": true}).Want(403)
		}
		anyone.Get(t, accounts+"/anthropic").Want(401)
		anyone.Post(t, accounts+"/anthropic", account(fakeKey)).Want(401)
	})

	// The plan relies on the Go registry refusing kinds it doesn't know; the API must say so before reading anything.
	t.Run("a provider kind kam doesn't know is refused", func(t *testing.T) {
		_, mark := outside.Since(0)
		for _, kind := range []string{"mistral", "Anthropic", "anthropic%20", "claude", "openrouter"} {
			people.Admin.Post(t, accounts+"/"+kind, account(fakeKey)).Want(404)
			people.Admin.Get(t, accounts+"/"+kind).Want(404)
			people.Admin.Post(t, registry+"/"+kind+"/defaults", nil).Want(404)
		}
		if hosts, _ := outside.Since(mark); len(hosts) > 0 {
			t.Errorf("an unknown kind still reached out to %v", hosts)
		}
	})

	t.Run("an account without a key, or with a key that has spaces, is refused before anyone is asked", func(t *testing.T) {
		_, mark := outside.Since(0)
		people.Admin.Post(t, accounts+"/anthropic", map[string]any{"name": "Default", "enabled": false}).Want(400, 422)
		people.Admin.Post(t, accounts+"/anthropic", account("sk ant with spaces in it 000")).Want(400, 422)
		if hosts, _ := outside.Since(mark); len(hosts) > 0 {
			t.Errorf("a refused account still reached out to %v", hosts)
		}
	})

	t.Run("a key that can't be checked is a clean 502 and isn't saved", func(t *testing.T) {
		_, mark := outside.Since(0)
		people.Admin.Post(t, accounts+"/anthropic", account(fakeKey)).Want(502)
		if hosts, _ := outside.Since(mark); !slices.ContainsFunc(hosts, func(h string) bool { return strings.HasPrefix(h, "api.anthropic.com") }) {
			t.Errorf("the check went to %v, not to Anthropic (through the wall)", hosts)
		}
		if got, _ := kinds(t, people.Admin); len(got) != 0 {
			t.Errorf("an unchecked key was saved: %v", got)
		}
	})

	t.Run("AI can't be turned on without an account", func(t *testing.T) {
		people.Admin.Post(t, ai, map[string]any{"enabled": true, "personDailyAllowance": 2, "teamMonthlyAllowance": 50}).Want(409)
	})

	t.Run("a saved account is listed by the last four characters of its key, and an admin removes it", func(t *testing.T) {
		saveProvider(t, env, false)
		got, id := kinds(t, people.Admin)
		if !slices.Equal(got, []string{"anthropic:" + fakeKey[len(fakeKey)-4:]}) {
			t.Fatalf("accounts: %v", got)
		}
		if strings.Contains(string(people.Admin.Get(t, accounts+"/anthropic").Body), fakeKey) {
			t.Error("the list shows the whole key")
		}
		people.Admin.Post(t, accounts+"/anthropic/"+id+"/remove", nil).Want(204)
		if got, _ := kinds(t, people.Admin); len(got) != 0 {
			t.Errorf("still listed after removing: %v", got)
		}
		people.Admin.Post(t, accounts+"/anthropic/"+id+"/remove", nil).Want(404)
	})
}

// saveProvider stores a Claude provider with a fake key, as the settings page would after a successful check. The
// check needs Anthropic, which these tests never reach, so this is set up in the database with the server's own key.
func saveProvider(t *testing.T, env *harness.Env, enabled bool) {
	t.Helper()
	cipher, err := app.NewSecretKey(env.Settings.SecretKey)
	if err != nil {
		t.Fatal(err)
	}
	// The model Pilot starts with is in the registry and priced, as after kam's first start.
	if _, err := env.DB.Exec(context.Background(), `WITH model AS (INSERT INTO ai_models(provider,model,name,input_price,output_price,enabled,origin)
 VALUES('anthropic','claude-opus-5-5','Claude Opus 5.5',5,25,true,'default') ON CONFLICT (provider,model) DO NOTHING)
INSERT INTO ai_accounts(provider,name,sealed_key,key_hint,enabled,"position") VALUES('anthropic','Default',$1,$2,$3,1)
ON CONFLICT (provider,name) DO UPDATE SET enabled=excluded.enabled`,
		cipher.Seal(nil, nil, []byte(fakeKey), []byte("anthropic-key:"+app.SealScope)), fakeKey[len(fakeKey)-4:], enabled); err != nil {
		t.Fatal(err)
	}
	// Every task asks Claude Opus 5.5.
	if _, err := env.DB.Exec(context.Background(), `INSERT INTO pilot_task_models(task,model_id,effort,rank)
SELECT t.task,m.id,t.effort,1 FROM ai_models m,(VALUES ('chat','medium'),('summary','low'),('main','medium')) AS t(task,effort)
WHERE m.provider='anthropic' AND m.model='claude-opus-5-5' ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
}

func TestChats(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	anyone := env.NewClient("anyone")

	listed := func(t *testing.T, c *harness.Client) map[string]string {
		t.Helper()
		var page struct {
			Items []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"items"`
		}
		c.Get(t, chats).Want(200).JSON(&page)
		out := map[string]string{}
		for _, one := range page.Items {
			out[one.ID] = one.Title
		}
		return out
	}

	var chat struct {
		ID string `json:"id"`
	}
	t.Run("a member starts a chat about their project without any model", func(t *testing.T) {
		people.Member.Post(t, chats, map[string]any{"projects": []string{harness.Project}}).Want(201).JSON(&chat)
		if chat.ID == "" {
			t.Fatal("no id")
		}
		var shown struct {
			Projects []string `json:"projects"`
			Messages []any    `json:"messages"`
		}
		people.Member.Get(t, chats+"/"+chat.ID).Want(200).JSON(&shown)
		if !slices.Equal(shown.Projects, []string{harness.Project}) || len(shown.Messages) != 0 {
			t.Errorf("the new chat: %+v", shown)
		}
		// The list shows chats once they have a title, which the first answer or a rename gives them.
		if _, ok := listed(t, people.Member)[chat.ID]; ok {
			t.Error("an untitled chat is listed")
		}
	})
	if chat.ID == "" {
		t.FailNow()
	}
	path := chats + "/" + chat.ID

	t.Run("its owner renames it, and then it is listed", func(t *testing.T) {
		people.Member.Post(t, path, map[string]any{"title": "  Release   plan "}).Want(204)
		if got := listed(t, people.Member)[chat.ID]; got != "Release plan" {
			t.Errorf("title %q", got)
		}
		people.Member.Post(t, path, map[string]any{"title": strings.Repeat("x", 121)}).Want(400, 422)
	})

	// A chat is private to its owner: to anyone else, Root included, it does not exist.
	t.Run("nobody else reads, lists, renames or removes it", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Owner, people.Admin, people.Viewer, people.Outsider} {
			c.Get(t, path).Want(404)
			c.Post(t, path, map[string]any{"title": "Taken"}).Want(404)
			c.Post(t, path+"/remove", nil).Want(404)
			if _, ok := listed(t, c)[chat.ID]; ok {
				t.Errorf("%s lists the member's chat", c.Name)
			}
		}
		anyone.Get(t, chats).Want(401)
		anyone.Get(t, path).Want(401)
		if got := listed(t, people.Member)[chat.ID]; got != "Release plan" {
			t.Errorf("after the others tried, the title is %q", got)
		}
	})

	t.Run("someone outside the project can't start a chat that reads it", func(t *testing.T) {
		people.Outsider.Post(t, chats, map[string]any{"projects": []string{harness.Project}}).Want(404)
		people.Member.Post(t, chats, map[string]any{"projects": []string{"NOPE"}}).Want(404)
		people.Member.Post(t, chats, map[string]any{"start": "cause"}).Want(400, 422) // A search for a cause needs an item.
	})

	t.Run("its owner removes it, and then it is gone", func(t *testing.T) {
		people.Member.Post(t, path+"/remove", nil).Want(204)
		people.Member.Get(t, path).Want(404)
		people.Member.Post(t, path+"/remove", nil).Want(404)
		if _, ok := listed(t, people.Member)[chat.ID]; ok {
			t.Error("still listed")
		}
	})

	t.Run("a chat id that isn't one is not found", func(t *testing.T) {
		people.Member.Get(t, chats+"/not-a-uuid").Want(404)
		people.Member.Post(t, chats+"/not-a-uuid/remove", nil).Want(404)
	})
}

// TestOnlyWhenAsked turns AI fully on with a provider whose every call hits the wall, then opens what people open.
// Nothing may reach a model until someone presses a button that asks.
func TestOnlyWhenAsked(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	saveProvider(t, env, true)
	people.Admin.Post(t, ai, map[string]any{"enabled": true, "personDailyAllowance": 100, "teamMonthlyAllowance": 1000}).Want(204)
	people.Admin.Post(t, project+"/pilot", map[string]any{"mode": "read"}).Want(204)

	var status struct {
		Enabled bool `json:"enabled"`
	}
	people.Member.Get(t, "/api/v1/pilot").Want(200).JSON(&status)
	if !status.Enabled {
		t.Fatal("AI is not on for the member, so this proves nothing")
	}

	var board struct {
		States []struct {
			ID string `json:"id"`
		} `json:"states"`
	}
	people.Member.Get(t, project+"/board").Want(200).JSON(&board)
	if len(board.States) == 0 {
		t.Fatal("the board has no states")
	}
	var item struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, project+"/items", map[string]any{"title": "Summarize me, but only when asked", "stateId": board.States[0].ID}).Want(201).JSON(&item)
	var chat struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, chats, map[string]any{}).Want(201).JSON(&chat)

	t.Run("opening the board, an item, its summary, a chat and the AI status asks no model", func(t *testing.T) {
		_, mark := outside.Since(0)
		for _, path := range []string{project + "/board", project + "/items/" + item.ID, project + "/items/" + item.ID + "/summary",
			project + "/summary", "/api/v1/pilot/session-filters", "/api/v1/pilot/session-status", "/api/v1/pilot", chats, chats + "/" + chat.ID, "/api/v1/projects", project + "/changes"} {
			people.Member.Get(t, path).Want(200)
		}
		people.Admin.Get(t, ai).Want(200)
		for _, path := range []string{accounts + "/anthropic", registry + "/anthropic", ai + "/task-models"} {
			people.Admin.Get(t, path).Want(200)
		}
		if hosts, _ := outside.Since(mark); len(hosts) > 0 {
			t.Errorf("opening pages reached out to %v", hosts)
		}
	})

	// The wall proves the quiet above means something: an explicit ask does reach for the provider.
	t.Run("pressing Summarize asks the model, and a provider that can't be reached is a clean 502", func(t *testing.T) {
		_, mark := outside.Since(0)
		people.Member.Post(t, project+"/summary", map[string]any{}).Want(502)
		if hosts, _ := outside.Since(mark); !slices.ContainsFunc(hosts, func(h string) bool { return strings.HasPrefix(h, "api.anthropic.com") }) {
			t.Errorf("Summarize went to %v, not to Anthropic", hosts)
		}
	})

	t.Run("someone outside the project can't ask for its summary", func(t *testing.T) {
		_, mark := outside.Since(0)
		people.Outsider.Post(t, project+"/summary", map[string]any{}).Want(404)
		if hosts, _ := outside.Since(mark); len(hosts) > 0 {
			t.Errorf("a refused summary reached out to %v", hosts)
		}
	})
}
