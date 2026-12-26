//go:build e2e

package mcp

import (
	"regexp"
	"strings"
	"testing"

	"kam/test/harness"
)

// TestNoEmails reads people, an item, its comments and its history as agents of a member and of a viewer: no answer
// carries anyone's email.
func TestNoEmails(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	mayConnect(t, people.Owner, people.Member, people.Viewer)
	writer := env.NewClient("member's agent").WithToken(connect(t, env, people.Member, []string{"project.read", "items.write", "comments.write"}))
	reader := env.NewClient("viewer's agent").WithToken(connect(t, env, people.Viewer, []string{"project.read"}))

	list := mustUse(t, writer, "list_members", object{"project": harness.Project})
	ada := regexp.MustCompile(`(?m)^Ada Admin · ID (\S+)$`).FindStringSubmatch(list)
	if ada == nil {
		t.Fatal(list)
	}
	key := regexp.MustCompile(harness.Project + `-\d+`).FindString(mustUse(t, writer, "create_items", object{"project": harness.Project,
		"items": []object{{"title": "Who is who", "description": "For [@Ada Admin](person:" + ada[1] + ")", "assignees": []string{ada[1]}}}}))
	if key == "" {
		t.Fatal("no item was made")
	}
	mustUse(t, writer, "comment_on_item", object{"key": key, "comment": "Over to [@Ada Admin](person:" + ada[1] + ")"})

	for _, agent := range []*harness.Client{writer, reader} {
		t.Run(agent.Name+" gets no emails", func(t *testing.T) {
			for tool, input := range map[string]object{
				"list_members":     {"project": harness.Project},
				"get_item":         {"key": key},
				"list_comments":    {"key": key},
				"list_activities":  {"key": key},
				"search_items":     {"query": "Who is who"},
				"list_items":       {"project": harness.Project},
				"project_overview": {"project": harness.Project},
			} {
				if answer := mustUse(t, agent, tool, input); strings.Contains(answer, "@example.test") {
					t.Errorf("%s gives an email: %s", tool, answer)
				}
			}
		})
	}
}
