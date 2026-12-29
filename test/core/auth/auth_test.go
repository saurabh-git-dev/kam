//go:build e2e

// Package auth tests signing in and out as a browser does: passwords, the second step, mailed codes and links, and what
// someone without a session gets.
package auth

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/auth"
	"kam/internal/core/accounts"
	"kam/internal/platform/product"
	"kam/test/harness"
)

const newPassword = "a-new-e2e-password-not-secret"

func login(t *testing.T, env *harness.Env, name, email, password string) (*harness.Client, *harness.Response) {
	t.Helper()
	c := env.NewClient(name)
	return c, c.Post(t, "/api/auth/login", map[string]string{"login": email, "password": password})
}

func invite(t *testing.T, env *harness.Env, admin *harness.Client, name, email string) {
	t.Helper()
	var link struct {
		Link string `json:"link"`
	}
	admin.Post(t, "/api/settings/people", map[string]string{"name": name, "email": email, "role": "member"}).Want(201).JSON(&link)
	_, token, ok := strings.Cut(link.Link, "#")
	if !ok {
		t.Fatalf("the password link %q has no token after #", link.Link)
	}
	env.NewClient(name).Post(t, "/api/auth/password", map[string]string{"token": token, "password": harness.Password}).Want(204)
}

func accessCookie(t *testing.T, answer *harness.Response) *http.Cookie {
	t.Helper()
	for _, one := range (&http.Response{Header: answer.Header}).Cookies() {
		if one.Name == "kam_access" && one.Value != "" {
			return one
		}
	}
	t.Fatalf("the answer sets no kam_access cookie: %v", answer.Header.Values("Set-Cookie"))
	return nil
}

// signedInMark is the cookie that tells the page a session may be there. The page reads it, so it is not HttpOnly.
func signedInMark(t *testing.T, answer *harness.Response) *http.Cookie {
	t.Helper()
	for _, one := range (&http.Response{Header: answer.Header}).Cookies() {
		if one.Name == "kam_signed_in" {
			if one.HttpOnly || one.Path != "/" {
				t.Errorf("the page can't read the mark: %+v", one)
			}
			return one
		}
	}
	t.Fatalf("the answer sets no kam_signed_in cookie: %v", answer.Header.Values("Set-Cookie"))
	return nil
}

var mailedToken = regexp.MustCompile(`/password#(\S+)`)

