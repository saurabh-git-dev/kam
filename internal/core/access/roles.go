// Package access knows what a role allows.
package access

import (
	"context"
	"slices"

	shared "kam/internal/core/app/queries"
	"kam/internal/platform/support"
)

const (
	RootRole   = "root"
	Everything = "*"
)

// What a role can allow. The first list is about kam as a whole. Each of the second also works in an kam role, where it
// counts in every project.
var (
	InstancePermissions = []string{"people.manage", "people.delete", "roles.manage", "apps.create", "mcp.use", "integrations.manage", "brand.manage", "signin.manage", "backups.manage", "jobs.manage", "ai.manage", "pilot.manage", "pilot.use", "history.read", "projects.create", "projects.delete", "wiki.read", "wiki.write", "wiki.manage", "reminders.read", "reminders.write", "memories.read", "memories.write"}
	ProjectPermissions  = []string{"project.read", "comments.write", "items.write", "project.manage", "members.manage", "repositories.manage"}
	// RetiredPermissions guard nothing and are not offered. They are only accepted because stored roles still hold
	// them, and go away with their seeded rows when the migrations are next started again.
	RetiredPermissions = []string{"apps.manage"}
	// OAuthGrantable are the only permissions that an OAuth app may ever be given, and only those its person has.
	// Changing this list counts at once, without anyone connecting again.
	OAuthGrantable = []string{"project.read", "items.write", "comments.write", "wiki.read", "wiki.write", "mcp.use", "reminders.read", "reminders.write", "memories.read", "memories.write"}
	// The first is of no use without the second.
	Needs = map[string]string{"people.delete": "people.manage", "reminders.write": "reminders.read", "memories.write": "memories.read", "wiki.write": "wiki.read", "wiki.manage": "wiki.write", "comments.write": "project.read", "items.write": "project.read", "project.manage": "project.read", "members.manage": "project.read", "repositories.manage": "project.read"}
)

func Can(permissions []string, wanted string) bool {
	return slices.Contains(permissions, Everything) || slices.Contains(permissions, wanted)
}

// Covers tells whether someone has everything in a role. Nobody gives, changes or takes over more than they have.
func Covers(permissions, wanted []string) bool {
	return !slices.ContainsFunc(wanted, func(one string) bool { return !Can(permissions, one) })
}

const TooStrong = support.Refusal("This role allows things that you cannot do yourself, so you cannot give, change or remove it.")

// MayGive checks a role that someone wants to give to a person or a machine account. db is the database or the
// transaction of the change.
func MayGive(ctx context.Context, db shared.DBTX, giver []string, role string) error {
	row, err := shared.New(db).RolePermissions(ctx, shared.RolePermissionsParams{Kind: "instance", ID: role})
	if err == nil && !Covers(giver, row.Permissions) {
		err = TooStrong
	}
	return err
}

func WithNeeds(list []string, one string) []string {
	for ; one != ""; one = Needs[one] {
		if !slices.Contains(list, one) {
			list = append(list, one)
		}
	}
	return list
}
