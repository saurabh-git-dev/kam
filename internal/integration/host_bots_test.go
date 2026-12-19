package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testHostBots: a code host that goes away retires its bot, and one that comes back gets a new bot.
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
	listed := func() string {
		t.Helper()
		exec("UPDATE members SET role='admin' WHERE person_id=$1", people["owner"])
		defer exec("UPDATE members SET role='member' WHERE person_id=$1", people["owner"])
		req := httptest.NewRequest("GET", "/api/v1/integrations/host-bots", nil)
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "owner"})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 200 {
			t.Fatalf("host bots: %d %s", res.Code, res.Body)
		}
		return res.Body.String()
	}
	retired := func(bot string) {
		t.Helper()
		if got := text("SELECT u.active::text||' '||(b.retired_at IS NOT NULL)::text FROM people u JOIN code_host_bots b ON b.person_id=u.id WHERE u.id=$1", bot); got != "false true" {
			t.Fatalf("bot %s after its host went: %s", bot, got)
		}
		if strings.Contains(listed(), bot) {
			t.Fatalf("retired bot %s is still listed", bot)
		}
	}
	connect := func(id string) string {
		t.Helper()
		exec("INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret) VALUES ($1,'gitea','Bots','https://bots.example.test','kam','\\x','\\x')", id)
		return text("SELECT host_bot($1)", id)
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
	exec("DELETE FROM code_hosts WHERE id=$1", host)
	retired(second)

	// GitHub: its bot goes with the App and a new one comes with the next.
	app := text("SELECT id FROM code_hosts WHERE app AND kind='github'")
	before := text("SELECT host_bot($1)", app)
	site := text("SELECT installation_id FROM code_host_sites WHERE kind='github'")
	exec("DELETE FROM code_host_sites WHERE kind='github'")
	retired(before)
	exec("INSERT INTO code_host_sites(kind,name,installation_id,address) VALUES ('github','GitHub',$1::bigint,'https://github.com')", site)
	if after := text("SELECT host_bot($1)", app); after == before || !strings.Contains(listed(), after) {
		t.Fatalf("GitHub came back with bot %s, before %s", after, before)
	}
}
