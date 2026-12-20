package migration

import (
	"slices"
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
