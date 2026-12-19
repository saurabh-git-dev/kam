//go:build e2e

// Package oauth tests kam as an OAuth authorization server, as an app outside would use it. The checker in
// test/harness/check/oauth holds every answer to the RFCs; these tests drive the flows and their refusals.
package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"kam/internal/platform/support"
	"kam/test/harness"
	checkoauth "kam/test/harness/check/oauth"
)

const redirect = "http://127.0.0.1:9/callback"

func verifier() (string, string) {
	raw := make([]byte, 48)
	_, _ = rand.Read(raw)
	v := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(v))
	return v, base64.RawURLEncoding.EncodeToString(sum[:])
}

// approve runs the browser part of the code flow as a person, and gives the query the app gets back.
func approve(t *testing.T, env *harness.Env, person *harness.Client, app string, query url.Values, rights []string) url.Values {
	t.Helper()
	person.Get(t, "/api/oauth/request?"+query.Encode()).Want(200)
	var answer struct {
		Redirect string `json:"redirect"`
	}
	person.Post(t, "/api/oauth/approve", map[string]any{"query": query.Encode(), "allow": true, "rights": rights}).Want(200).JSON(&answer)
	back, problems := checkoauth.Redirect(answer.Redirect, redirect, query.Get("state"), env.URL)
	for _, problem := range problems {
		t.Error(problem)
	}
	return back
}

func codeQuery(app, challenge string) url.Values {
	return url.Values{"response_type": {"code"}, "client_id": {app}, "redirect_uri": {redirect}, "state": {"s-" + challenge[:8]},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "scope": {"read"}}
}

type tokens struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

