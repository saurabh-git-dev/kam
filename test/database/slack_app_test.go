package database

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/database/migration"
	slackprovider "kam/internal/integrations/slack"
	slackstore "kam/internal/integrations/slack/queries"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSlackAppManagement(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_APP_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_APP_DATABASE_URL to an empty test database")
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
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	cipher := newSecretKey(t, fakeSecretKey)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	q := newTestQueries(db)
	admin, member := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'admin@example.test','Casey','admin'),($2,'member@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,role FROM x", admin, member)
	for name, id := range map[string]uuid.UUID{"admin": admin, "member": member} {
		if err := startTestSession(ctx, q, name, id); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,encrypted_token,encrypted_signing_secret) VALUES ('T123','Test','B123',$1,$2)",
		cipher.Seal(nil, nil, []byte("xoxb-old"), slackprovider.TokenScope(app.SealScope)), cipher.Seal(nil, nil, []byte("signing"), slackprovider.SigningScope(app.SealScope)))
	exec("INSERT INTO slack_sign_in_configs(team_id,client_id,encrypted_client_secret) VALUES ('T123','1.2',$1)",
		cipher.Seal(nil, nil, []byte("client-secret"), slackprovider.SignInScope(app.SealScope)))

	var mu sync.Mutex
	current, rotations, botID, appID := "xoxe-1", 0, "B123", "A123"
	var sent string
	var icons []string
	iconAnswer := `{"ok":true}`
	clientSecret := "client-secret"
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		body := `{"ok":false,"error":"unexpected"}`
		switch req.URL.Path {
		case "/api/tooling.tokens.rotate":
			_ = req.ParseForm()
			if req.PostForm.Get("refresh_token") != current {
				body = `{"ok":false,"error":"invalid_refresh_token"}`
				break
			}
			rotations++
			current += "x"
			body = `{"ok":true,"token":"xoxe.xoxp-access","refresh_token":"` + current + `","exp":4102444800}`
		case "/api/bots.info":
			body = `{"ok":true,"bot":{"id":"B123","app_id":"A123"}}`
		case "/api/apps.manifest.export":
			if req.Header.Get("Authorization") != "Bearer xoxe.xoxp-access" {
				t.Error("expected the renewed access token")
			}
			body = `{"ok":true,"manifest":{"display_information":{"name":"Pilot"}}}`
		case "/api/apps.manifest.update":
			raw, _ := io.ReadAll(req.Body)
			sent = string(raw)
			body = `{"ok":true,"permissions_updated":true}`
		case "/api/apps.icon.set":
			file, _, err := req.FormFile("file")
			if err != nil || req.Host != "slack.com" || req.Header.Get("Authorization") != "Bearer xoxe.xoxp-access" {
				t.Errorf("unexpected icon request to %s: %v", req.Host, err)
				break
			}
			raw, _ := io.ReadAll(file)
			icons = append(icons, req.FormValue("app_id")+" "+string(raw))
			body = iconAnswer
		case "/api/oauth.v2.access":
			_ = req.ParseForm()
			id, secret, _ := req.BasicAuth()
			if id != "1.2" || secret != clientSecret || req.PostForm.Get("code") != "good" || !strings.HasSuffix(req.PostForm.Get("redirect_uri"), "/slack/account/callback") {
				t.Error("unexpected code exchange")
			}
			body = `{"ok":true,"access_token":"xoxb-new","app_id":"` + appID + `"}`
		case "/api/auth.test":
			body = `{"ok":true,"team_id":"T123","team":"Test","bot_id":"` + botID + `"}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	defer allOpen(t, &s)
	handler := core.Handler(s)
	send := func(session, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/integrations/slack"+path, strings.NewReader(body))
		req.Header.Set("Origin", "https://kam.example.test")
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: session})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	want := func(res *httptest.ResponseRecorder, status int, fragment string) {
		t.Helper()
		if res.Code != status || !strings.Contains(res.Body.String()+res.Header().Get("Location"), fragment) {
			t.Fatalf("want %d and %q, got %d %s %s", status, fragment, res.Code, res.Body, res.Header().Get("Location"))
		}
	}

	exec("INSERT INTO workspace_logos(name,image,type) VALUES ('icon-512.png','the logo','image/png')")
	for _, path := range []string{"/app", "/app/remove", "/install", "/update-app", "/app-icon", "/app-icon/upload"} {
		want(send("member", "POST", path, `{"refreshToken":"xoxe-1"}`), 403, "")
	}
	want(send("admin", "POST", "/update-app", ""), 424, "refresh token")
	want(send("admin", "POST", "/app-icon", ""), 424, "refresh token")
	want(send("member", "GET", "/app-settings", ""), 403, "")
	want(send("admin", "GET", "/app-settings", ""), 303, "https://api.slack.com/apps/A123")
	// Without the app's settings token the name waits for the app to be made or updated.
	want(send("admin", "GET", "", ""), 200, `"appName":"kam"`)
	want(send("member", "POST", "/name", `{"name":"Desk"}`), 403, "")
	want(send("admin", "POST", "/name", `{"name":"<Desk>"}`), 422, "#/name")
	want(send("admin", "POST", "/name", `{"name":"Desk"}`), 200, `"slack":"later"`)
	want(send("admin", "GET", "", ""), 200, `"appName":"Desk"`)
	want(send("admin", "POST", "/app", `{"refreshToken":"xoxe.xoxp-access"}`), 422, "refresh token")
	want(send("admin", "POST", "/app", `{"refreshToken":"xoxe-used"}`), 422, "works once")
	want(send("admin", "POST", "/app", `{"refreshToken":"xoxe-1"}`), 204, "")
	status := send("admin", "GET", "", "")
	want(status, 200, `"appConnected":true`)
	if strings.Contains(status.Body.String(), "xoxe") {
		t.Fatal("status must not expose tokens")
	}
	want(send("admin", "POST", "/update-app", ""), 200, `"permissionsUpdated":true`)
	if rotations != 1 {
		t.Fatalf("a current token should be reused, rotated %d times", rotations)
	}
	// With it, a new name renames the installed app at once.
	want(send("admin", "POST", "/name", `{"name":"Team Desk"}`), 200, `"slack":"updated"`)
	if !strings.Contains(sent, `display_name\":\"Team Desk`) {
		t.Fatalf("Slack should get the new name, got %s", sent)
	}
	want(send("admin", "GET", "", ""), 200, `"appName":"Team Desk"`)

	want(send("admin", "POST", "/app-icon", ""), 204, "")
	if len(icons) != 1 || icons[0] != "A123 the logo" {
		t.Fatalf("Slack should get the logo for the installed app, got %q", icons)
	}
	for refusal, answer := range map[string]struct {
		status int
		says   string
	}{
		"ratelimited":       {429, "once a minute"},
		"access_denied":     {403, "cannot edit this app"},
		"invalid_auth":      {422, "app settings token"},
		"invalid_icon_size": {422, "picture"},
		"fatal_error":       {502, "Try again"},
	} {
		iconAnswer = `{"ok":false,"error":"` + refusal + `"}`
		res := send("admin", "POST", "/app-icon", "")
		want(res, answer.status, answer.says)
		if strings.Contains(res.Body.String(), "xoxe") {
			t.Fatal("a refusal must not expose the token")
		}
	}

	// An uploaded picture is made a square of 512 pixels, and kept once Slack has it.
	wide := image.NewNRGBA(image.Rect(0, 0, 300, 100))
	for i := 0; i < len(wide.Pix); i += 4 {
		wide.Pix[i], wide.Pix[i+3] = 0xff, 0xff
	}
	var asPNG, asJPEG bytes.Buffer
	if err := errors.Join(png.Encode(&asPNG, wide), jpeg.Encode(&asJPEG, wide, nil)); err != nil {
		t.Fatal(err)
	}
	iconAnswer = `{"ok":false,"error":"ratelimited"}`
	want(send("admin", "POST", "/app-icon/upload", asPNG.String()), 429, "Wait a minute")
	want(send("admin", "GET", "", ""), 200, `"ownIcon":false`)
	want(send("admin", "GET", "/app-icon", ""), 200, "the logo")
	want(send("member", "GET", "/app-icon", ""), 403, "")
	iconAnswer, icons = `{"ok":true}`, nil
	want(send("admin", "POST", "/app-icon/upload", "not a picture"), 422, "PNG or JPEG")
	want(send("admin", "POST", "/app-icon/upload", "<svg xmlns='http://www.w3.org/2000/svg'/>"), 422, "PNG or JPEG")
	want(send("admin", "POST", "/app-icon/upload", asPNG.String()[:60]), 422, "PNG or JPEG")
	want(send("admin", "POST", "/app-icon/upload", strings.Repeat("x", 3<<20)), 413, "2 MB")
	if len(icons) != 0 {
		t.Fatal("Slack must not get a file that is not a picture")
	}
	for _, picture := range []string{asJPEG.String(), asPNG.String()} {
		want(send("admin", "POST", "/app-icon/upload", picture), 204, "")
		sentIcon, _ := strings.CutPrefix(icons[len(icons)-1], "A123 ")
		made, err := png.DecodeConfig(strings.NewReader(sentIcon))
		if err != nil || made.Width != 512 || made.Height != 512 {
			t.Fatalf("Slack should get a square PNG, got %v %v", made, err)
		}
		if res := send("admin", "GET", "/app-icon", ""); res.Body.String() != sentIcon {
			t.Fatal("kam should keep what Slack got")
		}
	}
	want(send("admin", "GET", "", ""), 200, `"ownIcon":true`)
	want(send("admin", "GET", "", ""), 200, `"appName":"Team Desk"`)
	want(send("admin", "POST", "/app-icon", ""), 204, "")
	want(send("admin", "GET", "", ""), 200, `"ownIcon":false`)
	want(send("admin", "GET", "/app-icon", ""), 200, "the logo")
	want(send("admin", "POST", "/app-icon/upload", asPNG.String()), 204, "")
	own := icons[len(icons)-1]
	icons = nil

	exec("UPDATE slack_app_configurations SET expires_at=now()")
	var wait sync.WaitGroup
	for range 4 {
		wait.Go(func() {
			if res := send("admin", "POST", "/update-app", ""); res.Code != 200 {
				t.Errorf("concurrent update failed: %d %s", res.Code, res.Body)
			}
		})
	}
	wait.Wait()
	if rotations != 2 {
		t.Fatalf("an expired token should rotate once, rotated %d times", rotations)
	}
	exec("UPDATE slack_app_configurations SET expires_at=now()")
	current = "xoxe-elsewhere"
	want(send("admin", "POST", "/update-app", ""), 424, "refresh token")
	want(send("admin", "GET", "", ""), 200, `"appConnected":false`)

	start := func() string {
		t.Helper()
		res := send("admin", "POST", "/install", "")
		want(res, 200, "authorizeURL")
		var out struct{ AuthorizeURL string }
		if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		link, err := url.Parse(out.AuthorizeURL)
		if err != nil || !strings.Contains(link.Query().Get("scope"), "im:history") || link.Query().Get("team") != "T123" {
			t.Fatalf("unexpected authorization link %s", out.AuthorizeURL)
		}
		return link.Query().Get("state")
	}
	token := func() string {
		connection, err := slackstore.New(db).GetSlackWorkspaceConnection(ctx)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := cipher.Open(nil, nil, connection.EncryptedToken, slackprovider.TokenScope(app.SealScope))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	want(send("admin", "GET", "/account/callback?error=access_denied&state="+start(), ""), 303, "/settings/integrations/slack?slackInstall=cancelled#slack-install")
	botID = "B999"
	want(send("admin", "GET", "/account/callback?code=good&state="+start(), ""), 303, "slackInstall=mismatch")
	botID = "B123"
	state := start()
	// Someone else's install is a link of their own that failed, so it goes back to their accounts.
	want(send("member", "GET", "/account/callback?code=good&state="+state, ""), 303, "/settings/accounts?slackSignIn=failed#slack-account")
	if token() != "xoxb-old" {
		t.Fatal("a rejected install must keep the working bot token")
	}
	want(send("admin", "GET", "/account/callback?code=good&state="+state, ""), 303, "slackInstall=done")
	if token() != "xoxb-new" {
		t.Fatal("reinstall did not save the new bot token")
	}
	want(send("admin", "GET", "/account/callback?code=good&state="+state, ""), 303, "slackSignIn=failed")

	event := func(secret, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/webhooks/slack/events", strings.NewReader(body))
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte("v0:" + timestamp + ":" + body))
		req.Header.Set("X-Slack-Request-Timestamp", timestamp)
		req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	challenge := `{"type":"url_verification","challenge":"abc"}`
	if len(icons) != 0 {
		t.Fatal("installing the app again must leave its icon")
	}
	want(event("wrong", challenge), 401, "")
	fresh := func(token string) string {
		return `{"clientId":"1.2","clientSecret":"client-secret-fresh","signingSecret":"new-signing-secret","refreshToken":"` + token + `"}`
	}
	want(send("admin", "POST", "/app/credentials", fresh("xoxe-2")), 409, "already has")
	want(send("admin", "POST", "/disconnect", ""), 204, "")
	want(send("admin", "GET", "/app-settings", ""), 303, "https://api.slack.com/apps")
	want(send("admin", "POST", "/app-icon", ""), 409, "Install the Slack app")
	want(event("unknown", challenge), 200, `"challenge":"abc"`)
	want(event("unknown", `{"type":"event_callback"}`), 401, "")
	want(send("admin", "POST", "/install", ""), 409, "client ID")
	current = "xoxe-2"
	want(send("member", "POST", "/app/credentials", fresh("xoxe-2")), 403, "")
	want(send("admin", "POST", "/app/credentials", fresh("xoxe.xoxp-1")), 422, `"pointer":"#/refreshToken"`)
	// Slack refuses the token, so nothing is saved and the form can be sent again.
	want(send("admin", "POST", "/app/credentials", fresh("xoxe-wrong")), 422, `"pointer":"#/refreshToken"`)
	want(send("admin", "GET", "", ""), 200, `"appCreated":false`)
	want(send("admin", "POST", "/app/credentials", fresh("xoxe-2")), 204, "")
	want(send("admin", "POST", "/app/credentials", fresh("xoxe-2")), 409, "already has")
	want(send("admin", "GET", "", ""), 200, `"appCreated":true`)
	want(send("admin", "GET", "", ""), 200, `"appConnected":true`)
	clientSecret = "client-secret-fresh"
	install := func() string {
		t.Helper()
		var out struct{ AuthorizeURL string }
		_ = json.Unmarshal(send("admin", "POST", "/install", "").Body.Bytes(), &out)
		address, err := url.Parse(out.AuthorizeURL)
		if err != nil {
			t.Fatal(err)
		}
		return address.Query().Get("state")
	}
	// A new app gets its icon, and Slack refusing it does not undo the install.
	iconAnswer = `{"ok":false,"error":"ratelimited"}`
	want(send("admin", "GET", "/account/callback?code=good&state="+install(), ""), 303, "slackInstall=done&slackIcon=busy#slack-install")
	if len(icons) != 1 || icons[0] != own {
		t.Fatal("a new app should get the uploaded icon")
	}
	status = send("admin", "GET", "", "")
	for _, expected := range []string{`"connected":true`, `"teamName":"Test"`, `"commandsConfigured":true`, `"signInClientId":"1.2"`, `"appConnected":true`} {
		want(status, 200, expected)
	}
	if token() != "xoxb-new" {
		t.Fatal("install did not save the bot token")
	}
	want(event("new-signing-secret", challenge), 200, `"challenge":"abc"`)
	want(send("admin", "GET", "/account", ""), 200, `"signInReady":true`)
	want(send("admin", "GET", "/account/callback?code=good&state="+start(), ""), 303, "slackInstall=done")

	// The same result for an app created on Slack's site, without a configuration token.
	credentials := `{"clientId":"1.2","clientSecret":"client-secret-fixture","signingSecret":"hand-signing-secret"}`
	want(send("admin", "POST", "/app/credentials", credentials), 409, "already has")
	want(send("admin", "POST", "/disconnect", ""), 204, "")
	want(send("admin", "GET", "", ""), 200, `"appCreated":false`)
	want(send("member", "POST", "/app/credentials", credentials), 403, "")
	want(send("admin", "POST", "/app/credentials", `{"clientId":"abc","clientSecret":"client-secret-fixture","signingSecret":"hand-signing-secret"}`), 422, "Client ID")
	want(send("admin", "POST", "/app/credentials", `{"clientId":"1.2","clientSecret":"client-secret-fixture","signingSecret":"short"}`), 422, "Signing Secret")
	wrong := send("admin", "POST", "/app/credentials", `{"clientId":"abc","signingSecret":"short"}`)
	want(wrong, 422, `"pointer":"#/clientId"`)
	if got := wrong.Body.String(); !strings.Contains(got, `"pointer":"#/clientSecret"`) || !strings.Contains(got, `"pointer":"#/signingSecret"`) {
		t.Errorf("not every wrong field: %s", got)
	}
	want(send("admin", "POST", "/app/credentials", credentials), 204, "")
	clientSecret = "client-secret-fixture"
	want(send("admin", "GET", "/account/callback?code=good&state="+install(), ""), 303, "slackInstall=done")
	want(send("admin", "GET", "", ""), 200, `"commandsConfigured":true`)
	want(event("hand-signing-secret", challenge), 200, `"challenge":"abc"`)

	// Each service comes back to its own page, and linking an account to the page it started on.
	want(send("admin", "POST", "/account/authorize", `{"from":"elsewhere"}`), 422, "from")
	back := func(path string) string {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/v1/integrations/"+path, nil)
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "admin"})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusSeeOther {
			t.Fatalf("%s: got %d", path, res.Code)
		}
		return res.Header().Get("Location")
	}
	unknown := strings.Repeat("x", 43)
	for path, page := range map[string]string{
		"slack/account/callback?code=good&state=" + unknown:        "/settings/accounts?slackSignIn=failed#slack-account",
		"slack/account/callback?code=good&state=" + unknown + "~i": "/settings/integrations/slack?slackSignIn=failed#slack-account",
		"github/account/callback?code=bad&state=" + unknown:        "/settings/accounts?githubAccount=failed#github-account",
		"github/account/callback?code=bad&state=" + unknown + "~i": "/settings/integrations/github?githubAccount=failed#github-account",
		"github/registration/callback?code=bad&state=" + unknown:   "/settings/integrations/github?githubSetup=expired_state",
	} {
		if got := back(path); got != page {
			t.Errorf("%s went to %s, want %s", path, got, page)
		}
	}
}
