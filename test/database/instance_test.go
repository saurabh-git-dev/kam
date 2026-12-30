package database

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"kam/internal/contracts/points/auth"
	"kam/internal/core"
	"kam/internal/core/accounts"
	"kam/internal/core/app"
	"kam/internal/database/migration"
	"kam/internal/platform/email"
)

type testProvider struct {
	*httptest.Server
	key      *rsa.PrivateKey
	nonce    string
	claims   map[string]any
	userInfo map[string]any
	// issuer is another name that it answers under, such as that of Google.
	issuer string
	// sid is the session at the provider that it puts in ID tokens, if any.
	sid string
	// refresh holds the refresh tokens that are still good, and refreshed and asked count what kam did with them.
	refresh          map[string]bool
	refreshed, asked int
}

func (p *testProvider) sign(t *testing.T, more map[string]any) string {
	t.Helper()
	claims := map[string]any{"iss": cmp.Or(p.issuer, p.URL), "aud": "kam", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Minute).Unix()}
	maps.Copy(claims, more)
	payload, _ := json.Marshal(claims)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: p.key, KeyID: "one"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	token, _ := signed.CompactSerialize()
	return token
}

func newTestProvider(t *testing.T) *testProvider {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &testProvider{key: key, refresh: map[string]bool{}}
	mux := http.NewServeMux()
	answer := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"issuer": cmp.Or(p.issuer, p.URL), "authorization_endpoint": p.URL + "/auth", "token_endpoint": p.URL + "/token", "jwks_uri": p.URL + "/keys",
			"userinfo_endpoint": p.URL + "/userinfo", "end_session_endpoint": p.URL + "/logout", "introspection_endpoint": p.URL + "/introspect", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"keys": []any{map[string]any{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "one",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())}}})
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, _ *http.Request) {
		if p.userInfo == nil {
			answer(w, map[string]any{"sub": p.claims["sub"]})
			return
		}
		answer(w, p.userInfo)
	})
	mux.HandleFunc("/introspect", func(w http.ResponseWriter, r *http.Request) {
		if id, secret, _ := r.BasicAuth(); id != "kam" || secret == "" {
			w.WriteHeader(401)
			return
		}
		p.asked++
		answer(w, map[string]any{"active": p.refresh[r.PostFormValue("token")]})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		next := "refresh-" + strconv.Itoa(len(p.refresh))
		if r.PostFormValue("grant_type") == "refresh_token" {
			if !p.refresh[r.PostFormValue("refresh_token")] {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			p.refreshed++
			// The provider replaces the token each time, and says again who the person is now.
			p.refresh[r.PostFormValue("refresh_token")] = false
			p.refresh[next] = true
			answer(w, map[string]any{"access_token": "x", "token_type": "Bearer", "refresh_token": next, "id_token": p.sign(t, p.claims)})
			return
		}
		p.refresh[next] = true
		claims := map[string]any{"nonce": p.nonce}
		if p.sid != "" {
			claims["sid"] = p.sid
		}
		maps.Copy(claims, p.claims)
		answer(w, map[string]any{"access_token": "x", "token_type": "Bearer", "id_token": p.sign(t, claims), "refresh_token": next})
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	return p
}

// browser keeps cookies between requests, by path as a real one does.
type browser struct {
	t       *testing.T
	handler http.Handler
	address string
	cookies []*http.Cookie
	// follow goes through the renewal of the session, as a real browser does.
	follow bool
}

func (b *browser) send(method, path string, body any) *httptest.ResponseRecorder {
	b.t.Helper()
	encoded, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, strings.NewReader(string(encoded)))
	req.Header.Set("Origin", "https://kam.example.test")
	req.RemoteAddr = "10.0.0.5:1"
	if b.address != "" {
		req.RemoteAddr = b.address + ":1"
	}
	for _, cookie := range b.cookies {
		if strings.HasPrefix(req.URL.Path, cookie.Path) {
			req.AddCookie(cookie)
		}
	}
	res := httptest.NewRecorder()
	b.handler.ServeHTTP(res, req)
	for _, cookie := range res.Result().Cookies() {
		b.cookies = slices.DeleteFunc(b.cookies, func(old *http.Cookie) bool { return old.Name == cookie.Name && old.Path == cookie.Path })
		if cookie.MaxAge >= 0 {
			b.cookies = append(b.cookies, cookie)
		}
	}
	if to := res.Header().Get("Location"); b.follow && res.Code == 302 && strings.HasPrefix(to, "/api/") {
		return b.send("GET", to, nil)
	}
	return res
}

func (b *browser) call(want int, method, path string, body any) string {
	b.t.Helper()
	res := b.send(method, path, body)
	if res.Code != want {
		b.t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, want, res.Body)
	}
	return res.Body.String()
}

func field(t *testing.T, body, name string) string {
	t.Helper()
	var values map[string]any
	if err := json.Unmarshal([]byte(body), &values); err != nil {
		t.Fatal(err, body)
	}
	return fmt.Sprint(values[name])
}

