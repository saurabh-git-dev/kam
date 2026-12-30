package database

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testHostBots: a code host that goes away retires its bot, and one that comes back gets a new bot. Settings lists each
// bot with what its description in code says, and an admin turns one off. A host's bot has rights only in a project
// that added it, while it is on.
func testHostBots(t *testing.T, db *pgxpool.Pool, handler http.Handler, people map[string]uuid.UUID) {
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	text := func(sql string, args ...any) (found string) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT coalesce(("+sql+")::text,'')", args...).Scan(&found); err != nil {
			t.Fatal(err)
		}
		return found
	}
	send := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		exec("UPDATE person_roles SET role='admin' WHERE person_id=$1", people["owner"])
		defer exec("UPDATE person_roles SET role='member' WHERE person_id=$1", people["owner"])
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://kam.example.test")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "owner"})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	listed := func() string {
		t.Helper()
		res := send("GET", "/api/settings/bots", "")
		if res.Code != 200 {
			t.Fatalf("bots: %d %s", res.Code, res.Body)
		}
		return res.Body.String()
	}
	retired := func(bot string) {
		t.Helper()
		if got := text("SELECT u.active::text||' '||(b.retired_at IS NOT NULL)::text FROM people u JOIN bots b ON b.person_id=u.id WHERE u.id=$1", bot); got != "false true" {
			t.Fatalf("bot %s after its host went: %s", bot, got)
		}
		if strings.Contains(listed(), bot) {
			t.Fatalf("retired bot %s is still listed", bot)
		}
	}
	connect := func(id string) string {
		t.Helper()
		exec("INSERT INTO code_hosts(id,kind,name,address,login,sealed_token,sealed_secret) VALUES ($1,'gitea','Bots','https://bots.example.test','kam','\\x','\\x')", id)
		return text("SELECT host_bot($1)", id)
	}

	// Pilot acts for whoever asks; a host's bot has its own role.
	if all := listed(); !strings.Contains(all, `"kind":"pilot","name":"Pilot"`) || !strings.Contains(all, `"mentionable":true,"access":"delegated","enabled":true`) {
		t.Fatalf("Pilot is not listed as a delegated bot: %s", all)
	}

	// A connected host: removed, its bot is retired; connected again, even under the same ID, it gets a new one.
	host := uuid.NewString()
	first := connect(host)
	exec("DELETE FROM code_hosts WHERE id=$1", host)
	retired(first)
	second := connect(host)
	if second == first || text("SELECT active FROM people WHERE id=$1", second) != "true" || !strings.Contains(listed(), second) {
		t.Fatalf("the host came back with bot %s, before %s", second, first)
	}
	if all := listed(); !strings.Contains(all, `"personId":"`+second+`","kind":"gitea"`) || !strings.Contains(all, `"mentionable":false,"access":"own"`) {
		t.Fatalf("the host's bot is not listed with its own role: %s", all)
	}

	// It may change items only in a project that added it, and only while it is on.
	project := text("SELECT id FROM projects ORDER BY key LIMIT 1")
	may := func() string { return text("SELECT project_can($1,$2,'items.write',false)", project, second) }
	if may() != "false" {
		t.Fatal("a bot may change items in a project that did not add it")
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'bot')", project, second)
	if may() != "true" {
		t.Fatal("the Bot role does not let a bot change items")
	}
	// In an archived project only what asks for archived projects too lets a bot or a person change something.
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member') ON CONFLICT (project_id,person_id) DO UPDATE SET role='member'", project, people["owner"])
	exec("UPDATE projects SET archived_at=now() WHERE id=$1", project)
	for _, who := range []string{second, people["owner"].String()} {
		got := text("SELECT project_can($1,$2,'items.write',false)||' '||project_can($1,$2,'items.write',true)||' '||project_can($1,$2,'project.read',false)", project, who)
		if got != "false true true" {
			t.Fatalf("in an archived project, %s may: %s", who, got)
		}
	}
	exec("UPDATE projects SET archived_at=NULL WHERE id=$1", project)
	id := text("SELECT id FROM bots WHERE person_id=$1", second)
	if res := send("POST", "/api/settings/bots/"+id, `{"enabled":false}`); res.Code != 204 {
		t.Fatalf("turn a bot off: %d %s", res.Code, res.Body)
	}
	if may() != "false" || !strings.Contains(listed(), `"access":"own","enabled":false`) {
		t.Fatal("a bot that is off still acts")
	}
	if res := send("POST", "/api/settings/bots/"+uuid.NewString(), `{"enabled":true}`); res.Code != 404 {
		t.Fatalf("an unknown bot: %d", res.Code)
	}
	exec("DELETE FROM project_members WHERE person_id=$1", second)
	exec("DELETE FROM code_hosts WHERE id=$1", host)
	retired(second)

	app := text("SELECT id FROM code_hosts WHERE app AND kind='github'")
	before := text("SELECT host_bot($1)", app)
	site := text("SELECT installation_id FROM code_host_apps WHERE kind='github'")
	exec("DELETE FROM code_host_apps WHERE kind='github'")
	retired(before)
	exec("INSERT INTO code_host_apps(kind,name,installation_id,address) VALUES ('github','GitHub',$1::bigint,'https://github.com')", site)
	if after := text("SELECT host_bot($1)", app); after == before || !strings.Contains(listed(), after) {
		t.Fatalf("GitHub came back with bot %s, before %s", after, before)
	}
}
