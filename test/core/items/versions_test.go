//go:build e2e

package items

import (
	"context"
	"strconv"
	"testing"

	"kam/test/harness"
)

// Every save of a description or a comment is a version, written by the server; a deleted comment keeps its versions.
func TestTextVersions(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	var b board
	people.Member.Get(t, project+"/board").Want(200).JSON(&b)
	var made struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, project+"/items", map[string]any{"title": "Versions", "stateId": b.States[0].ID}).Want(201).JSON(&made)
	item := project + "/items/" + made.ID
	versions := func(comment string) string {
		t.Helper()
		var got string
		err := env.DB.QueryRow(context.Background(), `SELECT coalesce(string_agg(v.version||':'||v.body||':'||u.name,' | ' ORDER BY v.version),'')
FROM item_text_versions v JOIN people u ON u.id=v.edited_by WHERE v.item_id=$1::uuid AND v.comment_id IS NOT DISTINCT FROM nullif($2,'')::bigint`, made.ID, comment).Scan(&got)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	// Saves by one person within 15 minutes are one version, as they are one entry in the history.
	people.Member.Post(t, item+"/description", map[string]any{"description": "First", "was": ""}).Want(204)
	people.Member.Post(t, item+"/description", map[string]any{"description": "First draft", "was": "First"}).Want(204)
	people.Admin.Post(t, item+"/description", map[string]any{"description": "Second", "was": "First draft"}).Want(204)
	people.Admin.Post(t, item+"/description", map[string]any{"description": "Second", "was": "Second"}).Want(204)
	if got, want := versions(""), "1:First draft:Max Member | 2:Second:Ada Admin"; got != want {
		t.Fatalf("description versions: %q, want %q", got, want)
	}

	people.Member.Post(t, item+"/comments", map[string]any{"body": "Hello"}).Want(201)
	var d struct {
		History []entry `json:"history"`
	}
	people.Member.Get(t, item).Want(200).JSON(&d)
	var comment string
	for _, h := range d.History {
		if h.Field == "comment" {
			comment = strconv.FormatInt(h.ID, 10)
		}
	}
	people.Member.Post(t, item+"/comments/"+comment, map[string]any{"body": "Hello again"}).Want(204)
	people.Viewer.Post(t, item+"/comments/"+comment, map[string]any{"body": "Not mine"}).Want(404)
	people.Member.Post(t, item+"/comments/"+comment+"/remove", nil).Want(204)
	if got, want := versions(comment), "1:Hello:Max Member | 2:Hello again:Max Member"; got != want {
		t.Fatalf("comment versions: %q, want %q", got, want)
	}
	people.Member.Get(t, item).Want(200).JSON(&d)
	for _, h := range d.History {
		if h.Field == "comment" {
			t.Fatal("a deleted comment still shows")
		}
	}
}
