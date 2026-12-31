package database

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"kam/internal/core"
	"kam/internal/core/app"
	hostservice "kam/internal/core/host"
	projectsq "kam/internal/core/projects/queries"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/internal/platform/support"
	"kam/test/fakes"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Core keeps whom Slack can message as Slack's account links change: each way a link is made, changed or removed tells
// it, and what waits for a person in Slack goes with their account.
func TestSlackAccountsInCore(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_ACCOUNTS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_ACCOUNTS_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var initialized bool
	if err := db.QueryRow(ctx, "SELECT to_regclass('people') IS NOT NULL").Scan(&initialized); err != nil || initialized {
		t.Fatalf("need an empty test database: %v", err)
	}
	if err := upToDate(ctx, db); err != nil {
		t.Fatal(err)
	}
	cipher := newSecretKey(t, fakeSecretKey)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(sql string, want int, args ...any) {
		t.Helper()
		var got int
		if err := db.QueryRow(ctx, sql, args...).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: want %d, got %d %v", sql, want, got, err)
		}
	}
	q := newTestQueries(db)
	admin, member, harper := uuid.New(), uuid.New(), uuid.New()
	exec(`WITH x(id,email,name,role) AS (VALUES ($1::uuid,'admin@example.test','Casey','admin'),($2,'member@example.test','Jordan','member'),
 ($3,'harper@example.test','Harper','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x)
 INSERT INTO person_roles(person_id,role) SELECT id,role FROM x`, admin, member, harper)
	for token, person := range map[string]uuid.UUID{"admin": admin, "member": member, "harper": harper} {
		if err := startTestSession(ctx, q, token, person); err != nil {
			t.Fatal(err)
		}
	}
	seal := func(value string, scope func(string) []byte) []byte {
		return cipher.Seal(nil, nil, []byte(value), scope(app.SealScope))
	}
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token,sealed_signing_secret) VALUES ('T123','Acme','B123',$1,$2)", seal("xoxb-acme", slackprovider.TokenScope), seal("signing", slackprovider.SigningScope))
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: admin})
	if err != nil {
		t.Fatal(err)
	}
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix login',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, admin)

	// Slack's ID tokens are signed with this key, which its key set serves.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}})
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "k1"}}, (&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		t.Fatal(err)
	}
	signedIn := "U0002"
	// The key set was made with Slack's client, so its transport is the one replaced.
	transport := slackkit.Client.Transport
	t.Cleanup(func() { slackkit.Client.Transport = transport })
	slackkit.Client.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		body := `{"ok":true}`
		switch req.URL.Path {
		case "/api/auth.test":
			body = `{"ok":true,"team_id":"T123","team":"Acme","bot_id":"B123"}`
			if strings.HasSuffix(req.Header.Get("Authorization"), "xoxb-beta") {
				body = `{"ok":true,"team_id":"T999","team":"Beta","bot_id":"B999"}`
			}
		case "/openid/connect/keys":
			body = string(keys)
		case "/api/openid.connect.token":
			claims := jwt.Claims{Issuer: slackprovider.OIDCIssuer, Audience: jwt.Audience{"1.2"}, Subject: signedIn, Expiry: jwt.NewNumericDate(time.Now().Add(time.Minute))}
			slack := map[string]any{"nonce": "n1", "https://slack.com/team_id": "T123", "https://slack.com/user_id": signedIn}
			raw, err := jwt.Signed(signer).Claims(claims).Claims(slack).Serialize()
			if err != nil {
				return nil, err
			}
			body = `{"ok":true,"access_token":"xoxp-1","token_type":"Bearer","id_token":"` + raw + `"}`
		}
		header := http.Header{"Content-Type": {"application/json"}}
		return &http.Response{StatusCode: 200, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	s.HostServices = hostservice.NewService(&s).Services
	defer allOpen(t, &s)
	handler := core.Handler(s)
	call := func(who, method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: who})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, status, res.Code, res.Body)
		}
		return res
	}
	const workspace, account = "/api/v1/integrations/slack", "/api/v1/integrations/slack/account"
	// link links the person's account by the code Slack sent them.
	link := func(who string, person uuid.UUID, team, user string) {
		t.Helper()
		code := strings.ToUpper(hex.EncodeToString([]byte(user + "-code-x")[:8]))
		exec("INSERT INTO slack_account_challenges(person_id,team_id,slack_user_id,code_hash,expires_at) VALUES ($1,$2,$3,$4,now()+interval '10 minutes') ON CONFLICT(person_id) DO UPDATE SET team_id=excluded.team_id,slack_user_id=excluded.slack_user_id,code_hash=excluded.code_hash,expires_at=excluded.expires_at", person, team, user, support.Digest(code))
		call(who, "POST", account+"/confirm", `{"code":"`+code+`"}`, 204)
	}
	reached := func(person uuid.UUID) string {
		return "SELECT count(*) FROM notification_accounts WHERE provider='slack' AND person_id='" + person.String() + "'"
	}
	waitingFor := func(person uuid.UUID) string {
		return "SELECT count(*) FROM notification_deliveries WHERE provider='slack' AND person_id='" + person.String() + "'"
	}
	// wait leaves a change waiting to be sent to the person in Slack.
	wait := func(person uuid.UUID) {
		t.Helper()
		exec(`WITH a AS (INSERT INTO item_activities(item_id,actor_id,field,new_value) VALUES ($1,$2,'priority','high') RETURNING id),
 e AS (INSERT INTO inbox_entries(item_activity_id,recipient_id,at) SELECT id,$3,now() FROM a RETURNING id)
 INSERT INTO notification_deliveries(person_id,entry_id,provider,due_at) SELECT $3,id,'slack',now() FROM e`, item, admin, person)
		count(waitingFor(person), 1)
	}

	// Linking by a code reaches the person; turning messages off drops them with what waits, and on reaches them again.
	link("member", member, "T123", "U0002")
	count(reached(member), 1)
	// Core also learns whose the Slack account is, for the messages it wrote and the channels it is in.
	owned := "SELECT count(*) FROM discussion_people WHERE source='slack' AND workspace='T123' AND key=$1 AND person_id=$2 AND person_name IS NULL"
	kept := "SELECT count(*) FROM discussion_people WHERE source='slack' AND workspace='T123' AND key=$1 AND person_id IS NULL AND person_name=$2"
	count(owned, 1, "U0002", member)
	wait(member)
	call("member", "POST", account+"/notifications", `{"enabled":false}`, 204)
	count(reached(member), 0)
	count(waitingFor(member), 0)
	call("member", "POST", account+"/notifications", `{"enabled":true}`, 204)
	count(reached(member), 1)

	// Unlinking drops the account and what waits; linking again with messages off does not reach them.
	wait(member)
	call("member", "POST", account+"/unlink", "", 204)
	count(reached(member), 0)
	count(waitingFor(member), 0)
	count(kept, 1, "U0002", "Jordan")
	call("member", "POST", account+"/notifications", `{"enabled":false}`, 409)
	count(reached(member), 0)

	// Signing in with Slack links the account as a code does.
	configID := uuid.New()
	exec("INSERT INTO slack_sign_in_configs(config_id,team_id,client_id,sealed_client_secret) VALUES ($1,'T123','1.2',$2)", configID, seal("secret", slackprovider.SignInScope))
	state := strings.Repeat("s", 40)
	exec("INSERT INTO slack_sign_in_states(person_id,config_id,team_id,state_hash,nonce,expires_at) VALUES ($1,$2,'T123',$3,'n1',now()+interval '10 minutes')", member, configID, support.Digest(state))
	signedIn = "U0002"
	res := call("member", "GET", account+"/callback?code=abc&state="+state, "", 303)
	if location := res.Header().Get("Location"); strings.Contains(location, "slackSignIn=") {
		t.Fatalf("signing in with Slack failed: %s", location)
	}
	count("SELECT count(*) FROM slack_account_links WHERE slack_user_id='U0002'", 1)
	count(reached(member), 1)
	count(owned, 1, "U0002", member)

	// Forgetting a deleted person drops their account and what waits for them.
	link("harper", harper, "T123", "U0003")
	count(reached(harper), 1)
	wait(harper)
	exec("UPDATE people SET active=false WHERE id=$1", harper)
	exec("INSERT INTO role_permissions(kind,role,permission) VALUES ('instance','admin','people.delete') ON CONFLICT DO NOTHING")
	call("admin", "POST", "/api/settings/people/"+harper.String()+"/delete", "", 204)
	count(reached(harper), 0)
	count(waitingFor(harper), 0)
	count(kept, 1, "U0003", "Harper")

	// Disconnecting and connecting the same workspace again keeps the accounts.
	call("admin", "POST", workspace+"/disconnect", "{}", 204)
	count(reached(member), 1)
	call("admin", "POST", workspace, `{"botToken":"xoxb-acme"}`, 204)
	count(reached(member), 1)

	// Replacing the workspace removes its accounts and all that waits in Slack.
	wait(member)
	call("admin", "POST", workspace+"/disconnect", "{}", 204)
	call("admin", "POST", workspace, `{"botToken":"xoxb-beta","replace":true}`, 204)
	count("SELECT count(*) FROM slack_account_links", 0)
	count("SELECT count(*) FROM notification_accounts WHERE provider='slack'", 0)
	count("SELECT count(*) FROM notification_deliveries WHERE provider='slack'", 0)

	// Removing Slack data does too.
	link("member", member, "T999", "U0009")
	count(reached(member), 1)
	wait(member)
	call("admin", "POST", workspace+"/disconnect", "{}", 204)
	call("admin", "POST", workspace+"/remove", "{}", 204)
	count("SELECT count(*) FROM slack_account_links", 0)
	count("SELECT count(*) FROM notification_accounts WHERE provider='slack'", 0)
	count("SELECT count(*) FROM notification_deliveries WHERE provider='slack'", 0)
}