func TestInstance(t *testing.T) {
	databaseURL := os.Getenv("KAM_TEST_INSTANCE_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("KAM_TEST_INSTANCE_DATABASE_URL is not set")
	}
	for _, name := range []string{"KAM_OIDC_ISSUER", "KAM_LOCAL_LOGIN"} {
		t.Setenv(name, "")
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
	s := app.App{DB: db, Origin: "https://kam.example.test", IntegrationCipher: sealed}
	defer allOpen(t, &s)
	if err := accounts.NewService(&s).PrepareInstance(ctx); err != nil {
		t.Fatal(err)
	}
	handler := core.Handler(s)
	open := func() *browser { return &browser{t: t, handler: handler, follow: true} }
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
	const password, instance = "a long enough password", "/api/settings"
	token := func(body string) string {
		_, after, ok := strings.Cut(field(t, body, "link"), "/password#")
		if !ok {
			t.Fatal("no link in", body)
		}
		return after
	}

	// phone is an authenticator app. Forgetting the last code stands for waiting half a minute.
	phone := map[string][]byte{}
	code := func(who string) string {
		t.Helper()
		exec("UPDATE two_steps SET last_step=0")
		return auth.Code(phone[who], time.Now().Unix()/30)
	}
	setUpPhone := func(b *browser, path, who string) []any {
		t.Helper()
		key := field(t, b.call(200, "POST", path+"/setup", object{"password": password}), "key")
		secret, err := base32.StdEncoding.DecodeString(key)
		if err != nil {
			t.Fatal(err)
		}
		phone[who] = secret
		b.call(403, "POST", path+"/confirm", object{"code": "000000"})
		var made struct{ Recovery []any }
		if err := json.Unmarshal([]byte(b.call(200, "POST", path+"/confirm", object{"code": code(who)})), &made); err != nil || len(made.Recovery) != 10 {
			t.Fatal(err, made)
		}
		return made.Recovery
	}
	owner := open()
	t.Run("the first Root needs no code while a new kam is open", func(t *testing.T) {
		setup := object{"name": "Root", "email": "Root@example.test", "password": password}
		exec("UPDATE instance_settings SET setup_open_until=now()")
		owner.call(409, "POST", "/api/auth/setup", setup)
		if err := accounts.NewService(&s).PrepareInstance(ctx); err != nil {
			t.Fatal(err)
		}
		setup["password"] = "short"
		owner.call(422, "POST", "/api/auth/setup", setup)
		setup["password"] = password
		if field(t, owner.call(200, "GET", "/api/auth/options", nil), "setup") != "true" {
			t.Fatal("setup should be needed")
		}
		// No second step is forced on a new kam. With the rule on, the next sign-in asks for one.
		owner.call(204, "POST", "/api/auth/setup", setup)
		owner.call(200, "GET", instance+"/people", nil)
		exec("UPDATE instance_settings SET root_two_step=true")
		owner = open()
		if next := field(t, owner.call(200, "POST", "/api/auth/login", object{"login": "root@example.test", "password": password}), "next"); next != "setup" {
			t.Fatal("Root needs two-step sign-in, got", next)
		}
		owner.call(401, "GET", instance+"/people", nil)
		recoveryOfRoot := setUpPhone(owner, "/api/auth/step", "root")
		if got := owner.call(200, "GET", "/api/me", nil); field(t, got, "role") != "root" || field(t, got, "permissions") != "[*]" {
			t.Fatal(got)
		}
		owner.call(204, "POST", "/api/two-step/prove", object{"code": recoveryOfRoot[0]})
		owner.call(409, "POST", "/api/two-step/remove", object{"kind": "app"})
		if field(t, owner.call(200, "GET", "/api/auth/options", nil), "setup") != "false" {
			t.Fatal("setup should be over")
		}
		for _, again := range []string{"a code", ""} {
			open().call(409, "POST", "/api/auth/setup", object{"code": again, "name": "Second", "email": "second@example.test", "password": password})
		}
		// Nor do they restore a backup over the data, once there is a Root.
		for _, path := range []string{"/backups", "/check", "/restore"} {
			open().call(409, "POST", "/api/auth/setup"+path, object{"storage": object{"endpoint": "https://s3.example.test", "bucket": "kam", "accessKey": "k", "secretKey": "s"}})
		}
	})

	var casey string
	t.Run("a person chooses a password through a link that works once", func(t *testing.T) {
		link := token(owner.call(201, "POST", instance+"/people", object{"name": "Casey", "email": "Casey@Example.test", "username": "casey", "role": "admin"}))
		casey = text("SELECT id::text FROM people WHERE email='casey@example.test'")
		person := open()
		if got := person.call(200, "POST", "/api/auth/password-link", object{"token": link}); field(t, got, "name") != "Casey" {
			t.Fatal(got)
		}
		person.call(401, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		person.call(422, "POST", "/api/auth/password", object{"token": link, "password": "short"})
		person.call(204, "POST", "/api/auth/password", object{"token": link, "password": password})
		person.call(404, "POST", "/api/auth/password", object{"token": link, "password": password + "2"})
		for _, login := range []string{"casey", " CASEY@example.test "} {
			open().call(204, "POST", "/api/auth/login", object{"login": login, "password": password})
		}
		// A newer link ends an older one, and a late one does nothing.
		first := token(owner.call(200, "POST", instance+"/people/"+casey+"/password-link", nil))
		second := token(owner.call(200, "POST", instance+"/people/"+casey+"/password-link", nil))
		person.call(404, "POST", "/api/auth/password", object{"token": first, "password": password})
		exec("UPDATE password_links SET expires_at=now()")
		person.call(404, "POST", "/api/auth/password", object{"token": second, "password": password})
	})

	signedIn := func(login string) *browser {
		t.Helper()
		b := open()
		b.call(204, "POST", "/api/auth/login", object{"login": login, "password": password})
		return b
	}

	roleID := ""
	addPerson := func(name, role string) string {
		t.Helper()
		owner.call(201, "POST", instance+"/people", object{"name": name, "email": name + "@example.test", "role": role})
		hash, _ := auth.HashPassword(password)
		exec("UPDATE people SET password_hash=$1 WHERE email=$2", hash, name+"@example.test")
		return text("SELECT id::text FROM people WHERE email=$1", name+"@example.test")
	}

	t.Run("a role opens only what it allows", func(t *testing.T) {
		save := object{"kind": "instance", "name": "Helper", "permissions": []string{"people.manage", "wiki.write"}}
		roleID = field(t, owner.call(200, "POST", instance+"/roles", save), "id")
		addPerson("harper", roleID)
		addPerson("norole", "")
		none, member, helper, admin := signedIn("norole@example.test"), signedIn("harper@example.test"), signedIn("harper@example.test"), signedIn("casey")
		exec("UPDATE person_roles SET role='member' WHERE person_id=(SELECT id FROM people WHERE email='harper@example.test')")
		if got := none.call(200, "GET", "/api/me", nil); field(t, got, "role") != "" {
			t.Fatal(got)
		}
		none.call(404, "GET", "/api/v1/wiki", nil)
		open().call(401, "GET", instance+"/roles", nil)
		for _, path := range []string{"/people", "/machines", "/email", "/history", "/providers", "/rules"} {
			none.call(403, "GET", instance+path, nil)
			member.call(403, "GET", instance+path, nil)
			owner.call(200, "GET", instance+path, nil)
		}
		member.call(403, "GET", "/api/v1/pilot/settings", nil)
		member.call(403, "GET", "/api/v1/integrations/github", nil)
		for _, path := range []string{"/people", "/machines", "/email", "/history"} {
			admin.call(200, "GET", instance+path, nil)
		}
		for _, path := range []string{"/providers", "/rules"} {
			admin.call(403, "GET", instance+path, nil)
			admin.call(403, "POST", instance+path, object{})
		}
		exec("UPDATE person_roles SET role=$1 WHERE person_id=(SELECT id FROM people WHERE email='harper@example.test')", roleID)
		// Writing needs reading, so that came along.
		if got := field(t, helper.call(200, "GET", "/api/me", nil), "permissions"); !strings.Contains(got, "wiki.read") {
			t.Fatal(got)
		}
		helper.call(200, "GET", instance+"/people", nil)
		helper.call(403, "GET", instance+"/history", nil)
		helper.call(403, "POST", "/api/v1/projects", object{"key": "HELP", "name": "Help"})
	})

	t.Run("nobody gives or takes over more than they have", func(t *testing.T) {
		helper, admin := signedIn("harper@example.test"), signedIn("casey")
		root := text("SELECT id::text FROM people WHERE email='root@example.test'")
		harper := text("SELECT id::text FROM people WHERE email='harper@example.test'")
		extra := addPerson("extra", "")
		for _, who := range []struct {
			b      *browser
			target string
		}{{helper, root}, {helper, casey}, {admin, root}} {
			for _, action := range []string{"/password-link", "/two-step-off", "/sign-out", "/role", "/deactivate"} {
				who.b.call(409, "POST", instance+"/people/"+who.target+action, object{"role": "viewer"})
			}
			who.b.call(409, "POST", instance+"/people/"+who.target, object{"name": "Taken", "email": "taken@example.test"})
		}
		helper.call(409, "POST", instance+"/people/"+extra+"/role", object{"role": "admin"})
		helper.call(409, "POST", instance+"/people/"+harper+"/role", object{"role": "admin"})
		helper.call(409, "POST", instance+"/people", object{"name": "New", "email": "new@example.test", "role": "member"})
		helper.call(204, "POST", instance+"/people/"+extra+"/role", object{"role": roleID})
		helper.call(403, "POST", instance+"/people/"+extra+"/delete", object{})
		helper.call(403, "POST", instance+"/roles", object{"kind": "instance", "name": "Mine", "permissions": []string{"wiki.read"}})
		admin.call(409, "POST", instance+"/people/"+extra+"/role", object{"role": "root"})
		admin.call(403, "POST", instance+"/people/"+extra+"/delete", object{})
		admin.call(409, "POST", instance+"/roles", object{"kind": "instance", "name": "More", "permissions": []string{"people.delete"}})
		for _, wrong := range []object{{"kind": "instance", "name": "All", "permissions": []string{"*"}}, {"kind": "project", "name": "Wide", "permissions": []string{"people.manage"}}, {"kind": "project", "name": "Empty"}, {"kind": "instance", "name": " "}} {
			owner.call(422, "POST", instance+"/roles", wrong)
		}
		if body := owner.call(422, "POST", instance+"/roles", object{"kind": "project", "name": " "}); !strings.Contains(body, `"pointer":"#/name"`) || !strings.Contains(body, `"pointer":"#/permissions"`) {
			t.Fatalf("a role with two wrong fields does not name both: %s", body)
		}
		// A machine account's key opens everything its role allows, so it counts the same.
		strong := field(t, owner.call(201, "POST", instance+"/machines", object{"name": "Strong", "permissions": []string{"people.manage"}}), "id")
		appsRole := field(t, owner.call(200, "POST", instance+"/roles", object{"kind": "instance", "name": "Integrations only", "permissions": []string{"integrations.manage"}}), "id")
		owner.call(204, "POST", instance+"/people/"+extra+"/role", object{"role": appsRole})
		apps := signedIn("extra@example.test")
		apps.call(409, "POST", instance+"/machines/key", object{"id": strong})
		apps.call(409, "POST", instance+"/machines/key/remove", object{"id": strong})
		apps.call(409, "POST", instance+"/machines/remove", object{"id": strong})
		apps.call(409, "POST", instance+"/machines", object{"name": "Mine", "permissions": []string{"wiki.read"}})
		// One that can do no more than they can, they may make and remove.
		same := field(t, apps.call(201, "POST", instance+"/machines", object{"name": "Same", "permissions": []string{"integrations.manage"}}), "id")
		apps.call(204, "POST", instance+"/machines/remove", object{"id": same})
		owner.call(422, "POST", instance+"/machines", object{"name": "Root", "permissions": []string{"*"}})
		owner.call(422, "POST", instance+"/machines", object{"name": " ", "permissions": []string{"wiki.read"}})
		// What it may do can change later, within the same limits.
		machine := object{"id": strong, "name": "Strong", "permissions": []string{"wiki.read"}}
		owner.call(204, "POST", instance+"/machines", machine)
		apps.call(409, "POST", instance+"/machines", machine)
		owner.call(204, "POST", instance+"/machines/remove", object{"id": strong})
		// Root itself, and roles that someone has, stay.
		for _, kept := range []object{{"kind": "instance", "id": "root"}, {"kind": "project", "id": "admin"}, {"kind": "instance", "id": appsRole}} {
			owner.call(409, "POST", instance+"/roles/remove", kept)
		}
		owner.call(409, "POST", instance+"/roles", object{"kind": "instance", "id": "root", "name": "Less", "permissions": []string{"wiki.read"}})
		owner.call(204, "POST", instance+"/people/"+extra+"/role", object{"role": ""})
		owner.call(204, "POST", instance+"/roles/remove", object{"kind": "instance", "id": appsRole})
		apps.call(403, "GET", instance+"/machines", nil)
		// The only Root stays, and stays able to sign in.
		owner.call(409, "POST", instance+"/people/"+root+"/role", object{"role": "admin"})
		owner.call(409, "POST", instance+"/people/"+root+"/deactivate", object{})
		owner.call(204, "POST", instance+"/people/"+extra+"/role", object{"role": "root"})
		owner.call(204, "POST", instance+"/people/"+extra+"/role", object{"role": "viewer"})
	})

	t.Run("a project role counts in its project", func(t *testing.T) {
		const projects = "/api/v1/projects"
		owner.call(201, "POST", projects, object{"key": "ROLE", "name": "Roles"})
		commenter := field(t, owner.call(200, "POST", instance+"/roles", object{"kind": "project", "name": "Commenter", "permissions": []string{"comments.write"}}), "id")
		owner.call(204, "POST", projects+"/ROLE/members", object{"email": "extra@example.test", "role": commenter})
		owner.call(400, "POST", projects+"/ROLE/members", object{"email": "extra@example.test", "role": "nothing"})
		b := signedIn("extra@example.test")
		board := b.call(200, "GET", projects+"/ROLE/board", nil)
		if field(t, board, "canEdit") != "false" || field(t, board, "canComment") != "true" || field(t, board, "canManageMembers") != "false" {
			t.Fatal(board)
		}
		exec("INSERT INTO work_items(project_id,number,title,state_id,created_by) SELECT p.id,1,'First',(SELECT id FROM project_states WHERE project_id=p.id ORDER BY position LIMIT 1),u.id FROM projects p,people u WHERE p.key='ROLE' AND u.email='root@example.test'")
		item := text("SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='ROLE'")
		b.call(201, "POST", projects+"/ROLE/items/"+item+"/comments", object{"body": "I can say this"})
		if res := b.send("POST", projects+"/ROLE/items/"+item+"/assignees", object{"personId": casey, "selected": true}); res.Code < 400 {
			t.Fatal("a commenter changed an item", res.Code)
		}
		// Someone who manages members gives no more than they can do themselves.
		keeper := field(t, owner.call(200, "POST", instance+"/roles", object{"kind": "project", "name": "Keeper", "permissions": []string{"members.manage"}}), "id")
		owner.call(204, "POST", projects+"/ROLE/members", object{"email": "extra@example.test", "role": keeper})
		b.call(404, "POST", projects+"/ROLE/members", object{"email": "harper@example.test", "role": "admin"})
		b.call(204, "POST", projects+"/ROLE/members", object{"email": "harper@example.test", "role": "viewer"})
		owner.call(204, "POST", projects+"/ROLE/members", object{"email": "harper@example.test", "role": "admin"})
		b.call(404, "POST", projects+"/ROLE/members", object{"email": "harper@example.test", "role": "viewer"})
		b.call(404, "POST", projects+"/ROLE/members/remove", object{"email": "harper@example.test"})
		owner.call(204, "POST", projects+"/ROLE/members/remove", object{"email": "harper@example.test"})
		if got := b.call(200, "GET", projects+"/ROLE/members", nil); !strings.Contains(got, "harper@example.test") || strings.Contains(strings.Split(got, `"others"`)[0], "harper") && strings.HasPrefix(got, `{"members"`) {
			t.Fatal(got)
		}
		owner.call(409, "POST", instance+"/roles/remove", object{"kind": "project", "id": keeper})
		owner.call(204, "POST", instance+"/roles/remove", object{"kind": "project", "id": commenter})
		// An admin works in every project without being added.
		if got := signedIn("casey").call(200, "GET", projects+"/ROLE/board", nil); field(t, got, "canManage") != "true" {
			t.Fatal(got)
		}
	})

	t.Run("an account is deactivated, deleted and made anonymous", func(t *testing.T) {
		const email = "leaving@example.test"
		const projects = "/api/v1/projects"
		id := addPerson("leaving", "member")
		exec("UPDATE people SET username='leaver' WHERE id=$1", id)
		b := signedIn(email)
		b.call(201, "POST", "/api/v1/wiki", object{"title": "Kept", "body": "Their work"})
		owner.call(204, "POST", projects+"/ROLE/members", object{"email": email, "role": "member"})
		owner.call(204, "POST", projects+"/ROLE/members", object{"email": "casey@example.test", "role": "member"})
		item := text("SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='ROLE'")
		exec("INSERT INTO item_assignees(item_id,person_id) VALUES($1,$2)", item, id)
		owner.call(201, "POST", projects+"/ROLE/items/"+item+"/comments", object{"body": "Ask [@leaving](person:" + id + ") and [@casey](person:" + casey + ")"})
		mention := "Ask [@leaving](person:" + id + ")"
		var earlier, current struct{ ID string }
		if err := json.Unmarshal([]byte(owner.call(201, "POST", "/api/v1/wiki", object{"title": "Earlier", "body": mention})), &earlier); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(owner.call(201, "POST", "/api/v1/wiki", object{"title": "Current", "body": mention})), &current); err != nil {
			t.Fatal(err)
		}
		exec("UPDATE wiki_pages SET body='Nobody now',revision=revision+1 WHERE id=$1", earlier.ID)
		exec(`INSERT INTO wiki_drafts(page_id,revision) SELECT id,revision FROM wiki_pages WHERE id IN ($1,$2)`, earlier.ID, current.ID)
		exec(`INSERT INTO wiki_draft_steps(draft,data) SELECT d.id,convert_to(CASE WHEN d.page_id=$1 THEN 'Ask '||$2 ELSE 'Nobody' END,'UTF8') FROM wiki_drafts d WHERE d.page_id IN ($1,$3)`, current.ID, id, earlier.ID)
		exec("INSERT INTO sign_in_identities(issuer,subject,person_id) VALUES('https://old.example.test','gone',$1)", id)
		exec("INSERT INTO github_app_registration_states(actor_id,state_hash,organization,expires_at) VALUES ($1,'\\x00','',now()+interval '1 hour')", id)
		owner.call(409, "POST", instance+"/people/"+id+"/delete", object{})
		if got := field(t, owner.call(200, "POST", instance+"/people/"+id+"/deactivate", object{"handTo": casey}), "moved"); got != "1" {
			t.Fatal("moved", got)
		}
		if got := text("SELECT string_agg(person_id::text,',') FROM item_assignees WHERE item_id=$1", item); got != casey {
			t.Fatal("not handed over", got)
		}
		b.call(401, "GET", "/api/me", nil)
		// Away is not gone.
		owner.call(204, "POST", instance+"/people/"+id+"/activate", object{})
		signedIn(email)
		owner.call(200, "POST", instance+"/people/"+id+"/deactivate", object{})
		owner.call(409, "POST", instance+"/people/"+id+"/anonymize", object{})
		owner.call(204, "POST", instance+"/people/"+id+"/delete", object{})
		if got := text("SELECT count(*) FROM github_app_registration_states WHERE actor_id=$1", id); got != "0" {
			t.Fatal("GitHub keeps what a deleted person started", got)
		}
		for _, action := range []string{"/delete", "/activate", "/password-link"} {
			owner.call(409, "POST", instance+"/people/"+id+action, object{})
		}
		owner.call(409, "POST", instance+"/people/"+id+"/role", object{"role": "member"})
		if got := text("SELECT name||' '||username||' '||(password_hash IS NULL)||' '||(SELECT count(*) FROM sign_in_identities WHERE person_id=p.id)||(SELECT count(*) FROM project_members WHERE person_id=p.id)||(SELECT count(*) FROM person_roles WHERE person_id=p.id)||(SELECT count(*) FROM inbox_entries WHERE recipient_id=p.id) FROM people p WHERE id=$1", id); got != "leaving leaver true 0000" {
			t.Fatal(got)
		}
		if got := owner.call(200, "GET", instance+"/people", nil) + owner.call(200, "GET", instance+"/history", nil); strings.Contains(got, email) || strings.Contains(got, "deleted.invalid") {
			t.Fatal("the address is still there", got)
		}
		if got := text("SELECT p.name FROM wiki_pages w JOIN people p ON p.id=w.created_by WHERE w.title='Kept'"); got != "leaving" {
			t.Fatal(got)
		}
		// The address is free again, for an account that starts with nothing.
		if addPerson("leaving", "viewer") == id {
			t.Fatal("the old account came back")
		}
		owner.call(204, "POST", instance+"/people/"+id+"/anonymize", object{})
		// Their name is gone from every text of the pages, and a draft that names them is discarded. Others stay.
		for _, page := range []string{earlier.ID, current.ID} {
			for _, revision := range []string{"1", "2"} {
				if revision == "2" && page == current.ID {
					continue
				}
				if got := field(t, owner.call(200, "GET", "/api/v1/wiki/"+page+"/versions/"+revision, nil), "body"); strings.Contains(got, "leaving") || !strings.Contains(got, "[@Former user](person:"+id+")") && got != "Nobody now" {
					t.Fatal("the wiki history still names them:", got)
				}
			}
		}
		if got := text("SELECT string_agg(w.title,',') FROM wiki_drafts d JOIN wiki_pages w ON w.id=d.page_id WHERE d.page_id IN ($1,$2)", earlier.ID, current.ID); got != "Earlier" {
			t.Fatal("drafts left:", got)
		}
		if got := text("SELECT name||' '||coalesce(username,'none')||' '||(SELECT body FROM item_comments WHERE item_id=$2 AND body LIKE 'Ask %') FROM people WHERE id=$1", id, item); got != "Former user none Ask [@Former user](person:"+id+") and [@casey](person:"+casey+")" {
			t.Fatal(got)
		}
	})

	t.Run("switching off an account ends its sessions", func(t *testing.T) {
		person, other := signedIn("casey"), signedIn("casey")
		owner.call(204, "POST", instance+"/people/"+casey+"/sign-out", nil)
		person.call(401, "GET", "/api/me", nil)
		person = signedIn("casey")
		link := token(owner.call(200, "POST", instance+"/people/"+casey+"/password-link", nil))
		owner.call(200, "POST", instance+"/people/"+casey+"/deactivate", object{})
		person.call(401, "GET", "/api/me", nil)
		other.call(401, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		other.call(404, "POST", "/api/auth/password-link", object{"token": link})
		other.call(404, "POST", "/api/auth/password", object{"token": link, "password": password})
		owner.call(204, "POST", instance+"/people/"+casey+"/activate", object{})
	})

	t.Run("one way to sign in stays on", func(t *testing.T) {
		owner.call(409, "POST", instance+"/rules", object{"passwordLogin": false})
		if text("SELECT password_login::text FROM instance_settings") != "true" {
			t.Fatal("a refused change was saved")
		}
	})

	t.Run("a person can add a second step", func(t *testing.T) {
		exec("DELETE FROM sign_in_attempts")
		person := signedIn("casey")
		// Signing in counts as a proof for ten minutes; after that it has to be shown again.
		person.call(200, "POST", "/api/two-step/setup", object{})
		exec("UPDATE oauth_grants SET created_at=now()-interval '11 minutes' WHERE person_id=(SELECT id FROM people WHERE username='casey')")
		person.call(403, "POST", "/api/two-step/setup", object{})
		person.call(403, "POST", "/api/two-step/prove", object{"password": "not the password"})
		person.call(204, "POST", "/api/two-step/prove", object{"password": password})
		recovery := setUpPhone(person, "/api/two-step", "casey")
		person.call(409, "POST", "/api/two-step/setup", object{})
		if got := person.call(200, "GET", "/api/two-step", nil); field(t, got, "on") != "true" || field(t, got, "recoveryLeft") != "10" {
			t.Fatal(got)
		}
		login := func() *browser {
			t.Helper()
			b := open()
			if next := field(t, b.call(200, "POST", "/api/auth/login", object{"login": "casey", "password": password}), "next"); next != "code" {
				t.Fatal(next)
			}
			b.call(401, "GET", "/api/me", nil)
			return b
		}
		b := login()
		used := code("casey")
		b.call(403, "POST", "/api/auth/step/code", object{"code": "123"})
		b.call(409, "POST", "/api/auth/step/setup", nil)
		b.call(204, "POST", "/api/auth/step/code", object{"code": used[:3] + " " + used[3:]})
		b.call(200, "GET", "/api/me", nil)
		b.call(401, "POST", "/api/auth/step/code", object{"code": used})
		// The same code does not work a second time.
		b = login()
		b.call(403, "POST", "/api/auth/step/code", object{"code": used})
		b.call(204, "POST", "/api/auth/step/code", object{"code": strings.ToUpper(fmt.Sprint(recovery[0]))})
		login().call(403, "POST", "/api/auth/step/code", object{"code": recovery[0]})
		b = login()
		exec("UPDATE sign_in_steps SET expires_at=now()")
		b.call(401, "POST", "/api/auth/step/code", object{"code": code("casey")})
		b = login()
		exec("DELETE FROM sign_in_attempts")
		for i := range 10 {
			b.address = fmt.Sprintf("203.0.113.%d", i)
			b.call(403, "POST", "/api/auth/step/code", object{"code": "000000"})
		}
		b.address = "203.0.113.99"
		b.call(429, "POST", "/api/auth/step/code", object{"code": code("casey")})
		exec("DELETE FROM sign_in_attempts")

		rules := object{"passwordLogin": true, "twoStepRequired": true, "rootTwoStep": true}
		owner.call(204, "POST", instance+"/rules", rules)
		person.call(409, "POST", "/api/two-step/remove", object{"kind": "app"})
		rules["twoStepRequired"] = false
		owner.call(204, "POST", instance+"/rules", rules)
		// With a second step, the password is no proof any more.
		exec("UPDATE oauth_grants SET created_at=now()-interval '11 minutes',proved_at=now()-interval '11 minutes'")
		person.call(403, "POST", "/api/two-step/remove", object{"kind": "app"})
		person.call(403, "POST", "/api/two-step/prove", object{"password": password})
		person.call(403, "POST", "/api/two-step/prove", object{"code": "000000"})
		person.call(204, "POST", "/api/two-step/prove", object{"code": code("casey")})
		person.call(204, "POST", "/api/two-step/remove", object{"kind": "app"})
		signedIn("casey")

		rules["twoStepRequired"] = true
		owner.call(204, "POST", instance+"/rules", rules)
		b = open()
		if next := field(t, b.call(200, "POST", "/api/auth/login", object{"login": "casey", "password": password}), "next"); next != "setup" {
			t.Fatal(next)
		}
		b.call(409, "POST", "/api/auth/step/code", object{"code": ""})
		setUpPhone(b, "/api/auth/step", "casey")
		b.call(200, "GET", "/api/me", nil)
		rules["twoStepRequired"] = false
		owner.call(204, "POST", instance+"/rules", rules)

		// An owner helps someone who lost the phone.
		owner.call(204, "POST", instance+"/people/"+casey+"/two-step-off", nil)
		b.call(401, "GET", "/api/me", nil)
		signedIn("casey")

		// Root needs it on its own, until that is switched off.
		owner.call(204, "POST", instance+"/people/"+casey+"/role", object{"role": "root"})
		b = open()
		if next := field(t, b.call(200, "POST", "/api/auth/login", object{"login": "casey", "password": password}), "next"); next != "setup" {
			t.Fatal(next)
		}
		rules["rootTwoStep"] = false
		owner.call(204, "POST", instance+"/rules", rules)
		signedIn("casey")
		rules["rootTwoStep"] = true
		owner.call(204, "POST", instance+"/rules", rules)
		owner.call(204, "POST", instance+"/people/"+casey+"/role", object{"role": "member"})
	})

	t.Run("several second steps", func(t *testing.T) {
		exec("DELETE FROM sign_in_attempts")
		rules := func(want int, more object) {
			t.Helper()
			all := object{"passwordLogin": true}
			maps.Copy(all, more)
			owner.call(want, "POST", instance+"/rules", all)
		}
		rules(409, object{"stepApp": false})
		rules(409, object{"stepEmail": true})
		mails := make(chan email.Message, 9)
		s.Email = testMailer(func(m email.Message) error { mails <- m; return nil })
		old, origin := handler, s.Origin
		handler = core.Handler(s)
		owner.handler = handler
		defer func() { handler, owner.handler, s.Email, s.Origin = old, old, nil, origin }()
		// The first sign-in is greeted once, and never again.
		var fresh uuid.UUID
		if err := db.QueryRow(ctx, "INSERT INTO people(email,name) VALUES('fresh@example.test','Fresh') RETURNING id").Scan(&fresh); err != nil {
			t.Fatal(err)
		}
		accounts.NewService(&s).Welcome(ctx, fresh)
		accounts.NewService(&s).Welcome(ctx, fresh)
		if welcome := <-mails; welcome.To != "fresh@example.test" || !strings.HasPrefix(welcome.Subject, "Welcome to ") || !strings.Contains(welcome.HTML, "Welcome to ") || len(mails) != 0 {
			t.Fatalf("the welcome: %q to %s, and %d more", welcome.Subject, welcome.To, len(mails))
		}
		exec("DELETE FROM people WHERE id=$1", fresh)
		rules(204, object{"stepEmail": true})
		// Browsers refuse passkeys for a bare number.
		s.Origin = "http://127.0.0.1:5181"
		if accounts.NewService(&s).PasskeysWork() {
			t.Fatal("passkeys cannot work there")
		}
		s.Origin = "http://localhost:5181"
		if !accounts.NewService(&s).PasskeysWork() {
			t.Fatal("passkeys work on localhost")
		}
		s.Origin = origin

		newest := func() string {
			t.Helper()
			for {
				select {
				case m := <-mails:
					// A notice of a changed second step comes on its own.
					if !strings.Contains(m.Text, "Security notice") {
						return m.Subject[:6]
					}
				case <-time.After(3 * time.Second):
					t.Fatal("no email")
				}
			}
		}
		waited := func() { exec("UPDATE two_step_challenges SET created_at=now()-interval '1 minute'") }
		person := signedIn("casey")
		person.call(204, "POST", "/api/two-step/prove", object{"password": password})
		person.call(204, "POST", "/api/two-step/email", object{})
		person.call(429, "POST", "/api/two-step/email", object{})
		first := newest()
		waited()
		person.call(204, "POST", "/api/two-step/email", object{})
		second := newest()
		if first != second {
			person.call(403, "POST", "/api/two-step/confirm", object{"kind": "email", "code": first})
		}
		var made struct{ Recovery []any }
		if err := json.Unmarshal([]byte(person.call(200, "POST", "/api/two-step/confirm", object{"kind": "email", "code": second})), &made); err != nil || len(made.Recovery) != 10 {
			t.Fatal(err, made)
		}
		// A second one keeps the recovery codes, and the choice comes first.
		kept := person.call(200, "POST", "/api/two-step/setup", object{})
		secret, _ := base32.StdEncoding.DecodeString(field(t, kept, "key"))
		phone["casey"] = secret
		if got := field(t, person.call(200, "POST", "/api/two-step/confirm", object{"code": code("casey")}), "recovery"); got != "[]" {
			t.Fatal(got)
		}
		person.call(204, "POST", "/api/two-step/prefer", object{"kind": "email"})
		person.call(422, "POST", "/api/two-step/prefer", object{"kind": "passkey"})
		login := func() (*browser, string) {
			t.Helper()
			b := open()
			return b, b.call(200, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		}
		b, got := login()
		if field(t, got, "methods") != "[email app]" || !strings.Contains(got, "c•••@example.test") {
			t.Fatal(got)
		}
		// With the password alone, nobody adds a step of their own.
		b.call(409, "POST", "/api/auth/step/setup", object{})
		b.call(409, "POST", "/api/auth/step/passkey/new", object{})
		b.call(404, "POST", "/api/auth/step/passkey", object{})
		b.call(204, "POST", "/api/auth/step/email", object{})
		sent := newest()
		b.call(403, "POST", "/api/auth/step/code", object{"kind": "app", "code": sent})
		b.call(204, "POST", "/api/auth/step/code", object{"kind": "email", "code": sent})
		b.call(200, "GET", "/api/me", nil)
		b, _ = login()
		b.call(403, "POST", "/api/auth/step/code", object{"kind": "email", "code": sent})
		b.call(204, "POST", "/api/auth/step/code", object{"kind": "app", "code": code("casey")})

		// A link by email is too little for someone whose second step comes by email as well.
		open().call(204, "POST", "/api/auth/forgot", object{"login": "casey"})
		mail := <-mails
		_, link, _ := strings.Cut(strings.Fields(mail.Text[strings.Index(mail.Text, s.Origin):])[0], "#")
		if got := open().call(200, "POST", "/api/auth/password-link", object{"token": link}); field(t, got, "code") != "true" || field(t, got, "app") != "true" {
			t.Fatal(got)
		}
		open().call(403, "POST", "/api/auth/password", object{"token": link, "password": password})
		open().call(204, "POST", "/api/auth/password", object{"token": link, "password": password, "code": made.Recovery[0]})

		// Switched off for everyone: the app still works alone, and without any a new one has to be set up.
		rules(204, object{"stepEmail": false})
		b, got = login()
		if field(t, got, "methods") != "[app]" {
			t.Fatal(got)
		}
		b.call(403, "POST", "/api/auth/step/code", object{"kind": "email", "code": sent})
		exec("UPDATE two_steps SET confirmed=false,sealed_secret=NULL WHERE person_id=$1", casey)
		b, got = login()
		if field(t, got, "next") != "setup" || field(t, got, "methods") != "[app]" {
			t.Fatal(got)
		}
		setUpPhone(b, "/api/auth/step", "casey")
		owner.call(204, "POST", instance+"/people/"+casey+"/two-step-off", nil)
		if n := text("SELECT count(*)::text FROM two_steps WHERE person_id=$1", casey); n != "0" {
			t.Fatal("a reset should remove everything")
		}
		signedIn("casey")
		exec("DELETE FROM password_links")
		exec("DELETE FROM sign_in_attempts")
	})

	t.Run("a forgotten password is reset by email", func(t *testing.T) {
		exec("DELETE FROM sign_in_attempts")
		open().call(404, "POST", "/api/auth/forgot", object{"login": "casey"})
		mails, fail := make(chan email.Message, 9), error(nil)
		s.Email = testMailer(func(m email.Message) error { mails <- m; return fail })
		old := handler
		handler = core.Handler(s)
		owner.handler = handler
		defer func() { handler, owner.handler, s.Email = old, old, nil }()
		if field(t, open().call(200, "GET", "/api/auth/options", nil), "reset") != "true" {
			t.Fatal("no reset offered")
		}
		given := token(owner.call(200, "POST", instance+"/people/"+casey+"/password-link", nil))
		ask := func(login string) { t.Helper(); open().call(204, "POST", "/api/auth/forgot", object{"login": login}) }
		ask("nobody@example.test")
		ask("Casey")
		mail := <-mails
		_, link, _ := strings.Cut(strings.Fields(mail.Text[strings.Index(mail.Text, s.Origin):])[0], "#")
		if mail.To != "casey@example.test" || link == "" {
			t.Fatal(mail)
		}
		// A second message has to wait, and asking does not end a link that an owner made.
		ask("casey@example.test")
		open().call(200, "POST", "/api/auth/password-link", object{"token": given})
		person := signedIn("casey")
		open().call(204, "POST", "/api/auth/password", object{"token": link, "password": "a new long password"})
		// Whoever had a password hears that it changed.
		if told := <-mails; told.To != "casey@example.test" || told.Subject != "Your kam password was changed" || !strings.Contains(told.Text, "Security notice") {
			t.Fatal(told)
		}
		person.call(401, "GET", "/api/me", nil)
		open().call(404, "POST", "/api/auth/password-link", object{"token": given})
		open().call(401, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		open().call(204, "POST", "/api/auth/login", object{"login": "casey", "password": "a new long password"})
		hash, _ := auth.HashPassword(password)
		exec("UPDATE people SET password_hash=$1 WHERE id=$2", hash, casey)
		// Someone who only uses a provider gets no password this way.
		exec("INSERT INTO people(email,name,password_allowed) VALUES('only@example.test','Only provider',false)")
		exec("INSERT INTO sign_in_identities(issuer,subject,person_id) SELECT 'https://id.example.test','x',id FROM people WHERE email='only@example.test'")
		for _, login := range []string{"only@example.test", "nobody@example.test"} {
			if err := accounts.NewService(&s).SendReset(ctx, login); err != nil {
				t.Fatal(err)
			}
		}
		if len(mails) != 0 {
			t.Fatal("sent a message it should not", <-mails)
		}
		// An admin sends one: only the person gets the link, it ends earlier ones, and a failure is said.
		byAdmin := instance + "/people/" + casey + "/password-link/email"
		given = token(owner.call(200, "POST", instance+"/people/"+casey+"/password-link", nil))
		if got := owner.call(204, "POST", byAdmin, nil); got != "" {
			t.Fatal("the answer shows something:", got)
		}
		mail = <-mails
		_, link, _ = strings.Cut(strings.Fields(mail.Text[strings.Index(mail.Text, s.Origin):])[0], "#")
		if mail.To != "casey@example.test" || text("SELECT (by_email AND expires_at>now()+interval '23 hours')::text FROM password_links WHERE person_id=$1", casey) != "true" {
			t.Fatal(mail)
		}
		open().call(404, "POST", "/api/auth/password-link", object{"token": given})
		open().call(200, "POST", "/api/auth/password-link", object{"token": link})
		owner.call(409, "POST", instance+"/people/"+text("SELECT id::text FROM people WHERE email='only@example.test'")+"/password-link/email", nil)
		if len(mails) != 0 {
			t.Fatal("sent a message it should not", <-mails)
		}
		// Added with an invitation: the link is only in the message.
		invite := func(name string) object {
			return object{"name": name, "email": name + "@example.test", "role": "member", "invite": true}
		}
		if got := owner.call(201, "POST", instance+"/people", invite("ingrid")); field(t, got, "link") != "" || field(t, got, "emailFailed") != "false" {
			t.Fatal(got)
		}
		mail = <-mails
		_, link, _ = strings.Cut(strings.Fields(mail.Text[strings.Index(mail.Text, s.Origin):])[0], "#")
		if mail.To != "ingrid@example.test" {
			t.Fatal(mail)
		}
		open().call(204, "POST", "/api/auth/password", object{"token": link, "password": password})
		signedIn("ingrid@example.test")
		fail = errors.New("the relay refused it")
		owner.call(502, "POST", byAdmin, nil)
		<-mails
		// A message that fails still leaves an account, and a link to give another way.
		got := owner.call(201, "POST", instance+"/people", invite("ines"))
		<-mails
		if field(t, got, "emailFailed") != "true" {
			t.Fatal(got)
		}
		open().call(200, "POST", "/api/auth/password-link", object{"token": token(got)})
		exec("DELETE FROM password_links WHERE person_id IN (SELECT id FROM people WHERE email IN ('ingrid@example.test','ines@example.test'))")
		owner.call(502, "POST", instance+"/email/test", object{"to": "root@example.test"})
		if got := owner.call(200, "GET", instance+"/email", nil); !strings.Contains(got, "the relay refused it") {
			t.Fatal(got)
		}
		fail = nil
		owner.call(204, "POST", instance+"/email/test", object{"to": "root@example.test"})
		if got := owner.call(200, "GET", instance+"/email", nil); field(t, got, "failure") != "" {
			t.Fatal(got)
		}
	})
	t.Run("the last error of an integration stays until someone who manages it clears it", func(t *testing.T) {
		const path = instance + "/integration-errors"
		s.SaveIntegrationError(ctx, "anthropic", "Asking the model", errors.New("the limit is reached"))
		s.SaveIntegrationError(ctx, "sign-in:one", "Signing someone in", errors.New("the issuer is gone"))
		see := func(b *browser, want ...string) {
			t.Helper()
			got := b.call(200, "GET", path, nil)
			for _, text := range []string{"the relay refused it", "the limit is reached", "the issuer is gone"} {
				if strings.Contains(got, text) != slices.Contains(want, text) {
					t.Fatalf("want %v, got %s", want, got)
				}
			}
		}
		manager, person := signedIn("casey"), signedIn("harper@example.test")
		exec("UPDATE person_roles SET role='admin' WHERE person_id=$1", casey)
		exec("UPDATE person_roles SET role='member' WHERE person_id=(SELECT id FROM people WHERE email='harper@example.test')")
		see(owner, "the relay refused it", "the limit is reached", "the issuer is gone")
		see(manager, "the relay refused it", "the limit is reached")
		see(person)
		open().call(401, "GET", path, nil)
		person.call(403, "POST", path+"/clear", object{"integration": "email"})
		manager.call(403, "POST", path+"/clear", object{"integration": "sign-in:one"})
		manager.call(204, "POST", path+"/clear", object{"integration": "anthropic"})
		see(owner, "the relay refused it", "the issuer is gone")
	})

	provider := newTestProvider(t)
	settings := object{"name": "Test provider", "issuer": provider.URL, "clientId": "kam", "secret": "provider secret", "scopes": "profile email", "rolesPath": "realm.roles", "enabled": true, "createPeople": true,
		"roles": []object{{"value": "leads", "role": "admin"}, {"value": "staff", "role": "member"}, {"value": "guests", "role": "viewer"}}}
	var providerID string
	save := func() {
		t.Helper()
		providerID = field(t, owner.call(200, "POST", instance+"/providers/"+providerID, settings), "id")
	}
	signIn := func(subject, email string, roles ...string) (*browser, string) {
		t.Helper()
		b := open()
		res := b.send("GET", "/api/auth/oidc/start/"+providerID, nil)
		to, err := url.Parse(res.Header().Get("Location"))
		if err != nil || to.Query().Get("code_challenge_method") != "S256" || to.Query().Get("redirect_uri") != "https://kam.example.test/api/auth/oidc/callback" {
			t.Fatal(res.Code, to, err)
		}
		provider.nonce = to.Query().Get("nonce")
		provider.claims = object{"sub": subject, "email": email, "email_verified": true, "name": "Person " + subject, "realm": object{"roles": roles}}
		return b, b.send("GET", "/api/auth/oidc/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location")
	}
	expect := func(want string, subject, email string, roles ...string) *browser {
		t.Helper()
		b, got := signIn(subject, email, roles...)
		if got != want {
			t.Fatalf("%s with %v: ended at %s, want %s", email, roles, got, want)
		}
		return b
	}
	role := func(email string) string {
		t.Helper()
		return text("SELECT coalesce((SELECT m.role FROM person_roles m JOIN people p ON p.id=m.person_id WHERE p.email=$1),'none')", email)
	}

	t.Run("a provider gives the roles in its table", func(t *testing.T) {
		providerID = ""
		providerID = field(t, owner.call(201, "POST", instance+"/providers", settings), "id")
		owner.call(204, "POST", instance+"/providers/"+providerID+"/test", nil)
		if got := owner.call(200, "GET", instance+"/providers", nil); strings.Contains(got, "provider secret") || !strings.Contains(got, `"hasSecret":true`) {
			t.Fatal(got)
		}
		if got := text("SELECT encode(sealed_secret,'escape') FROM sign_in_providers"); strings.Contains(got, "provider secret") {
			t.Fatal("the secret is readable in the database")
		}
		const email = "jordan@example.test"
		expect("/login?error=role", "1", email, "other", "Staff")
		if text("SELECT count(*)::text FROM people WHERE email=$1", email) != "0" {
			t.Fatal("made an account without a role")
		}
		b := expect("/", "1", email, "guests", "staff", "leads")
		b.call(200, "GET", "/api/me", nil)
		if role(email) != "admin" {
			t.Fatal("the first row should count", role(email))
		}
		expect("/", "1", email, "staff")
		if role(email) != "member" {
			t.Fatal("a lost role was kept")
		}
		jordan := text("SELECT id::text FROM people WHERE email=$1", email)
		// A role can be changed by hand. With sync, the next sign-in gives the role from the table again.
		owner.call(204, "POST", instance+"/people/"+jordan+"/role", object{"role": "admin"})
		if role(email) != "admin" {
			t.Fatal("a change by hand did not count", role(email))
		}
		if got := owner.call(200, "GET", instance+"/people", nil); !strings.Contains(got, `"kind":"oidc","name":"Test provider","syncs":true`) {
			t.Fatal(got)
		}
		expect("/", "1", email, "staff")
		if role(email) != "member" {
			t.Fatal("sync did not set the role again", role(email))
		}
		if got := b.call(200, "GET", "/api/sign-in-providers", nil); !strings.Contains(got, `"name":"Test provider","kind":"oidc","enabled":true`) {
			t.Fatal(got)
		}
		// Without sync, the table only gives a first role.
		settings["syncRoles"] = false
		save()
		owner.call(204, "POST", instance+"/people/"+jordan+"/role", object{"role": "viewer"})
		expect("/", "1", email, "leads")
		expect("/", "1", email)
		if role(email) != "viewer" {
			t.Fatal("a role was changed without sync", role(email))
		}
		owner.call(204, "POST", instance+"/people/"+jordan+"/role", object{"role": ""})
		expect("/", "1", email, "staff")
		if role(email) != "member" {
			t.Fatal("no first role without sync", role(email))
		}
		settings["syncRoles"] = true
		save()
		// Root is the exception. It is given by hand and no table takes it away.
		owner.call(204, "POST", instance+"/people/"+jordan+"/role", object{"role": "root"})
		expect("/", "1", email)
		if role(email) != "root" {
			t.Fatal("a table changed Root")
		}
		owner.call(204, "POST", instance+"/people/"+jordan+"/role", object{"role": "viewer"})
		expect("/", "1", email, "staff")
		settings["roles"] = append(settings["roles"].([]object), object{"value": "boss", "role": "root"})
		owner.call(400, "POST", instance+"/providers/"+providerID, settings)
		settings["roles"] = settings["roles"].([]object)[:3]
		expect("/login?error=role", "1", email)
		if role(email) != "none" {
			t.Fatal("roles stayed after the provider took them away")
		}
	})

	t.Run("roles and address can come from the user info", func(t *testing.T) {
		b := open()
		to, _ := url.Parse(b.send("GET", "/api/auth/oidc/start/"+providerID, nil).Header().Get("Location"))
		provider.nonce, provider.claims = to.Query().Get("nonce"), object{"sub": "7"}
		provider.userInfo = object{"sub": "8", "email": "robin@example.test", "email_verified": true, "realm": object{"roles": "staff"}}
		path := "/api/auth/oidc/callback?code=x&state=" + url.QueryEscape(to.Query().Get("state"))
		cookies := slices.Clone(b.cookies)
		if got := b.send("GET", path, nil).Header().Get("Location"); got != "/login?error=sso" {
			t.Fatal("an answer about someone else was used:", got)
		}
		b.cookies, provider.userInfo["sub"] = cookies, "7"
		if got := b.send("GET", path, nil).Header().Get("Location"); got != "/" || role("robin@example.test") != "member" {
			t.Fatal(got)
		}
		provider.userInfo = nil
	})

	t.Run("a provider cannot take over an account", func(t *testing.T) {
		b, to := open(), (*url.URL)(nil)
		to, _ = url.Parse(b.send("GET", "/api/auth/oidc/start/"+providerID, nil).Header().Get("Location"))
		provider.nonce, provider.claims = to.Query().Get("nonce"), object{"sub": "2", "email": "casey@example.test", "realm": object{"roles": []string{"staff"}}}
		if got := b.send("GET", "/api/auth/oidc/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location"); got != "/login?error=email" {
			t.Fatal("an unchecked address was trusted:", got)
		}
		// The same address only offers to link: nothing is linked until that account signs in.
		linked := func() string {
			return text("SELECT count(*)::text FROM sign_in_identities WHERE subject='2'")
		}
		b = expect("/link-account", "2", "casey@example.test", "staff")
		if got := b.call(200, "GET", "/api/auth/pending-link", nil); !strings.Contains(got, `"name":"Casey"`) || !strings.Contains(got, `"password":true`) || strings.Contains(got, "casey@example.test") {
			t.Fatal(got)
		}
		if linked() != "0" || len(b.call(200, "GET", "/api/auth/pending-link", nil)) == 0 {
			t.Fatal("linked before the account was verified")
		}
		// Back drops the link, and signing in afterwards links nothing.
		b.call(204, "POST", "/api/auth/pending-link/cancel", nil)
		b.call(404, "GET", "/api/auth/pending-link", nil)
		b.call(204, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		// A link that waited too long is not used.
		b = expect("/link-account", "2", "casey@example.test", "staff")
		exec("UPDATE pending_sign_in_links SET expires_at=now()")
		b.call(404, "GET", "/api/auth/pending-link", nil)
		b.call(204, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		// Signing in as someone else links nothing to them.
		b = expect("/link-account", "2", "casey@example.test", "staff")
		b.call(204, "POST", "/api/auth/login", object{"login": "harper@example.test", "password": password})
		if linked() != "0" || text("SELECT count(*)::text FROM pending_sign_in_links") != "0" {
			t.Fatal("a link was kept or given to someone else")
		}
		// The account's own sign-in links it once, and says so in the history.
		b = expect("/link-account", "2", "casey@example.test", "staff")
		b.call(204, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		if text("SELECT person_id::text FROM sign_in_identities WHERE subject='2'") != casey {
			t.Fatal("not linked to the account")
		}
		if text("SELECT count(*)::text FROM instance_history WHERE subject_id=$1 AND action='Linked Test provider after verifying the account'", casey) != "1" {
			t.Fatal("the link is not in the history")
		}
		b.call(404, "GET", "/api/auth/pending-link", nil)
		expect("/", "2", "casey@example.test", "staff")
		settings["createPeople"] = false
		save()
		expect("/login?error=account", "3", "new@example.test", "staff")
		b = open()
		to, _ = url.Parse(b.send("GET", "/api/auth/oidc/start/"+providerID, nil).Header().Get("Location"))
		if got := b.send("GET", "/api/auth/oidc/callback?code=x&state=wrong", nil).Header().Get("Location"); got != "/login?error=sso" {
			t.Fatal(got)
		}
		b.send("GET", "/api/auth/oidc/start/"+providerID, nil)
		provider.nonce = "wrong"
		if got := b.send("GET", "/api/auth/oidc/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location"); got != "/login?error=sso" {
			t.Fatal(got)
		}
	})

	t.Run("a default role lets everyone in, and no table leaves roles to kam", func(t *testing.T) {
		settings["createPeople"] = true
		settings["roles"] = []object{{"value": "", "role": "viewer"}}
		save()
		expect("/", "4", "sam@example.test")
		if role("sam@example.test") != "viewer" {
			t.Fatal("no default role")
		}
		settings["roles"] = []object{}
		owner.call(422, "POST", instance+"/providers/"+providerID, settings)
		settings["createPeople"] = false
		save()
		expect("/", "4", "sam@example.test")
		if role("sam@example.test") != "viewer" {
			t.Fatal("a role was lost without a table")
		}
		// Even a provider saved before that rule creates nobody without a role.
		exec("UPDATE sign_in_providers SET create_people=true WHERE id=$1", providerID)
		expect("/login?error=role", "5", "alex@example.test")
		if text("SELECT count(*)::text FROM people WHERE email='alex@example.test'") != "0" {
			t.Fatal("an account without a role was created")
		}
		settings["createPeople"] = true
	})

	t.Run("signing out follows the provider both ways", func(t *testing.T) {
		settings["roles"] = []object{{"value": "", "role": "member"}}
		settings["signOutThere"] = true
		save()
		if got := owner.call(200, "GET", instance+"/providers", nil); !strings.Contains(got, `"backChannelUrl":"https://kam.example.test/api/auth/oidc/logout/`+providerID+`"`) || !strings.Contains(got, `"signOutThere":true`) {
			t.Fatal(got)
		}
		const email = "noor@example.test"
		provider.sid = "one"
		first := expect("/", "21", email)
		provider.sid = "two"
		second := expect("/", "21", email)
		provider.sid = ""
		third := expect("/", "21", email)
		logout := func(want int, claims object) {
			t.Helper()
			req := httptest.NewRequest("POST", "/api/auth/oidc/logout/"+providerID, strings.NewReader(url.Values{"logout_token": {provider.sign(t, claims)}}.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			res := httptest.NewRecorder()
			first.handler.ServeHTTP(res, req)
			if res.Code != want {
				t.Fatal(claims, res.Code, res.Body.String())
			}
		}
		event := object{"http://schemas.openid.net/event/backchannel-logout": object{}}
		logout(400, object{"sid": "one"})
		logout(400, object{"sid": "one", "events": event, "nonce": "x"})
		logout(400, object{"events": event})
		// By its session, only that one ends.
		logout(200, object{"sid": "one", "events": event})
		first.call(401, "GET", "/api/me", nil)
		second.call(200, "GET", "/api/me", nil)
		lee := expect("/", "22", "lee.other@example.test")
		logout(200, object{"sub": "21", "events": event})
		second.call(401, "GET", "/api/me", nil)
		third.call(401, "GET", "/api/me", nil)
		lee.call(200, "GET", "/api/me", nil)
		// The page knows to ask, and kam only stays at kam.
		if got := lee.call(200, "GET", "/api/me", nil); !strings.Contains(got, `"signOutAt":"Test provider"`) {
			t.Fatal(got)
		}
		lee.call(204, "POST", "/api/oauth/logout", object{"provider": false})
		// Both sends the browser to sign out there, with the ID token so the provider need not ask.
		lee = expect("/", "22", "lee.other@example.test")
		if text("SELECT count(*)::text FROM oauth_grants WHERE sealed_id_token IS NOT NULL AND position('eyJ' in encode(sealed_id_token,'escape'))=0") != "1" {
			t.Fatal("the ID token is not sealed")
		}
		to, err := url.Parse(field(t, lee.call(200, "POST", "/api/oauth/logout", object{"provider": true}), "to"))
		if err != nil || to.Path != "/logout" || to.Query().Get("client_id") != "kam" || to.Query().Get("post_logout_redirect_uri") != "https://kam.example.test/login" || strings.Count(to.Query().Get("id_token_hint"), ".") != 2 {
			t.Fatal(to, err)
		}
		settings["signOutThere"] = false
		save()
		lee = expect("/", "22", "lee.other@example.test")
		if got := lee.call(200, "GET", "/api/me", nil); !strings.Contains(got, `"signOutAt":""`) {
			t.Fatal(got)
		}
		if text("SELECT count(*)::text FROM oauth_grants WHERE sealed_id_token IS NOT NULL") != "0" {
			t.Fatal("an ID token was kept that is not needed")
		}
		lee.call(204, "POST", "/api/oauth/logout", object{"provider": true})
	})

	t.Run("a session follows the provider's session", func(t *testing.T) {
		settings["followSession"] = true
		save()
		b := expect("/", "23", "rae@example.test")
		if text("SELECT count(*)::text FROM oauth_grants g JOIN people p ON p.id=g.person_id WHERE p.email='rae@example.test' AND g.sealed_refresh_token IS NOT NULL AND position('refresh-' in encode(g.sealed_refresh_token,'escape'))=0") != "1" {
			t.Fatal("the refresh token is not kept sealed")
		}
		// renew is the page renewing its session, after it was clicked or not.
		renew := func(want int, used bool) {
			t.Helper()
			exec("UPDATE oauth_grants SET provider_checked_at=now()-interval '2 minutes'")
			req := httptest.NewRequest("POST", "/api/oauth/token", strings.NewReader("grant_type=refresh_token&client_id=web"))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", "https://kam.example.test")
			for _, cookie := range b.cookies {
				if strings.HasPrefix(req.URL.Path, cookie.Path) {
					req.AddCookie(cookie)
				}
			}
			if used {
				req.AddCookie(&http.Cookie{Name: "kam_used", Value: strconv.FormatInt(time.Now().Unix()-60, 10)})
			}
			res := httptest.NewRecorder()
			b.handler.ServeHTTP(res, req)
			if res.Code != want {
				t.Fatal(used, res.Code, res.Body.String())
			}
			for _, cookie := range res.Result().Cookies() {
				b.cookies = slices.DeleteFunc(b.cookies, func(old *http.Cookie) bool { return old.Name == cookie.Name && old.Path == cookie.Path })
				if cookie.MaxAge >= 0 {
					b.cookies = append(b.cookies, cookie)
				}
			}
		}
		refreshed, asked := provider.refreshed, provider.asked
		renew(200, true)
		renew(200, true)
		if provider.refreshed != refreshed+2 || provider.asked != asked {
			t.Fatal("not renewed at the provider", provider.refreshed-refreshed, provider.asked-asked)
		}
		// Not used: kam only asks, which keeps nothing alive.
		renew(200, false)
		if provider.refreshed != refreshed+2 || provider.asked != asked+1 {
			t.Fatal("renewed although nobody used the page")
		}
		// Asked again within a minute, the provider is left alone.
		req := func() { exec("UPDATE oauth_grants SET provider_checked_at=now()") }
		req()
		b.call(200, "GET", "/api/me", nil)
		// The session ended there: the next renewal ends it here, used or not.
		for token := range provider.refresh {
			provider.refresh[token] = false
		}
		renew(401, false)
		b.call(401, "GET", "/api/me", nil)
		b = expect("/", "23", "rae@example.test")
		for token := range provider.refresh {
			provider.refresh[token] = false
		}
		renew(401, true)
		// A renewal gives the role and the name from the provider, as signing in does. Without a role, the session ends.
		settings["roles"] = []object{{"value": "leads", "role": "admin"}, {"value": "staff", "role": "member"}}
		settings["syncName"] = true
		save()
		b = expect("/", "23", "rae@example.test", "leads")
		if role("rae@example.test") != "admin" {
			t.Fatal("no role at sign-in")
		}
		provider.claims["realm"] = object{"roles": []string{"staff"}}
		provider.claims["name"] = "Rae Renamed"
		renew(200, true)
		if role("rae@example.test") != "member" || text("SELECT name FROM people WHERE email='rae@example.test'") != "Rae Renamed" {
			t.Fatal("the renewal did not apply the role and name", role("rae@example.test"))
		}
		// Not used, nothing is read from the provider, so nothing changes.
		provider.claims["realm"] = object{"roles": []string{"leads"}}
		renew(200, false)
		if role("rae@example.test") != "member" {
			t.Fatal("a role changed without a renewal at the provider")
		}
		provider.claims["realm"] = object{"roles": []string{"other"}}
		renew(401, true)
		b.call(401, "GET", "/api/me", nil)
		if role("rae@example.test") != "none" {
			t.Fatal("the role the provider took away stayed", role("rae@example.test"))
		}
		settings["roles"] = []object{{"value": "", "role": "member"}}
		settings["syncName"] = false

		// Switched off, the provider is not asked, and no refresh token is kept.
		settings["followSession"] = false
		save()
		b = expect("/", "23", "rae@example.test")
		asked, refreshed = provider.asked, provider.refreshed
		renew(200, false)
		renew(200, true)
		if provider.asked != asked || provider.refreshed != refreshed || text("SELECT count(*)::text FROM oauth_grants WHERE sealed_refresh_token IS NOT NULL") != "0" {
			t.Fatal("followed while switched off")
		}
	})

	t.Run("a linked provider can be taken away, but not the last way in", func(t *testing.T) {
		settings["roles"] = []object{{"value": "", "role": "member"}}
		save()
		const email = "lee@example.test"
		lee := expect("/", "9", email)
		mine := lee.call(200, "GET", "/api/sign-in-providers", nil)
		if !strings.Contains(mine, `"name":"Test provider"`) || !strings.Contains(mine, `"password":false,"passwordAllowed":false,"passwordLogin":true`) {
			t.Fatal(mine)
		}
		lee.call(409, "POST", "/api/sign-in-providers/"+providerID+"/remove", nil)
		lee.call(409, "POST", "/api/password-link", nil)
		owner.call(204, "POST", instance+"/people/"+text("SELECT id::text FROM people WHERE email=$1", email)+"/password-allowed", object{"allowed": true})
		if link := field(t, lee.call(200, "POST", "/api/password-link", nil), "link"); !strings.Contains(link, "/") {
			t.Fatal(link)
		}
		exec("UPDATE people SET password_hash=(SELECT password_hash FROM people WHERE email='casey@example.test') WHERE email=$1", email)
		lee.call(200, "POST", "/api/password-link", nil) // A password can be changed as well.
		lee.call(204, "POST", "/api/sign-in-providers/"+providerID+"/remove", nil)
		if got := lee.call(200, "GET", "/api/sign-in-providers", nil); !strings.Contains(got, `"providers":[]`) || !strings.Contains(got, `"password":true`) {
			t.Fatal(got)
		}
		// Linking again goes through the provider while signed in, and works only for an account nobody else has.
		link := func(subject string) string {
			t.Helper()
			to, _ := url.Parse(field(t, lee.call(200, "POST", "/api/sign-in-providers/"+providerID+"/link", nil), "to"))
			provider.nonce = to.Query().Get("nonce")
			provider.claims = object{"sub": subject, "email": "other@example.test", "email_verified": false}
			return lee.send("GET", "/api/auth/oidc/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location")
		}
		if got := link("1"); got != "/settings/security?link=taken" {
			t.Fatal(got)
		}
		if got := link("9"); got != "/settings/security?link=done" || !strings.Contains(lee.call(200, "GET", "/api/sign-in-providers", nil), `"name":"Test provider","kind":"oidc","enabled":true,"required":false,"account":"other@example.test"`) {
			t.Fatal(got)
		}
		// Linking and a password link need fresh proof: signing in or confirming it is them in the last 10 minutes.
		leeID := text("SELECT id::text FROM people WHERE email=$1", email)
		stale := func() {
			exec("UPDATE oauth_grants SET created_at=now()-interval '11 minutes',proved_at=NULL WHERE person_id=$1", leeID)
		}
		stale()
		for _, path := range []string{"/api/sign-in-providers/" + providerID + "/link", "/api/password-link"} {
			if got := lee.call(403, "POST", path, nil); !strings.Contains(got, `"prove":true`) {
				t.Fatal(path, got)
			}
		}
		// Signing in again at the linked provider confirms it too: the same identity, signed in there just now.
		if got := lee.call(200, "GET", "/api/two-step", nil); !strings.Contains(got, `"signInAgain":[{"id":"`+providerID+`","kind":"oidc","name":"Test provider"}]`) {
			t.Fatal(got)
		}
		again := func(subject string, signedIn time.Time) string {
			t.Helper()
			to, _ := url.Parse(field(t, lee.call(200, "POST", "/api/two-step/sign-in-again/"+providerID, nil), "to"))
			if to.Query().Get("prompt") != "login" || to.Query().Get("max_age") != "0" {
				t.Fatal("the provider is not asked to sign in again:", to)
			}
			provider.nonce = to.Query().Get("nonce")
			provider.claims = object{"sub": subject, "email": "other@example.test", "auth_time": signedIn.Unix()}
			return lee.send("GET", "/api/auth/oidc/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location")
		}
		if got := again("9", time.Now().Add(-10*time.Minute)); got != "/settings/security?prove=stale" {
			t.Fatal("an old sign-in counted:", got)
		}
		if got := again("1", time.Now()); got != "/settings/security?prove=other" {
			t.Fatal("someone else's sign-in counted:", got)
		}
		lee.call(403, "POST", "/api/password-link", nil)
		if got := again("9", time.Now()); got != "/settings/security?prove=done" {
			t.Fatal(got)
		}
		lee.call(200, "POST", "/api/password-link", nil)
		stale()
		lee.call(204, "POST", "/api/two-step/prove", object{"password": password})
		lee.call(200, "POST", "/api/password-link", nil)
		// The proof is checked again when the provider sends them back.
		to, _ := url.Parse(field(t, lee.call(200, "POST", "/api/sign-in-providers/"+providerID+"/link", nil), "to"))
		stale()
		provider.nonce = to.Query().Get("nonce")
		if got := lee.send("GET", "/api/auth/oidc/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location"); got != "/settings/security?link=prove" {
			t.Fatal(got)
		}
		lee.call(204, "POST", "/api/two-step/prove", object{"password": password})
		// Signing out everywhere ends the calendar link and unused password links too.
		calendar, _ := url.Parse(field(t, lee.call(200, "POST", "/api/calendar-link", object{}), "url"))
		reset := token(lee.call(200, "POST", "/api/password-link", nil))
		open().call(200, "GET", calendar.Path, nil)
		owner.call(204, "POST", instance+"/people/"+leeID+"/sign-out", nil)
		lee.call(401, "GET", "/api/me", nil)
		open().call(404, "GET", calendar.Path, nil)
		open().call(404, "POST", "/api/auth/password-link", object{"token": reset})
		expect("/", "10", "kim@example.test")
		kim := text("SELECT id::text FROM people WHERE email='kim@example.test'")
		owner.call(204, "POST", instance+"/people/"+kim+"/providers/"+providerID+"/remove", nil)
		owner.call(404, "POST", instance+"/people/"+kim+"/providers/"+providerID+"/remove", nil)
		if role("kim@example.test") != "member" || text("SELECT count(*)::text FROM sign_in_identities WHERE subject='10'") != "0" {
			t.Fatal("not unlinked, or the role went")
		}
	})

	t.Run("a required provider comes first, and a name can follow the provider", func(t *testing.T) {
		harper := signedIn("harper@example.test")
		theirs := text("SELECT role FROM person_roles WHERE person_id=(SELECT id FROM people WHERE email='harper@example.test')")
		// Only the roles in the list have to link it, Root never, and a role that does not exist is refused.
		settings["requiredRoles"], settings["syncName"] = []string{"no-such-role"}, true
		owner.call(409, "POST", instance+"/providers/"+providerID, settings)
		settings["requiredRoles"] = []string{"root"}
		save()
		if got := owner.call(200, "GET", instance+"/providers", nil); !strings.Contains(got, `"requiredRoles":[]`) {
			t.Fatal(got)
		}
		harper.call(200, "GET", "/api/two-step", nil)
		settings["requiredRoles"] = []string{"root", theirs}
		save()
		if got := harper.call(200, "GET", "/api/me", nil); !strings.Contains(got, `"mustLink":true`) {
			t.Fatal(got)
		}
		harper.call(403, "GET", "/api/two-step", nil)
		if got := harper.call(200, "GET", "/api/sign-in-providers", nil); !strings.Contains(got, `"required":true`) {
			t.Fatal(got)
		}
		// Root is never held back, so a provider that is down cannot lock everyone out.
		owner.call(200, "GET", "/api/two-step", nil)
		to, _ := url.Parse(field(t, harper.call(200, "POST", "/api/sign-in-providers/"+providerID+"/link", nil), "to"))
		provider.nonce = to.Query().Get("nonce")
		provider.claims = object{"sub": "20", "email": "elsewhere@example.test", "email_verified": true, "preferred_username": "harper.h"}
		if got := harper.send("GET", "/api/auth/oidc/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location"); got != "/settings/security?link=done" {
			t.Fatal(got)
		}
		harper.call(200, "GET", "/api/two-step", nil)
		harper.call(409, "POST", "/api/sign-in-providers/"+providerID+"/remove", nil)
		if got := harper.call(200, "GET", "/api/sign-in-providers", nil); !strings.Contains(got, `"account":"harper.h"`) {
			t.Fatal(got)
		}
		expect("/", "20", "elsewhere@example.test")
		if got := text("SELECT name FROM people WHERE email='harper@example.test'"); got != "Person 20" {
			t.Fatal(got)
		}
		settings["requiredRoles"], settings["syncName"] = []string{}, false
		save()
	})

	t.Run("without a password or second step, a code by email confirms it is them", func(t *testing.T) {
		quinn := expect("/", "40", "quinn@example.test")
		quinnID := text("SELECT id::text FROM people WHERE email='quinn@example.test'")
		exec("UPDATE oauth_grants SET created_at=now()-interval '11 minutes',proved_at=NULL WHERE person_id=$1", quinnID)
		// Without email, signing in again is the only way.
		if got := quinn.call(200, "GET", "/api/two-step", nil); !strings.Contains(got, `"mailToConfirm":false`) {
			t.Fatal(got)
		}
		quinn.call(404, "POST", "/api/two-step/email", object{})
		mails := make(chan email.Message, 9)
		s.Email = testMailer(func(m email.Message) error { mails <- m; return nil })
		old := handler
		handler = core.Handler(s)
		owner.handler, quinn.handler = handler, handler
		defer func() { handler, owner.handler, s.Email = old, old, nil }()
		quinn.call(403, "POST", "/api/sign-in-providers/"+providerID+"/link", nil)
		if got := quinn.call(200, "GET", "/api/two-step", nil); !strings.Contains(got, `"mailToConfirm":true`) {
			t.Fatal(got)
		}
		quinn.call(204, "POST", "/api/two-step/email", object{})
		quinn.call(429, "POST", "/api/two-step/email", object{})
		var sent string
		select {
		case m := <-mails:
			sent = m.Subject[:6]
			if !strings.Contains(m.Text, "confirm that it is you") {
				t.Fatal(m.Text)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("no email")
		}
		quinn.call(403, "POST", "/api/two-step/prove", object{"kind": "email", "code": "000000"})
		quinn.call(204, "POST", "/api/two-step/prove", object{"kind": "email", "code": sent})
		quinn.call(200, "POST", "/api/sign-in-providers/"+providerID+"/link", nil)
		// A code counts once, and the proof lasts a few minutes.
		exec("UPDATE oauth_grants SET created_at=now()-interval '11 minutes',proved_at=now()-interval '11 minutes' WHERE person_id=$1", quinnID)
		quinn.call(403, "POST", "/api/sign-in-providers/"+providerID+"/link", nil)
		quinn.call(403, "POST", "/api/two-step/prove", object{"kind": "email", "code": sent})
		// Guessing stops after a few tries.
		exec("UPDATE two_step_challenges SET created_at=now()-interval '1 minute'")
		quinn.call(204, "POST", "/api/two-step/email", object{})
		<-mails
		limited := false
		for range 12 {
			if quinn.send("POST", "/api/two-step/prove", object{"kind": "email", "code": "000000"}).Code == 429 {
				limited = true
				break
			}
		}
		if !limited {
			t.Fatal("codes can be guessed without end")
		}
	})

	t.Run("an account from a provider gets a password only when it is allowed", func(t *testing.T) {
		const email = "pat@example.test"
		pat := expect("/", "30", email)
		patID := text("SELECT id::text FROM people WHERE email=$1", email)
		if got := pat.call(200, "GET", "/api/sign-in-providers", nil); !strings.Contains(got, `"passwordAllowed":false`) {
			t.Fatal(got)
		}
		pat.call(409, "POST", "/api/password-link", nil)
		owner.call(409, "POST", instance+"/people/"+patID+"/password-link", nil)
		owner.call(204, "POST", instance+"/people/"+patID+"/password-allowed", object{"allowed": true})
		// Chosen while signed in, this session stays and the others end.
		other := expect("/", "30", email)
		if got := pat.call(200, "POST", "/api/auth/password", object{"token": token(pat.call(200, "POST", "/api/password-link", nil)), "password": password}); !strings.Contains(got, `"signedIn":true`) {
			t.Fatal(got)
		}
		pat.call(200, "GET", "/api/me", nil)
		other.call(401, "GET", "/api/me", nil)
		open().call(204, "POST", "/api/auth/login", object{"login": email, "password": password})
		// Back to providers only, the password stops working and is gone.
		link := token(owner.call(200, "POST", instance+"/people/"+patID+"/password-link", nil))
		owner.call(204, "POST", instance+"/people/"+patID+"/password-allowed", object{"allowed": false})
		open().call(401, "POST", "/api/auth/login", object{"login": email, "password": password})
		open().call(404, "POST", "/api/auth/password", object{"token": link, "password": password})
		if text("SELECT (password_hash IS NULL)::text FROM people WHERE id=$1", patID) != "true" {
			t.Fatal("the password stayed")
		}
		// Without a linked provider, providers only would leave no way in.
		owner.call(204, "POST", instance+"/people/"+patID+"/password-allowed", object{"allowed": true})
		owner.call(204, "POST", instance+"/people/"+patID+"/providers/"+providerID+"/remove", nil)
		owner.call(409, "POST", instance+"/people/"+patID+"/password-allowed", object{"allowed": false})
	})

	t.Run("passwords can be off while a provider is on", func(t *testing.T) {
		rules := object{"passwordLogin": false}
		// Root has only a password so far, and would be locked out.
		owner.call(409, "POST", instance+"/rules", rules)
		b := expect("/link-account", "root", "root@example.test")
		if next := field(t, b.call(200, "POST", "/api/auth/login", object{"login": "root@example.test", "password": password}), "next"); next != "code" {
			t.Fatal(next)
		}
		b.call(204, "POST", "/api/auth/step/code", object{"kind": "app", "code": code("root")})
		expect("/", "root", "root@example.test")
		owner.call(204, "POST", instance+"/rules", rules)
		open().call(404, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		owner.call(409, "POST", instance+"/providers/"+providerID+"/remove", nil)
		settings["enabled"] = false
		owner.call(409, "POST", instance+"/providers/"+providerID, settings)
		settings["enabled"], rules["passwordLogin"] = true, true
		owner.call(204, "POST", instance+"/rules", rules)
		owner.call(204, "POST", instance+"/providers/"+providerID+"/remove", nil)
		if got := open().send("GET", "/api/auth/oidc/start/"+providerID, nil).Header().Get("Location"); got != "/login?error=provider" {
			t.Fatal(got)
		}
	})

	t.Run("Google and GitHub", func(t *testing.T) { testGoogleAndGitHub(t, owner, open, provider, role, text) })

	t.Run("limits count for an account and an address", func(t *testing.T) {
		exec("DELETE FROM sign_in_attempts")
		attacker := &browser{t: t, handler: handler, address: "203.0.113.9"}
		for range 6 {
			attacker.call(401, "POST", "/api/auth/login", object{"login": "casey", "password": "wrong password"})
		}
		attacker.call(429, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		// The person at another address still gets in, and others at the first address too.
		(&browser{t: t, handler: handler, address: "203.0.113.10"}).call(204, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		attacker.call(401, "POST", "/api/auth/login", object{"login": "unknown", "password": password})
		exec("UPDATE sign_in_attempts SET count=1000 WHERE count=(SELECT max(count) FROM sign_in_attempts)")
		attacker.call(429, "POST", "/api/auth/login", object{"login": "someone", "password": password})
		exec("UPDATE sign_in_attempts SET until=now()-interval '1 second'")
		attacker.call(204, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		// Signing in to one's own account does not start the count for the address again.
		exec("DELETE FROM sign_in_attempts")
		for i := range 59 {
			attacker.call(401, "POST", "/api/auth/login", object{"login": fmt.Sprintf("someone-%d", i), "password": "wrong password"})
		}
		attacker.call(204, "POST", "/api/auth/login", object{"login": "casey", "password": password})
		attacker.call(429, "POST", "/api/auth/login", object{"login": "someone-else", "password": "wrong password"})
	})

	t.Run("a server command lets someone who is locked out back in", func(t *testing.T) {
		if err := accounts.ResetAccount(ctx, s.DB, "nobody@example.test.invalid", "another long password"); err == nil {
			t.Fatal("reset nobody")
		}
		// Machine, bot and system accounts sign in without a password, so they are not found.
		for _, machine := range []string{"pilot@bot.invalid"} {
			if _, err := accounts.CheckReset(ctx, s.DB, machine); err == nil {
				t.Fatal("found a machine account:", machine)
			}
			if err := accounts.ResetAccount(ctx, s.DB, machine, "another long password"); err == nil {
				t.Fatal("reset a machine account:", machine)
			}
		}
		// What stands in the way of the new password is said first.
		exec("UPDATE instance_settings SET password_login=false")
		exec("UPDATE people SET password_allowed=false,password_hash=NULL WHERE email='root@example.test'")
		if check, err := accounts.CheckReset(ctx, s.DB, "root@example.test"); err != nil || !check.PasswordsOff || !check.AccountOff {
			t.Fatalf("%+v %v", check, err)
		}
		if err := accounts.ResetAccount(ctx, s.DB, "root@example.test", "short"); err == nil {
			t.Fatal("took a short password")
		}
		if err := accounts.ResetAccount(ctx, s.DB, "Root@example.test", "another long password"); err != nil {
			t.Fatal(err)
		}
		// Password sign-in for everyone stays off until the other command turns it on.
		if text("SELECT password_login::text||'/'||(SELECT password_allowed::text FROM people WHERE email='root@example.test') FROM instance_settings") != "false/true" {
			t.Fatal("the reset changed password sign-in for everyone, or not for the account")
		}
		// While password sign-in is off, there is no password sign-in to answer.
		open().call(404, "POST", "/api/auth/login", object{"login": "root@example.test", "password": "another long password"})
		// The first time turns it on, the second finds it on.
		for _, want := range []bool{true, false} {
			if changed, err := accounts.EnablePasswordLogin(ctx, s.DB); err != nil || changed != want {
				t.Fatal(want, changed, err)
			}
		}
		if text("SELECT count(*)::text FROM instance_history WHERE action='Turned password sign-in on'") != "1" {
			t.Fatal("turning password sign-in on is not in the history")
		}
		open().call(401, "POST", "/api/auth/login", object{"login": "root@example.test", "password": password})
		// The command also forgets the lost phone, so Root sets up a second step again.
		if next := field(t, open().call(200, "POST", "/api/auth/login", object{"login": "root@example.test", "password": "another long password"}), "next"); next != "setup" {
			t.Fatal(next)
		}
	})
}