func TestAuth(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	t.Run("the sign-in page offers a password and a reset by email", func(t *testing.T) {
		options := env.NewClient("anyone").Get(t, "/api/auth/options").Want(200).Map()
		if options["password"] != true || options["reset"] != true || options["setup"] != false {
			t.Errorf("options are %v; want password and reset on, and no setup since Root exists", options)
		}
		if options["version"] != product.Version {
			t.Errorf("the version is %v, want %q", options["version"], product.Version)
		}
	})

	t.Run("a wrong password is refused, and an unknown account gets the same answer", func(t *testing.T) {
		c, wrong := login(t, env, "guesser", "member@example.test", "not-the-password")
		wrong.Want(401)
		if got := wrong.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/problem+json") {
			t.Errorf("the refusal is %q, want an RFC 9457 problem", got)
		}
		for _, one := range (&http.Response{Header: wrong.Header}).Cookies() {
			if one.Name == "kam_access" && one.Value != "" {
				t.Error("a wrong password set a session cookie")
			}
		}
		c.Get(t, "/api/me").Want(401)
		// The answer must not tell whether the account exists.
		_, unknown := login(t, env, "guesser", "nobody@example.test", "not-the-password")
		unknown.Want(401)
		a, b := wrong.Map(), unknown.Map()
		for _, field := range []string{"code", "title", "detail", "type"} {
			if a[field] != b[field] {
				t.Errorf("%s differs: %v for a known account, %v for an unknown one", field, a[field], b[field])
			}
		}
	})

	t.Run("a right password signs a member in at once, as who they are", func(t *testing.T) {
		c, answer := login(t, env, "member-again", "member@example.test", harness.Password)
		answer.Want(204)
		accessCookie(t, answer)
		if mark := signedInMark(t, answer); mark.MaxAge <= 0 {
			t.Errorf("signing in leaves no mark for the page: %+v", mark)
		}
		var me struct {
			Email       string   `json:"email"`
			Role        string   `json:"role"`
			Permissions []string `json:"permissions"`
		}
		c.Get(t, "/api/me").Want(200).JSON(&me)
		if me.Email != "member@example.test" || me.Role != "member" || !slices.Contains(me.Permissions, "wiki.write") {
			t.Errorf("me is %+v", me)
		}
		people.Viewer.Get(t, "/api/me").Want(200).JSON(&me)
		if me.Role != "viewer" || slices.Contains(me.Permissions, "wiki.write") {
			t.Errorf("the viewer is %+v", me)
		}
	})

	t.Run("Root needs no second step until the rule for Root is on", func(t *testing.T) {
		_, answer := login(t, env, "owner-without", "owner@example.test", harness.Password)
		answer.Want(204)
	})

	t.Run("then Root needs the app code after the password, and a wrong code is refused", func(t *testing.T) {
		if _, err := env.DB.Exec(context.Background(), "UPDATE instance_settings SET root_two_step=true"); err != nil {
			t.Fatal(err)
		}
		owner := env.SignIn(t, "owner-app", "owner@example.test")
		c, answer := login(t, env, "owner-again", "owner@example.test", harness.Password)
		var next struct {
			Next    string   `json:"next"`
			Methods []string `json:"methods"`
		}
		answer.Want(200).JSON(&next)
		if next.Next != "code" || !slices.Contains(next.Methods, "app") {
			t.Fatalf("the next step is %+v; Root set up an app before", next)
		}
		// The password alone is no session.
		c.Get(t, "/api/me").Want(401)
		c.Post(t, "/api/auth/step/code", map[string]string{"kind": "app", "code": "000000"}).Want(403)
		// Setting it up used this window's code, and each code works once, so the next window's is the one to use.
		code := auth.Code(owner.AppSecret, time.Now().Unix()/30+1)
		c.Post(t, "/api/auth/step/code", map[string]string{"kind": "app", "code": code}).Want(204)
		c.Get(t, "/api/me").Want(200)
	})

	t.Run("an app whose secret can't be read any more still asks for a second step, and a reset lets the person in", func(t *testing.T) {
		ctx := context.Background()
		// As after KAM_SECRET_KEY was lost and another one accepted.
		if _, err := env.DB.Exec(ctx, "UPDATE two_steps SET sealed_secret=decode(repeat('00',48),'hex') WHERE confirmed"); err != nil {
			t.Fatal(err)
		}
		c, answer := login(t, env, "owner-unreadable", "owner@example.test", harness.Password)
		if next := answer.Want(200).Map(); next["next"] != "code" {
			t.Fatalf("the next step is %v", next)
		}
		refused := c.Post(t, "/api/auth/step/code", map[string]string{"kind": "app", "code": "123456"}).Want(409)
		if !strings.Contains(string(refused.Body), "recovery code") {
			t.Errorf("the refusal names no way in: %s", refused.Body)
		}
		c.Post(t, "/api/auth/step/setup", nil).Want(409)
		c.Get(t, "/api/me").Want(401)
		if err := accounts.ResetAccount(ctx, env.DB, "owner@example.test", harness.Password); err != nil {
			t.Fatal(err)
		}
		if _, err := env.DB.Exec(ctx, "UPDATE instance_settings SET root_two_step=true"); err != nil {
			t.Fatal(err)
		}
		// The reset ended the owner's sessions, so the owner signs in again for the tests after this one.
		people.Owner = env.SignIn(t, "owner-reset", "owner@example.test")
		people.Owner.Get(t, "/api/me").Want(200)
	})

	t.Run("a second step can't be taken without the password first", func(t *testing.T) {
		env.NewClient("skipper").Post(t, "/api/auth/step/code", map[string]string{"kind": "app", "code": "123456"}).Want(401)
	})

	t.Run("signing out ends the session, also for a copy of its cookie", func(t *testing.T) {
		c, answer := login(t, env, "leaver", "outsider@example.test", harness.Password)
		answer.Want(204)
		cookie := accessCookie(t, answer)
		c.Get(t, "/api/me").Want(200)
		if mark := signedInMark(t, c.Post(t, "/api/oauth/logout", nil).Want(204)); mark.MaxAge >= 0 {
			t.Errorf("signing out keeps the mark for the page: %+v", mark)
		}
		c.Get(t, "/api/me").Want(401)
		// The browser forgets the cookie; the token in it must stop working as well.
		header := http.Header{"Cookie": {cookie.Name + "=" + cookie.Value}}
		env.NewClient("cookie thief").Send(t, "POST", "/api/two-step/prefer", "application/json", []byte(`{"kind":"app"}`), header).Want(401)
		people.Outsider.Get(t, "/api/me").Want(200)
	})

	t.Run("no session gets 401 with a challenge on every private route", func(t *testing.T) {
		anyone := env.NewClient("anyone")
		for _, path := range []string{"/api/me", "/api/two-step", "/api/settings/roles", "/api/v1/projects"} {
			answer := anyone.Get(t, path).Want(401)
			// RFC 9110 §11.6.1: a 401 carries WWW-Authenticate.
			if !strings.HasPrefix(answer.Header.Get("WWW-Authenticate"), "Bearer") {
				t.Errorf("%s: WWW-Authenticate is %q", path, answer.Header.Get("WWW-Authenticate"))
			}
		}
		// RFC 6750 §3.1: a token that doesn't work says invalid_token.
		answer := env.NewClient("program").WithToken("not-a-token").Get(t, "/api/me").Want(401)
		if !strings.Contains(answer.Header.Get("WWW-Authenticate"), `error="invalid_token"`) {
			t.Errorf("a bad token's challenge is %q", answer.Header.Get("WWW-Authenticate"))
		}
	})

	t.Run("a forgotten password is reset through the mailed link, which ends other sessions", func(t *testing.T) {
		invite(t, env, people.Admin, "Fay Forgetful", "forgetful@example.test")
		before := env.SignIn(t, "forgetful", "forgetful@example.test")
		// The same answer for an account that doesn't exist, so nobody learns which addresses have one.
		env.NewClient("anyone").Post(t, "/api/auth/forgot", map[string]string{"login": "nobody@example.test"}).Want(204)
		env.NewClient("forgetful").Post(t, "/api/auth/forgot", map[string]string{"login": "forgetful@example.test"}).Want(204)
		match := mailedToken.FindStringSubmatch(env.Mail.To(t, "forgetful@example.test").Body)
		if match == nil {
			t.Fatal("the reset email has no /password# link")
		}
		token := match[1]
		var shown struct {
			Name string `json:"name"`
			Code bool   `json:"code"`
		}
		env.NewClient("forgetful").Post(t, "/api/auth/password-link", map[string]string{"token": token}).Want(200).JSON(&shown)
		if shown.Name != "Fay Forgetful" || shown.Code {
			t.Errorf("the link shows %+v", shown)
		}
		fresh := env.NewClient("forgetful")
		fresh.Post(t, "/api/auth/password", map[string]string{"token": token, "password": "short"}).Want(422)
		fresh.Post(t, "/api/auth/password", map[string]string{"token": token, "password": newPassword}).Want(204)
		// The link works once.
		fresh.Post(t, "/api/auth/password", map[string]string{"token": token, "password": newPassword}).Want(404)
		_, old := login(t, env, "forgetful", "forgetful@example.test", harness.Password)
		old.Want(401)
		_, now := login(t, env, "forgetful", "forgetful@example.test", newPassword)
		now.Want(204)
		before.Post(t, "/api/two-step/prefer", map[string]string{"kind": "app"}).Want(401)
	})

	t.Run("someone signed in changes their own password and stays signed in", func(t *testing.T) {
		invite(t, env, people.Admin, "Cal Changer", "changer@example.test")
		c := env.SignIn(t, "changer", "changer@example.test")
		var link struct {
			Link string `json:"link"`
		}
		c.Post(t, "/api/password-link", nil).Want(200).JSON(&link)
		_, token, _ := strings.Cut(link.Link, "#")
		var answer struct {
			SignedIn bool `json:"signedIn"`
		}
		c.Post(t, "/api/auth/password", map[string]string{"token": token, "password": newPassword}).Want(200).JSON(&answer)
		if !answer.SignedIn {
			t.Error("changing one's own password signed this session out")
		}
		c.Get(t, "/api/me").Want(200)
		_, now := login(t, env, "changer", "changer@example.test", newPassword)
		now.Want(204)
	})

	t.Run("an emailed code works as the second step", func(t *testing.T) {
		// Root switches the email step on. Saving the rules saves all of them, so everything read is sent back.
		rules := people.Owner.Get(t, "/api/settings/rules").Want(200).Map()
		if rules["emailWorks"] != true {
			t.Skip("email does not work on this server")
		}
		delete(rules, "emailWorks")
		delete(rules, "passkeysWork")
		rules["stepEmail"] = true
		people.Owner.Post(t, "/api/settings/rules", rules).Want(204)

		invite(t, env, people.Admin, "Mo Mailer", "mailer@example.test")
		c := env.SignIn(t, "mailer", "mailer@example.test")
		// Adding a second step needs proof that it is them: before one exists, that is the password.
		c.Post(t, "/api/two-step/prove", map[string]string{"password": harness.Password}).Want(204)
		c.Post(t, "/api/two-step/email", nil).Want(204)
		code := env.Mail.To(t, "mailer@example.test").Code(t)
		c.Post(t, "/api/two-step/confirm", map[string]string{"kind": "email", "code": code}).Want(200)

		again, answer := login(t, env, "mailer", "mailer@example.test", harness.Password)
		var next struct {
			Next    string   `json:"next"`
			Methods []string `json:"methods"`
		}
		answer.Want(200).JSON(&next)
		if next.Next != "code" || !slices.Contains(next.Methods, "email") {
			t.Fatalf("the next step is %+v", next)
		}
		again.Post(t, "/api/auth/step/email", nil).Want(204)
		code = env.Mail.To(t, "mailer@example.test").Code(t)
		wrong := "000000"
		if code == wrong {
			wrong = "111111"
		}
		again.Post(t, "/api/auth/step/code", map[string]string{"kind": "email", "code": wrong}).Want(403)
		again.Post(t, "/api/auth/step/code", map[string]string{"kind": "email", "code": code}).Want(204)
		again.Get(t, "/api/me").Want(200)
		// A code works once.
		third, answer := login(t, env, "mailer", "mailer@example.test", harness.Password)
		answer.Want(200)
		third.Post(t, "/api/auth/step/code", map[string]string{"kind": "email", "code": code}).Want(403)
	})
}
