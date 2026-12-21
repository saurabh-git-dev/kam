//go:build e2e

package mcp

import (
	"strings"
	"testing"

	"kam/test/harness"
)

// TestClear takes values off an item again.
func TestClear(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	agent := env.NewClient("agent").WithToken(connect(t, env, people.Admin, []string{"project.read", "items.write"}))
	project := "/api/v1/projects/" + harness.Project
	people.Admin.Post(t, project+"/labels", object{"name": "Stage", "color": "#336699"}).Want(200, 201, 204)
	people.Admin.Post(t, project+"/modules", object{"name": "Venue"}).Want(200, 201, 204)
	people.Admin.Post(t, project+"/cycles", object{"name": "Week 1", "startDate": "2030-01-01", "endDate": "2030-01-07"}).Want(200, 201, 204)
	key := harness.Project + "-1"
	shows := func(values ...string) (shown []string) {
		t.Helper()
		now, _, _ := strings.Cut(mustUse(t, agent, "get_item", object{"key": key}), "\n\n")
		for _, value := range values {
			if strings.Contains(now, value) {
				shown = append(shown, value)
			}
		}
		return shown
	}
	values := []string{"Stage", "Venue", "Week 1", "2030-01-05", "Max Member"}
	mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Talk", "labels": []string{"Stage"}, "module": "Venue", "cycle": "Week 1", "due_date": "2030-01-05", "assignees": []string{"Max Member"}}}})
	if got := shows(values...); len(got) != len(values) {
		t.Fatalf("only %q were set", got)
	}
	mustUse(t, agent, "update_items", object{"changes": []object{{"key": key, "remove_labels": []string{"Stage"}, "module": "", "cycle": "", "due_date": "", "remove_assignees": []string{"Max Member"}}}})
	if got := shows(values...); len(got) != 0 {
		t.Errorf("%q stayed", got)
	}
}
