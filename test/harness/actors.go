//go:build e2e

package harness

import (
	"context"
	"encoding/base32"
	"slices"
	"testing"
	"time"

	"kam/internal/contracts/auth"
	"kam/internal/core/accounts"
)

// Password is every seeded person's password. It exists only in test databases.
const Password = "e2e-password-not-secret"

// Project is the project that the member and the viewer belong to.
const Project = "ETE"

// Actors are the kinds of people a suite tests with, each signed in with their own session.
type Actors struct {
	Owner    *Client // Root: everything
	Admin    *Client // Admin of this kam
	Member   *Client // Member, and a member of Project
	Viewer   *Client // Viewer, and a guest of Project
	Outsider *Client // Member of this kam, in no project
}

// Seed makes the people and the project, and signs each person in over HTTP.
func (e *Env) Seed(t *testing.T) Actors {
	t.Helper()
	e.person(t, "owner@example.test", "Olive Owner", "admin")
	if _, err := accounts.RootAccount(context.Background(), e.DB, e.URL, "owner@example.test"); err != nil {
		t.Fatalf("make the owner root: %v", err)
	}
	e.person(t, "admin@example.test", "Ada Admin", "admin")
	e.person(t, "member@example.test", "Max Member", "member")
	e.person(t, "viewer@example.test", "Vic Viewer", "viewer")
	e.person(t, "outsider@example.test", "Oz Outsider", "member")
	a := Actors{
		Owner:    e.SignIn(t, "owner", "owner@example.test"),
		Admin:    e.SignIn(t, "admin", "admin@example.test"),
		Member:   e.SignIn(t, "member", "member@example.test"),
		Viewer:   e.SignIn(t, "viewer", "viewer@example.test"),
		Outsider: e.SignIn(t, "outsider", "outsider@example.test"),
	}
	a.Admin.Post(t, "/api/v1/projects", map[string]string{"key": Project, "name": "End to end"}).Want(201)
	a.Admin.Post(t, "/api/v1/projects/"+Project+"/members", map[string]string{"email": "member@example.test", "role": "member"}).Want(204)
	a.Admin.Post(t, "/api/v1/projects/"+Project+"/members", map[string]string{"email": "viewer@example.test", "role": "viewer"}).Want(204)
	return a
}

// person adds someone with a password, as kam account add does.
func (e *Env) person(t *testing.T, email, name, role string) {
	t.Helper()
	hash, err := auth.HashPassword(Password)
	if err != nil {
		t.Fatal(err)
	}
	if err := accounts.InvitePerson(context.Background(), e.DB, accounts.InvitePersonParams{Email: email, Name: name, Role: role, PasswordHash: &hash}); err != nil {
		t.Fatalf("add %s: %v", email, err)
	}
}

// SignIn signs a person in with their password and gives their client.
func (e *Env) SignIn(t *testing.T, name, email string) *Client {
	t.Helper()
	c := e.NewClient(name)
	answer := c.Post(t, "/api/auth/login", map[string]string{"login": email, "password": Password}).Want(204, 200)
	if answer.Status == 200 {
		var next struct {
			Methods []string `json:"methods"`
			Next    string   `json:"next"`
		}
		answer.JSON(&next)
		if next.Next != "setup" || !slices.Contains(next.Methods, "app") {
			t.Fatalf("%s must take a second step the harness can't take yet: %s", email, short(answer.Body))
		}
		// Someone who must use a second step sets up an authenticator app, as a person would with their phone.
		var setup struct {
			Key string `json:"key"`
		}
		c.Post(t, "/api/auth/step/setup", nil).Want(200).JSON(&setup)
		secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(setup.Key)
		if err != nil {
			t.Fatalf("the app key %q is not base32: %v", setup.Key, err)
		}
		c.AppSecret = secret
		c.Post(t, "/api/auth/step/confirm", map[string]string{"kind": "app", "code": c.AppCode()}).Want(200)
	}
	c.Get(t, "/api/me").Want(200)
	return c
}

// AppCode is the authenticator app's code for now, for someone who set one up.
func (c *Client) AppCode() string {
	return auth.Code(c.AppSecret, time.Now().Unix()/30)
}
