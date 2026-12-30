package database

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	accountsq "kam/internal/core/accounts/queries"

	"kam/internal/core"
	"kam/internal/core/accounts/keys"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/app"
	"kam/internal/database/migration"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func startTestSession(ctx context.Context, q testQueries, token string, person uuid.UUID) error {
	grant, err := q.StartGrant(ctx, accountsq.StartGrantParams{AppID: oauth.WebApp, PersonID: person})
	if err != nil {
		return err
	}
	return q.AddOAuthToken(ctx, accountsq.AddOAuthTokenParams{TokenHash: support.Digest(token), GrantID: grant})
}

func TestOAuth(t *testing.T) {
	databaseURL := os.Getenv("KAM_TEST_INSTANCE_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("KAM_TEST_INSTANCE_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	sealed := newSecretKey(t, fakeSecretKey)
	const origin, instance = "https://kam.example.test", "/api/settings"
	s := app.App{DB: db, Origin: origin, IntegrationCipher: sealed}
	defer allOpen(t, &s)
	published := map[string]string{}
	s.Documents = func(_ context.Context, address string) ([]byte, error) {
		if body, ok := published[address]; ok {
			return []byte(body), nil
		}
		return nil, errors.New("not there")
	}
	handler := core.Handler(s)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	text := func(sql string, args ...any) (value string) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatal(err, sql)
		}
		return value
	}
	type object = map[string]any
	add := func(sql string) uuid.UUID { t.Helper(); return uuid.MustParse(text(sql)) }
	robin := add("INSERT INTO people(email,name) VALUES('robin-oauth@example.test','Robin') RETURNING id::text")
	exec("INSERT INTO person_roles(person_id,role) VALUES($1,'admin')", robin)
	root := add("INSERT INTO people(email,name,password_hash) VALUES('root-oauth@example.test','Root','x') RETURNING id::text")
	exec("INSERT INTO person_roles(person_id,role) VALUES($1,'root')", root)
	exec("UPDATE instance_settings SET mcp=false")

	signInAs := func(id uuid.UUID) *browser {
		t.Helper()
		grant, err := newTestQueries(s.DB).StartGrant(ctx, accountsq.StartGrantParams{AppID: oauth.WebApp, PersonID: id})
		if err != nil {
			t.Fatal(err)
		}
		access, refresh, err := oauth.NewTokens(ctx, s.DB, grant)
		if err != nil {
			t.Fatal(err)
		}
		return &browser{t: t, handler: handler, cookies: []*http.Cookie{{Name: "kam_access", Value: access, Path: "/api"}, {Name: "kam_session", Value: refresh, Path: oauth.OAuthPath}}}
	}
	signIn := func() *browser { t.Helper(); return signInAs(robin) }
	owner := signInAs(root)
	owner.follow = true
	cookie := func(b *browser, name string) string {
		for _, one := range b.cookies {
			if one.Name == name {
				return one.Value
			}
		}
		return ""
	}
	// form sends what a program outside a browser sends: a form, and no origin.
	form := func(path string, header http.Header, cookies []*http.Cookie, pairs ...string) *httptest.ResponseRecorder {
		values := url.Values{}
		for i := 0; i < len(pairs); i += 2 {
			values.Add(pairs[i], pairs[i+1])
		}
		req := httptest.NewRequest("POST", path, strings.NewReader(values.Encode()))
		maps.Copy(req.Header, header)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, one := range cookies {
			req.AddCookie(one)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	type tokens struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		Scope   string
		Error   string
	}
	ask := func(want int, pairs ...string) (got tokens) {
		t.Helper()
		res := form(oauth.OAuthPath+"/token", nil, nil, pairs...)
		if res.Code != want {
			t.Fatalf("token: got %d, want %d: %s", res.Code, want, res.Body)
		}
		if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	// api is a request by an app with its token.
	api := func(want int, method, path, token string) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.Header.Set("Authorization", "Bearer "+token)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, want, res.Body)
		}
		return res.Body.String()
	}
	const projects = "/api/v1/projects"
	old := func() {
		exec("UPDATE oauth_tokens SET expires_at=now() WHERE NOT refresh AND grant_id NOT IN (SELECT id FROM oauth_grants WHERE person_id=$1)", root)
	}
	later := func() {
		exec("UPDATE oauth_tokens SET replaced_at=now()-interval '1 minute' WHERE replaced_at IS NOT NULL")
	}

	t.Run("the web app renews its cookies", func(t *testing.T) {
		b := signIn()
		b.call(200, "GET", "/api/me", nil)
		old()
		// A page that asks for something goes through the renewal and back.
		res := b.send("GET", "/api/me?x=1", nil)
		to := res.Header().Get("Location")
		if res.Code != 302 || to != oauth.OAuthPath+"/continue?to=%2Fapi%2Fme%3Fx%3D1" {
			t.Fatal(res.Code, to)
		}
		before := *b
		before.cookies = append([]*http.Cookie{}, b.cookies...)
		if res = b.send("GET", to, nil); res.Code != 302 || res.Header().Get("Location") != "/api/me?x=1" {
			t.Fatal(res.Code, res.Header())
		}
		b.call(200, "GET", "/api/me", nil)
		// A change cannot be sent around, so the page renews first.
		old()
		b.call(401, "POST", "/api/v1/inbox/seen", object{})
		web := []string{"grant_type", "refresh_token", "client_id", oauth.WebApp}
		if res := form(oauth.OAuthPath+"/token", nil, b.cookies, web...); res.Code != 403 {
			t.Fatal("another site renewed the session", res.Code)
		}
		res = form(oauth.OAuthPath+"/token", http.Header{"Origin": {origin}}, b.cookies, web...)
		if res.Code != 200 || strings.Contains(res.Body.String(), "access_token") || len(res.Result().Cookies()) != 4 {
			t.Fatal(res.Code, res.Body)
		}
		for _, one := range res.Result().Cookies() {
			// The page reads the mark that a session may be there, so it holds nothing of the session.
			mark := one.Name == "kam_signed_in" && one.Value == "1"
			if one.HttpOnly == mark || !one.Secure || one.SameSite != http.SameSiteLaxMode {
				t.Fatal("cookie is not protected", one)
			}
		}
		// A second tab may bring the old one at nearly the same time. Much later it has been copied, and all of it ends.
		before.call(302, "GET", oauth.OAuthPath+"/continue?to=/api/me", nil)
		before.call(200, "GET", "/api/me", nil)
		later()
		stolen := &browser{t: t, handler: handler, cookies: b.cookies}
		stolen.call(401, "GET", oauth.OAuthPath+"/continue?to=/api/me", nil)
		if cookie(stolen, "kam_access") != "" {
			t.Fatal("cookies were kept")
		}
		before.call(401, "GET", oauth.OAuthPath+"/continue?to=/api/me", nil)
		for _, bad := range []string{"https://evil.example", "//evil.example/api/", "/login", "/api/\\evil"} {
			signIn().call(400, "GET", oauth.OAuthPath+"/continue?to="+url.QueryEscape(bad), nil)
		}
		// The session from before this version is taken over.
		b = signIn()
		b.cookies = []*http.Cookie{{Name: "kam_session", Value: cookie(b, "kam_session"), Path: "/"}}
		b.call(302, "GET", "/api/me", nil)
		b.call(302, "GET", oauth.OAuthPath+"/continue?to=/api/me", nil)
		b.call(200, "GET", "/api/me", nil)
		kept := append([]*http.Cookie{}, b.cookies...)
		b.call(204, "POST", oauth.OAuthPath+"/logout", nil)
		b.call(401, "GET", "/api/me", nil)
		(&browser{t: t, handler: handler, cookies: kept[:1]}).call(302, "GET", "/api/me", nil)
		(&browser{t: t, handler: handler, cookies: kept}).call(401, "GET", oauth.OAuthPath+"/continue?to=/api/me", nil)
	})

	const back = "https://app.example.test/callback?kept=1"
	var app string
	verifier := strings.Repeat("v", 50)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	query := func(changes ...string) string {
		values := url.Values{"response_type": {"code"}, "client_id": {app}, "redirect_uri": {back}, "scope": {"read write"}, "state": {"st"}, "code_challenge": {challenge}, "code_challenge_method": {"S256"}, "resource": {origin}}
		for i := 0; i < len(changes); i += 2 {
			values.Set(changes[i], changes[i+1])
		}
		return values.Encode()
	}
	person := signIn()
	approve := func(query string, write bool, rights ...string) url.Values {
		t.Helper()
		if len(rights) == 0 {
			var shown struct{ Can []string }
			if err := json.Unmarshal([]byte(person.call(200, "GET", "/api/oauth/request?"+query, nil)), &shown); err != nil {
				t.Fatal(err)
			}
			if rights = shown.Can; !write {
				rights = oauth.Reads(rights)
			}
		}
		to, err := url.Parse(field(t, person.call(200, "POST", "/api/oauth/approve", object{"query": query, "allow": true, "rights": rights}), "redirect"))
		if err != nil || to.Query().Get("iss") != origin {
			t.Fatal(err, to)
		}
		return to.Query()
	}
	exchange := func(code string) []string {
		return []string{"grant_type", "authorization_code", "client_id", app, "code", code, "code_verifier", verifier, "redirect_uri", back}
	}

	t.Run("an app gets access after someone approves", func(t *testing.T) {
		for _, bad := range []string{"http://app.example.test/", "javascript:alert(1)", "https://a.example/#x", "/local", "https://*.example.test/"} {
			person.call(422, "POST", "/api/own-apps", object{"name": "Notes", "redirects": []string{bad}, "rights": allRights})
		}
		person.call(422, "POST", "/api/own-apps", object{"name": "Notes", "redirects": []string{back}})
		person.call(422, "POST", "/api/own-apps", object{"name": "Notes", "redirects": []string{back}, "rights": []string{"people.manage"}})
		if body := person.call(422, "POST", "/api/own-apps", object{"name": " ", "redirects": []string{"ftp://x"}}); !strings.Contains(body, `"pointer":"#/name"`) || !strings.Contains(body, `"pointer":"#/redirects"`) || !strings.Contains(body, `"pointer":"#/rights"`) {
			t.Fatalf("an app with wrong fields does not name each: %s", body)
		}
		app = field(t, person.call(201, "POST", "/api/own-apps", object{"name": "Notes", "redirects": []string{back, "http://127.0.0.1/back"}, "rights": allRights}), "id")

		res := person.send("GET", oauth.OAuthPath+"/authorize?"+query(), nil)
		if res.Code != 302 || res.Header().Get("Location") != "/authorize?"+query() || res.Header().Get("X-Frame-Options") == "" {
			t.Fatal(res.Code, res.Header())
		}
		if got := person.call(200, "GET", "/api/oauth/request?"+query(), nil); field(t, got, "name") != "Notes" || field(t, got, "to") != "app.example.test" || !strings.Contains(got, oauth.WriteWiki) || strings.Contains(got, "project.manage") {
			t.Fatal(got)
		}
		// These must never send anyone anywhere.
		for _, bad := range []string{query("client_id", "nobody"), query("client_id", oauth.WebApp), query("redirect_uri", "https://evil.example/callback"), query("redirect_uri", back+"2"),
			query("redirect_uri", "http://localhost:1/back"), query("redirect_uri", "http://127.0.0.1:1/other"), query("client_id", "https://outside.example/app.json"), query() + "&client_id=x"} {
			if got := person.call(400, "GET", "/api/oauth/request?"+bad, nil); strings.Contains(got, "redirect") {
				t.Fatal(got)
			}
			person.call(400, "POST", "/api/oauth/approve", object{"query": bad, "allow": true})
		}
		for want, bad := range map[string]string{"unsupported_response_type": query("response_type", "token"), "invalid_request": query("code_challenge_method", "plain"), "invalid_scope": query("scope", "everything"),
			"invalid_target": query("resource", "https://other.example"), "interaction_required": query("prompt", "none")} {
			if got := approve(bad, true); got.Get("error") != want || got.Get("code") != "" || got.Get("state") != "st" || got.Get("kept") != "1" {
				t.Fatal(want, got)
			}
		}
		if got := person.call(200, "POST", "/api/oauth/approve", object{"query": query()}); !strings.Contains(got, "access_denied") {
			t.Fatal(got)
		}
		person.call(200, "GET", "/api/oauth/request?"+query("redirect_uri", "http://127.0.0.1:43211/back"), nil)

		code := approve(query(), true).Get("code")
		for _, bad := range [][]string{{"code_verifier", strings.Repeat("w", 50)}, {"redirect_uri", "http://127.0.0.1/back"}, {"code", "x"}} {
			pairs := exchange(code)
			for i := 0; i < len(pairs); i += 2 {
				if pairs[i] == bad[0] {
					pairs[i+1] = bad[1]
				}
			}
			if got := ask(400, pairs...); got.Error != "invalid_grant" {
				t.Fatal(bad, got)
			}
		}
		if got := ask(400, append(exchange(code), "resource", "https://other.example")...); got.Error != "invalid_target" {
			t.Fatal(got)
		}
		got := ask(200, exchange(code)...)
		if got.Scope != "read write" || got.Refresh == "" {
			t.Fatal(got)
		}
		// Access that is asked for MCP opens only that, and only what MCP has tools for.
		mcp := query("resource", origin+oauth.MCPPath)
		person.call(400, "GET", "/api/oauth/request?"+mcp, nil)
		person.call(400, "POST", "/api/oauth/approve", object{"query": mcp, "allow": true, "rights": []string{oauth.ReadProject}})
		exec("UPDATE instance_settings SET mcp=true")
		if shown := person.call(200, "GET", "/api/oauth/request?"+mcp, nil); field(t, shown, "agent") != "true" || strings.Contains(shown, oauth.WriteWiki) || !strings.Contains(shown, oauth.WriteComments) {
			t.Fatal(shown)
		}
		for _, bad := range [][]string{{}, {oauth.WriteWiki}, {oauth.ReadProject, oauth.ReadProject}} {
			person.call(400, "POST", "/api/oauth/approve", object{"query": mcp, "allow": true, "rights": bad})
		}
		person.call(422, "POST", "/api/oauth/approve", object{"query": mcp, "allow": true, "rights": []string{"people.manage"}})
		agent := ask(200, exchange(approve(mcp, true, oauth.ReadProject, oauth.WriteComments).Get("code"))...)
		if agent.Scope != "read write" {
			t.Fatal(agent)
		}
		api(403, "GET", "/api/me", agent.Access)
		exec("DELETE FROM oauth_grants WHERE only_mcp")
		api(200, "GET", projects, got.Access)
		api(200, "GET", "/api/me", got.Access)
		// The token is not the person: settings, approvals, other accounts and paid work are out of reach.
		for _, path := range []string{"/api/two-step", "/api/connected-apps", "/api/oauth/request?" + query(), "/api/v1/integrations/slack", "/api/v1/notifications", "/api/v1/pilot/sessions"} {
			api(403, "GET", path, got.Access)
		}
		for _, path := range []string{"/api/v1/members", projects + "/X/ai", projects + "/X/summary", projects + "/X/items/1/summary", projects + "/X/members"} {
			api(403, "POST", path, got.Access)
		}
		api(403, "GET", instance+"/people", got.Access)
		// A cookie is for the web app and the header for all others, never the other way round.
		(&browser{t: t, handler: handler, cookies: []*http.Cookie{{Name: "kam_access", Value: got.Access, Path: "/"}}}).call(302, "GET", "/api/me", nil)
		api(401, "GET", projects, cookie(person, "kam_access"))
		api(401, "GET", projects, got.Refresh)

		// A code that comes twice was stolen. What it gave ends.
		if again := ask(400, exchange(code)...); again.Error != "invalid_grant" {
			t.Fatal(again)
		}
		api(401, "GET", projects, got.Access)
		ask(400, "grant_type", "refresh_token", "client_id", app, "refresh_token", got.Refresh)
		code = approve(query(), true).Get("code")
		exec("UPDATE oauth_codes SET expires_at=now()")
		ask(400, exchange(code)...)
	})

	t.Run("a person can allow less, and take it back", func(t *testing.T) {
		got := ask(200, exchange(approve(query(), false).Get("code"))...)
		if got.Scope != "read" {
			t.Fatal(got)
		}
		api(200, "GET", projects, got.Access)
		api(403, "POST", projects, got.Access)
		next := ask(200, "grant_type", "refresh_token", "client_id", app, "refresh_token", got.Refresh)
		if next.Scope != "read" || next.Refresh == got.Refresh {
			t.Fatal(next)
		}
		other := field(t, person.call(201, "POST", "/api/own-apps", object{"name": "Other", "redirects": []string{back}, "rights": allRights, "secret": true}), "id")
		if res := form(oauth.OAuthPath+"/token", nil, nil, "grant_type", "refresh_token", "client_id", other, "refresh_token", next.Refresh); res.Code != 401 {
			t.Fatal("an app with a secret got in without it", res.Code)
		}
		second := field(t, person.call(201, "POST", "/api/own-apps", object{"name": "Second", "redirects": []string{back}, "rights": allRights}), "id")
		ask(400, "grant_type", "refresh_token", "client_id", second, "refresh_token", next.Refresh)
		form(oauth.OAuthPath+"/revoke", nil, nil, "client_id", second, "token", next.Refresh)
		api(200, "GET", projects, next.Access)
		later()
		ask(400, "grant_type", "refresh_token", "client_id", app, "refresh_token", got.Refresh)
		api(401, "GET", projects, next.Access)

		got = ask(200, exchange(approve(query(), true).Get("code"))...)
		var list []struct{ ID, Name string }
		if err := json.Unmarshal(listItems(person.call(200, "GET", "/api/connected-apps", nil)), &list); err != nil || len(list) != 1 || list[0].Name != "Notes" {
			t.Fatal(err, list)
		}
		person.call(204, "POST", "/api/connected-apps/"+list[0].ID+"/remove", nil)
		api(401, "GET", projects, got.Access)
		got = ask(200, exchange(approve(query(), true).Get("code"))...)
		if res := form(oauth.OAuthPath+"/revoke", nil, nil, "client_id", app, "token", got.Refresh); res.Code != 200 {
			t.Fatal(res.Code)
		}
		api(401, "GET", projects, got.Access)
		got = ask(200, exchange(approve(query(), true).Get("code"))...)
		owner.call(204, "POST", instance+"/people/"+robin.String()+"/sign-out", nil)
		api(401, "GET", projects, got.Access)
		person = signIn()
		got = ask(200, exchange(approve(query(), true).Get("code"))...)
		// The app of a person is theirs alone, also for Root.
		person.call(204, "POST", "/api/own-apps/remove", object{"id": app})
		api(401, "GET", projects, got.Access)
		person.call(200, "GET", "/api/me", nil)
	})

	t.Run("an app can describe itself when the rules allow it", func(t *testing.T) {
		app = "https://outside.example/app.json"
		published[app] = `{"client_id":"` + app + `","client_name":"Outside","redirect_uris":["` + back + `"]}`
		owner.call(204, "POST", instance+"/external-apps", object{"mcp": true})
		if got := person.call(200, "GET", "/api/oauth/request?"+query(), nil); field(t, got, "from") != "outside.example" {
			t.Fatal(got)
		}
		// It is only for MCP, also when it asks for everything.
		got := ask(200, exchange(approve(query(), true).Get("code"))...)
		api(403, "GET", projects, got.Access)
		for id, body := range map[string]string{
			"https://outside.example/other.json":  published[app],
			"https://outside.example/bad.json":    `{"client_id":"https://outside.example/bad.json","redirect_uris":["javascript:alert(1)"]}`,
			"https://outside.example/key.json":    `{"client_id":"https://outside.example/key.json","redirect_uris":["` + back + `"],"token_endpoint_auth_method":"private_key_jwt"}`,
			"https://outside.example/":            `{"client_id":"https://outside.example/","redirect_uris":["` + back + `"]}`,
			"https://outside.example/a/../b.json": `{"client_id":"https://outside.example/a/../b.json","redirect_uris":["` + back + `"]}`,
		} {
			published[id] = body
			person.call(400, "GET", "/api/oauth/request?"+query("client_id", id), nil)
		}
		owner.call(204, "POST", instance+"/external-apps", object{"mcp": false})
		person.call(400, "GET", "/api/oauth/request?"+query(), nil)
		if refused := ask(400, "grant_type", "refresh_token", "client_id", app, "refresh_token", got.Refresh); refused.Error != "unauthorized_client" {
			t.Fatal(refused)
		}
		exec("UPDATE instance_settings SET mcp=true")
	})

	t.Run("a calendar link", func(t *testing.T) { testCalendar(t, owner, person, robin, exec) })
	t.Run("background work", func(t *testing.T) { testBackgroundWork(t, owner, person, exec) })
	t.Run("backups are for Root", func(t *testing.T) { testBackupRights(t, owner, person) })
	t.Run("a project export", func(t *testing.T) { testExport(t, owner, person, robin, exec) })
	t.Run("a long list comes in pages", func(t *testing.T) { testListPages(t, owner, exec) })
	t.Run("an import from another tracker", func(t *testing.T) { testImports(t, owner, person, robin, exec, text) })
	t.Run("a time zone", func(t *testing.T) { testTimeZone(t, person) })

	t.Run("an app has only what is ticked, and what the role allows now", func(t *testing.T) {
		testAppRights(t, owner, person, robin, exec, func(rights ...string) string {
			return field(t, person.call(201, "POST", "/api/own-apps", object{"name": "Narrow", "redirects": []string{back}, "rights": rights}), "id")
		}, func(id string, rights ...string) string {
			app = id
			return ask(200, exchange(approve(query(), true, rights...).Get("code"))...).Access
		}, func(id string) string { app = id; return query() }, func(want int, method, path, token string) {
			t.Helper()
			api(want, method, path, token)
		})
	})

	t.Run("an agent looks things up", func(t *testing.T) {
		testMCP(t, handler, db, s, origin, person, robin, exec, text)
	})

	t.Run("an agent changes only what it may", func(t *testing.T) {
		testAgentChanges(t, handler, db, s, origin, owner, person, robin, exec, text)
	})

	t.Run("a machine works under its own name with its key", func(t *testing.T) {
		send := func(method, path, token, body string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+token)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			return res
		}
		made := owner.call(201, "POST", instance+"/machines", object{"name": "Deploy bot", "permissions": []string{"projects.create", "items.write"}})
		machine, key := field(t, made, "id"), field(t, made, "key")
		if !strings.HasPrefix(key, keys.Prefix) {
			t.Fatal(key)
		}
		for _, wrong := range []string{keys.Prefix, keys.Prefix + "x_y", key + "x", key[:len(key)-1]} {
			if res := send("GET", projects, wrong, ""); res.Code != 401 || !strings.Contains(res.Body.String(), "Invalid key.") {
				t.Fatal(wrong, res.Code, res.Body)
			}
		}
		if res := send("POST", projects, key, `{"key":"MAC","name":"Made by a machine"}`); res.Code != 201 {
			t.Fatal(res.Code, res.Body)
		}
		if text("SELECT role_kind||' '||role FROM person_roles WHERE person_id=$1", machine) != "machine "+machine {
			t.Fatal("a machine account should have its own machine role")
		}
		if text("SELECT project_can(id,$1,'items.write',false)::text FROM projects WHERE key='MAC'", machine) != "true" {
			t.Fatal("a machine role counts in every project")
		}
		// A machine role's project.manage counts in a project the machine is not in, also where an archived project is
		// still open to it. Archiving, deleting and members stay closed to every key, whatever its role.
		manager := owner.call(201, "POST", instance+"/machines", object{"name": "Import bot", "permissions": []string{"project.manage"}})
		managerKey := field(t, manager, "key")
		if res := send("GET", projects+"/MAC", managerKey, ""); res.Code != 200 || !strings.Contains(res.Body.String(), `"canArchive":true`) {
			t.Fatal(res.Code, res.Body)
		}
		if res := send("GET", projects+"/MAC/imports", managerKey, ""); res.Code != 200 {
			t.Fatal(res.Code, res.Body)
		}
		for _, closed := range []string{"/archived", "/delete", "/members", "/members/remove"} {
			if res := send("POST", projects+"/MAC"+closed, managerKey, `{}`); res.Code != 403 || !strings.Contains(res.Body.String(), "Apps cannot use this part") {
				t.Fatal(closed, res.Code, res.Body)
			}
		}
		if strings.Contains(owner.call(200, "GET", instance+"/roles", nil), machine) {
			t.Fatal("a machine role is among the roles")
		}
		if _, err := db.Exec(ctx, "UPDATE person_roles SET role='admin' WHERE person_id=$1", machine); err == nil {
			t.Fatal("a machine account took a role of kam")
		}
		other := text("INSERT INTO people(name,email,machine,kind) VALUES('Other','other@machine.invalid',true,'machine') RETURNING id::text")
		if _, err := db.Exec(ctx, "INSERT INTO person_roles(person_id,role) VALUES($1,$2)", other, machine); err == nil {
			t.Fatal("two machine accounts share a role")
		}
		if _, err := db.Exec(ctx, "INSERT INTO role_permissions(kind,role,permission) VALUES('machine',$1,'*')", machine); err == nil {
			t.Fatal("a machine role got everything")
		}
		// Nobody hands it work, and it is in no list of people.
		if strings.Contains(owner.call(200, "GET", instance+"/people", nil), machine) {
			t.Fatal("a machine is among the people")
		}
		item := text("INSERT INTO work_items(project_id,number,title,state_id,created_by) SELECT p.id,1,'One',(SELECT id FROM project_states s WHERE s.project_id=p.id ORDER BY position LIMIT 1),$1 FROM projects p WHERE p.key='MAC' RETURNING id::text", robin)
		if _, err := db.Exec(ctx, "INSERT INTO item_assignees(item_id,person_id) VALUES($1,$2)", item, machine); err == nil {
			t.Fatal("a machine was assigned")
		}
		addEntries(t, db, uuid.MustParse(machine), "SELECT id FROM item_activities WHERE item_id=$1", item)
		if text("SELECT count(*)::text FROM inbox_entries WHERE recipient_id=$1", machine) != "0" {
			t.Fatal("a bot got something that was not for it")
		}
		// Nobody can mention a machine account. A bot hears of a mention, but only when a person writes it.
		bot := text("INSERT INTO people(name,email,machine,kind) VALUES('Helper','helper@bot.invalid',true,'bot') RETURNING id::text")
		exec("INSERT INTO person_roles(person_id,role) VALUES($1,'admin')", bot)
		say := func(actor string) {
			exec(addComment, item, actor, "[@Deploy bot](person:"+machine+") [@Helper](person:"+bot+")")
		}
		heard := func() string {
			notifyNow(t, db)
			return text("SELECT count(*) FILTER (WHERE recipient_id=$1)||' '||count(*) FILTER (WHERE recipient_id=$2) FROM inbox_entries", machine, bot)
		}
		if say(machine); heard() != "0 0" {
			t.Fatal("a machine account woke a bot", heard())
		}
		if say(robin.String()); heard() != "0 1" {
			t.Fatal("only the bot should hear of a mention", heard())
		}
		if _, err := db.Exec(ctx, "UPDATE people SET password_hash='x' WHERE id=$1", machine); err == nil {
			t.Fatal("a machine got a password")
		}
		if res := form(oauth.OAuthPath+"/token", nil, nil, "grant_type", "client_credentials"); res.Code == 200 {
			t.Fatal("a token for client credentials", res.Body)
		}

		// A new key replaces the old one at once, and the last use shows.
		api(200, "GET", projects, key)
		second := field(t, owner.call(200, "POST", instance+"/machines/key", object{"id": machine}), "key")
		api(401, "GET", projects, key)
		api(200, "GET", projects, second)
		if list := owner.call(200, "GET", instance+"/machines", nil); !strings.Contains(list, `"lastUsedAt":"`) {
			t.Fatal("the last use of the key is not shown", list)
		}
		// Less access counts at once.
		change := object{"id": machine, "name": "Reader bot", "permissions": []string{"project.read"}}
		owner.call(204, "POST", instance+"/machines", change)
		api(200, "GET", projects, second)
		if res := send("POST", projects, second, `{"key":"MAD","name":"Not allowed"}`); res.Code != 403 {
			t.Fatal(res.Code, res.Body)
		}
		api(403, "GET", "/api/settings/machines", second)
		change["expiresOn"] = "2020-01-01"
		owner.call(204, "POST", instance+"/machines", change)
		api(401, "GET", projects, second)
		delete(change, "expiresOn")
		owner.call(204, "POST", instance+"/machines", change)
		api(200, "GET", projects, second)
		owner.call(204, "POST", instance+"/machines/key/remove", object{"id": machine})
		api(401, "GET", projects, second)
		owner.call(204, "POST", instance+"/machines/remove", object{"id": machine})
		if text("SELECT name FROM people WHERE id=$1 AND NOT active AND deleted_at IS NOT NULL", machine) != "Reader bot" {
			t.Fatal("the name should stay for the history")
		}
		if text("SELECT count(*)::text FROM roles WHERE kind='machine' AND id=$1", machine) != "0" {
			t.Fatal("the role of a removed machine account stays")
		}
		owner.call(404, "POST", instance+"/machines/remove", object{"id": machine})
	})

	t.Run("the description files match", func(t *testing.T) {
		b := &browser{t: t, handler: handler}
		if got := b.call(200, "GET", "/.well-known/oauth-authorization-server", nil); field(t, got, "issuer") != origin || field(t, got, "token_endpoint") != origin+oauth.OAuthPath+"/token" {
			t.Fatal(got)
		}
		if got := b.call(200, "GET", "/.well-known/oauth-protected-resource", nil); field(t, got, "resource") != origin {
			t.Fatal(got)
		}
		res := b.send("GET", "/api/me", nil)
		if res.Code != 401 || !strings.Contains(res.Header().Get("WWW-Authenticate"), "/.well-known/oauth-protected-resource") {
			t.Fatal(res.Code, res.Header())
		}
	})
}

// allRights are every permission that an app may be given; the people of these tests have each of them.
var allRights = []string{oauth.ReadProject, oauth.WriteItems, oauth.WriteComments, oauth.ReadWiki, oauth.WriteWiki}
