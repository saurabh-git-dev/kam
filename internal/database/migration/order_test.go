package migration

import (
	"slices"
	"strings"
	"testing"
)

// Each of core's migrations runs, then the providers' that need it, by provider and number.
func TestOrder(t *testing.T) {
	all := []Owner{
		{Name: "core", Files: []File{{Owner: "core", Name: "0001_core_tables.sql", Number: 1}, {Owner: "core", Name: "0002_items_names.sql", Number: 2}, {Owner: "core", Name: "0003_items_more.sql", Number: 3}}},
		{Name: "slack", Files: []File{{Owner: "slack", Name: "0001_slack_tables.sql", Number: 1, Needs: "core/0001_core_tables"}, {Owner: "slack", Name: "0002_slack_more.sql", Number: 2, Needs: "core/0003_items_more"}}},
		{Name: "github", Files: []File{{Owner: "github", Name: "0001_github_tables.sql", Number: 1, Needs: "core/0001_core_tables"}}},
	}
	var got []string
	for _, f := range Order(all) {
		got = append(got, f.ID())
	}
	want := []string{"core/0001", "github/0001", "slack/0001", "core/0002", "core/0003", "slack/0002"}
	if !slices.Equal(got, want) {
		t.Errorf("order %v, want %v", got, want)
	}
}

// In today's migrations, each integration's chain comes right after the migration of core it needs, or after another
// integration's that needs the same one, and in its own order.
func TestOrderOfToday(t *testing.T) {
	all, err := Owners()
	if err != nil {
		t.Fatal(err)
	}
	order := Order(all)
	count := 0
	for _, o := range all {
		count += len(o.Files)
	}
	if len(order) != count {
		t.Fatalf("the order has %d migrations, the owners %d", len(order), count)
	}
	core, last := "", map[string]int{}
	for _, f := range order {
		if f.Owner == "core" {
			core = "core/" + strings.TrimSuffix(f.Name, ".sql")
			continue
		}
		if f.Needs != core {
			t.Errorf("%s runs after %s, but needs %s", f.ID(), core, f.Needs)
		}
		if f.Number != last[f.Owner]+1 {
			t.Errorf("%s runs out of its own order", f.ID())
		}
		last[f.Owner] = f.Number
	}
}
