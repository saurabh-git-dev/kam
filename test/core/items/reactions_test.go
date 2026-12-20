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
	// The comment carries its reactions: each emoji once, with how many, whether the reader's is among them, and who.
	var d itemHistory
	type reaction struct {
		Emoji string
		Count int
		Mine  bool
	}
	var got []reaction
	read := func(c *harness.Client) {
		t.Helper()
		c.Get(t, item+"/comments").Want(200).JSON(&d)
		got = nil
		for _, r := range d.Comments[0].Reactions {
			got = append(got, reaction{r.Emoji, r.Count, r.Mine})
		}
	}
	read(people.Member)
	comment := d.Comments[0].ID
	reactions := item + "/comments/" + strconv.FormatInt(comment, 10) + "/reactions"

	people.Viewer.Post(t, reactions, map[string]any{"emoji": "🎉", "added": true}).Want(204)
	people.Viewer.Post(t, reactions, map[string]any{"emoji": "🎉", "added": true}).Want(204)
	people.Admin.Post(t, reactions, map[string]any{"emoji": "🎉", "added": true}).Want(204)
	read(people.Viewer)
	if len(got) != 1 || got[0] != (reaction{"🎉", 2, true}) || len(d.Comments[0].Reactions[0].People) != 2 {
		t.Fatalf("one reaction each, the viewer's among them: %+v", got)
	}
	people.Viewer.Post(t, reactions, map[string]any{"emoji": "🎉", "added": false}).Want(204)
	read(people.Viewer)
	if len(got) != 1 || got[0] != (reaction{"🎉", 1, false}) {
		t.Fatalf("the viewer took theirs off: %+v", got)
	}

	people.Member.Post(t, reactions, map[string]any{"emoji": "not an emoji", "added": true}).Want(422)
	people.Member.Post(t, item+"/comments/999999/reactions", map[string]any{"emoji": "👍", "added": true}).Want(404)
	people.Outsider.Post(t, reactions, map[string]any{"emoji": "👍", "added": true}).Want(404)
	env.NewClient("anyone").Post(t, reactions, map[string]any{"emoji": "👍", "added": true}).Want(401)
}
