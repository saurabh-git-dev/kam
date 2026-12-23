//go:build e2e

package mcp

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"kam/test/harness"
)

// TestReplies answers comments as an agent does, with the IDs that list_comments gives it.
func TestReplies(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	agent := env.NewClient("agent").WithToken(connect(t, env, people.Admin, []string{"project.read", "items.write", "comments.write"}))

	keys := regexp.MustCompile(harness.Project+`-\d+`).FindAllString(mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Talk"}, {"title": "Other"}}}), -1)
	key, other := keys[0], keys[len(keys)-1]
	if key == other {
		t.Fatal(keys)
	}
	// number finds the comment with this text, and how deep in a thread it is.
	number := func(comment string) (int, bool) {
		t.Helper()
		found := regexp.MustCompile(`(?m)^( *)Comment (\d+), .*: ` + regexp.QuoteMeta(comment) + `$`).FindStringSubmatch(mustUse(t, agent, "list_comments", object{"key": key}))
		if found == nil {
			t.Fatalf("no comment %q", comment)
		}
		id, _ := strconv.Atoi(found[2])
		return id, found[1] != ""
	}

	mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "Is it fixed?"})
	first, _ := number("Is it fixed?")
	mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "A new thread"})
	mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "Yes", "reply_to": first})
	answer, inside := number("Yes")
	if !inside {
		t.Error("the answer is not in the thread")
	}
	if _, inside := number("A new thread"); inside {
		t.Error("a comment without reply_to is in a thread")
	}
	mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "Thanks", "reply_to": answer})
	if _, inside := number("Thanks"); !inside {
		t.Error("an answer to an answer is not in the thread")
	}

	if got := mustUse(t, agent, "get_comment", object{"key": key, "comment": answer}); !strings.Contains(got, "Is it fixed?") || !strings.Contains(got, "Thanks") || strings.Contains(got, "A new thread") {
		t.Errorf("want the whole thread and no other: %s", got)
	}
	refused(t, agent, "get_comment", object{"key": other, "comment": first}, "no comment with that ID")

	before := mustUse(t, agent, "list_comments", object{"key": key})
	refused(t, agent, "comment_on_item", object{"key": key, "comment": "To nobody", "reply_to": 999999}, "no comment with that ID")
	refused(t, agent, "comment_on_item", object{"key": other, "comment": "To another item", "reply_to": first}, "no comment with that ID")
	if after := mustUse(t, agent, "list_comments", object{"key": key}); after != before {
		t.Errorf("a refused answer was saved: %s", after)
	}
	if got := mustUse(t, agent, "list_comments", object{"key": other}); !strings.Contains(got, "No comments") {
		t.Error(got)
	}
}