func TestOAuth(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	app := env.NewClient("app")

	t.Run("metadata", func(t *testing.T) {
		app.Get(t, checkoauth.ServerMeta).Want(200)
		app.Get(t, checkoauth.ResourceMeta).Want(200)
		app.Get(t, checkoauth.ResourceMeta+"/mcp").Want(200)
	})

	var made struct {
		ID string `json:"id"`
	}
	people.Admin.Post(t, "/api/own-apps", map[string]any{"name": "E2E app", "redirects": []string{redirect}, "rights": []string{"items.read"}}).Want(201).JSON(&made)

	exchange := func(t *testing.T, code, v string) *harness.Response {
		return app.Post(t, checkoauth.TokenPath, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect}, "client_id": {made.ID}, "code_verifier": {v}})
	}

	t.Run("code with PKCE, then the token reads as that person", func(t *testing.T) {
		v, challenge := verifier()
		back := approve(t, env, people.Admin, made.ID, codeQuery(made.ID, challenge), []string{"items.read"})
		var got tokens
		exchange(t, back.Get("code"), v).Want(200).JSON(&got)
		reader := app.WithToken(got.Access)
		reader.Get(t, "/api/v1/projects").Want(200)
		// A read token can't change anything, whatever its person may do.
		reader.Post(t, "/api/v1/projects", map[string]string{"key": "RO", "name": "Read only"}).Want(403)
	})

	t.Run("a code works once, and using it again ends what it gave", func(t *testing.T) {
		v, challenge := verifier()
		back := approve(t, env, people.Admin, made.ID, codeQuery(made.ID, challenge), []string{"items.read"})
		var got tokens
		exchange(t, back.Get("code"), v).Want(200).JSON(&got)
		answer := exchange(t, back.Get("code"), v).Want(400).Map()
		if answer["error"] != "invalid_grant" {
			t.Errorf("a used code gives %v, want invalid_grant", answer["error"])
		}
		// RFC 6749 §4.1.2: the server "SHOULD revoke (when possible) all tokens previously issued based on that code".
		app.WithToken(got.Access).Get(t, "/api/v1/projects").Want(401)
	})

	t.Run("a wrong verifier or redirect is invalid_grant", func(t *testing.T) {
		v, challenge := verifier()
		back := approve(t, env, people.Admin, made.ID, codeQuery(made.ID, challenge), []string{"items.read"})
		other, _ := verifier()
		if got := exchange(t, back.Get("code"), other).Want(400).Map(); got["error"] != "invalid_grant" {
			t.Errorf("a wrong verifier gives %v", got["error"])
		}
		v2, challenge2 := verifier()
		back2 := approve(t, env, people.Admin, made.ID, codeQuery(made.ID, challenge2), []string{"items.read"})
		wrong := app.Post(t, checkoauth.TokenPath, url.Values{"grant_type": {"authorization_code"}, "code": {back2.Get("code")}, "redirect_uri": {"http://127.0.0.1:9/else"}, "client_id": {made.ID}, "code_verifier": {v2}})
		if got := wrong.Want(400).Map(); got["error"] != "invalid_grant" {
			t.Errorf("a different redirect_uri gives %v", got["error"])
		}
		_ = v
	})

	t.Run("no PKCE goes back to the app as invalid_request, with its state", func(t *testing.T) {
		query := url.Values{"response_type": {"code"}, "client_id": {made.ID}, "redirect_uri": {redirect}, "state": {"no-pkce"}, "scope": {"read"}}
		var answer struct {
			Redirect string `json:"redirect"`
		}
		people.Admin.Get(t, "/api/oauth/request?"+query.Encode()).Want(200).JSON(&answer)
		back, problems := checkoauth.Redirect(answer.Redirect, redirect, "no-pkce", env.URL)
		for _, problem := range problems {
			t.Error(problem)
		}
		if back.Get("error") != "invalid_request" {
			t.Errorf("no PKCE gives %q, want invalid_request", back.Get("error"))
		}
	})

	t.Run("a refresh token turns over, and an old one ends the sign-in", func(t *testing.T) {
		v, challenge := verifier()
		back := approve(t, env, people.Admin, made.ID, codeQuery(made.ID, challenge), []string{"items.read"})
		var first, second tokens
		exchange(t, back.Get("code"), v).Want(200).JSON(&first)
		refresh := func(token string) *harness.Response {
			return app.Post(t, checkoauth.TokenPath, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {token}, "client_id": {made.ID}})
		}
		refresh(first.Refresh).Want(200).JSON(&second)
		if second.Refresh == "" || second.Refresh == first.Refresh {
			t.Fatal("renewing must give a new refresh token")
		}
		// Two tabs, or an answer that got lost, may bring the same token again within 30 seconds; that still works.
		var again tokens
		refresh(first.Refresh).Want(200).JSON(&again)
		// Later, the old token was copied: RFC 9700 §4.14.2 says the grant ends, so no copy keeps working.
		if _, err := env.DB.Exec(context.Background(), "UPDATE oauth_tokens SET replaced_at=now()-interval '1 minute' WHERE token_hash=$1", support.Digest(first.Refresh)); err != nil {
			t.Fatal(err)
		}
		if got := refresh(first.Refresh).Want(400).Map(); got["error"] != "invalid_grant" {
			t.Errorf("an old refresh token gives %v", got["error"])
		}
		app.WithToken(second.Access).Get(t, "/api/v1/projects").Want(401)
		app.WithToken(again.Access).Get(t, "/api/v1/projects").Want(401)
	})

	t.Run("revoking ends a token, and an unknown token is fine", func(t *testing.T) {
		v, challenge := verifier()
		back := approve(t, env, people.Admin, made.ID, codeQuery(made.ID, challenge), []string{"items.read"})
		var got tokens
		exchange(t, back.Get("code"), v).Want(200).JSON(&got)
		app.Post(t, checkoauth.RevokePath, url.Values{"token": {"not-a-token"}, "client_id": {made.ID}}).Want(200)
		app.Post(t, checkoauth.RevokePath, url.Values{"token": {got.Refresh}, "client_id": {made.ID}}).Want(200)
		app.WithToken(got.Access).Get(t, "/api/v1/projects").Want(401)
	})

	t.Run("grants kam doesn't have are unsupported_grant_type", func(t *testing.T) {
		got := app.Post(t, checkoauth.TokenPath, url.Values{"grant_type": {"password"}, "username": {"a"}, "password": {"b"}, "client_id": {made.ID}}).Want(400).Map()
		if got["error"] != "unsupported_grant_type" {
			t.Errorf("the password grant gives %v", got["error"])
		}
	})

	t.Run("an app sees only what its person sees", func(t *testing.T) {
		var mine struct {
			ID string `json:"id"`
		}
		people.Owner.Post(t, "/api/own-apps", map[string]any{"name": "Owner's app", "redirects": []string{redirect}, "rights": []string{"items.read"}}).Want(201).JSON(&mine)
		// The outsider can't use someone else's own app at all.
		_, challenge := verifier()
		people.Outsider.Get(t, "/api/oauth/request?"+codeQuery(mine.ID, challenge).Encode()).Want(400)
	})

	t.Run("a machine account signs in with its secret", func(t *testing.T) {
		var machine struct {
			ID     string `json:"id"`
			Secret string `json:"secret"`
		}
		people.Admin.Post(t, "/api/settings/machines", map[string]any{"name": "E2E machine", "role": "member", "rights": []string{"items.read"}}).Want(201).JSON(&machine)
		header := http.Header{}
		request, _ := http.NewRequest("POST", "/", nil)
		request.SetBasicAuth(url.QueryEscape(machine.ID), url.QueryEscape(machine.Secret))
		header.Set("Authorization", request.Header.Get("Authorization"))
		form := []byte(url.Values{"grant_type": {"client_credentials"}, "scope": {"read"}}.Encode())
		var got tokens
		app.Send(t, "POST", checkoauth.TokenPath, "application/x-www-form-urlencoded", form, header).Want(200).JSON(&got)
		if got.Refresh != "" {
			t.Error("client_credentials must not give a refresh token (RFC 6749 §4.4.3)")
		}
		app.WithToken(got.Access).Get(t, "/api/v1/projects").Want(200)

		request.SetBasicAuth(url.QueryEscape(machine.ID), "wrong")
		header.Set("Authorization", request.Header.Get("Authorization"))
		if answer := app.Send(t, "POST", checkoauth.TokenPath, "application/x-www-form-urlencoded", form, header).Want(401).Map(); answer["error"] != "invalid_client" {
			t.Errorf("a wrong secret gives %v", answer["error"])
		}
	})

	t.Run("a made-up bearer token is refused with a challenge", func(t *testing.T) {
		answer := app.WithToken("made-up").Get(t, "/api/v1/projects").Want(401)
		if !slices.ContainsFunc(answer.Header.Values("WWW-Authenticate"), func(v string) bool { return len(v) >= 6 && v[:6] == "Bearer" }) {
			t.Errorf("no Bearer challenge: %v", answer.Header.Values("WWW-Authenticate"))
		}
	})
}
