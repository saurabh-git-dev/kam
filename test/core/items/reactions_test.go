//go:build e2e

package items

import (
	"strconv"
	"testing"

	"kam/test/harness"
)

// Reactions on comments: whoever may read the item reacts, once per emoji; nobody outside learns of the comment.
func TestCommentReactions(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	var b board
	people.Member.Get(t, project+"/board").Want(200).JSON(&b)
	var made struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, project+"/items", map[string]any{"title": "Reactions", "stateId": b.States[0].ID}).Want(201).JSON(&made)
	item := project + "/items/" + made.ID
	people.Member.Post(t, item+"/comments", map[string]any{"body": "Shipped"}).Want(201)
	type reaction struct {
		CommentID int64  `json:"commentId"`
		Emoji     string `json:"emoji"`
		Mine      bool   `json:"mine"`
	}
	var d struct {
		History   []entry    `json:"comments"`
		Reactions []reaction `json:"reactions"`
	}
	read := func(c *harness.Client) {
		t.Helper()
		c.Get(t, item+"/comments").Want(200).JSON(&d)
	}
	read(people.Member)
	var comment int64
	for _, h := range d.History {
		if h.Field == "comment" {
			comment = h.ID
		}
	}
	reactions := item + "/comments/" + strconv.FormatInt(comment, 10) + "/reactions"

	people.Viewer.Post(t, reactions, map[string]any{"emoji": "🎉", "added": true}).Want(204)
	people.Viewer.Post(t, reactions, map[string]any{"emoji": "🎉", "added": true}).Want(204)
	people.Admin.Post(t, reactions, map[string]any{"emoji": "🎉", "added": true}).Want(204)
	read(people.Viewer)
	if len(d.Reactions) != 2 || !d.Reactions[0].Mine || d.Reactions[1].Mine || d.Reactions[0].Emoji != "🎉" {
		t.Fatalf("one reaction each, the viewer's marked as theirs: %+v", d.Reactions)
	}
	people.Viewer.Post(t, reactions, map[string]any{"emoji": "🎉", "added": false}).Want(204)
	read(people.Viewer)
	if len(d.Reactions) != 1 || d.Reactions[0].Mine {
		t.Fatalf("the viewer took theirs off: %+v", d.Reactions)
	}

	people.Member.Post(t, reactions, map[string]any{"emoji": "not an emoji", "added": true}).Want(422)
	people.Member.Post(t, item+"/comments/999999/reactions", map[string]any{"emoji": "👍", "added": true}).Want(404)
	people.Outsider.Post(t, reactions, map[string]any{"emoji": "👍", "added": true}).Want(404)
	env.NewClient("anyone").Post(t, reactions, map[string]any{"emoji": "👍", "added": true}).Want(401)
}
