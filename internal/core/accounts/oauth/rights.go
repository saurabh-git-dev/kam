package oauth

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"kam/internal/core/access"
	"kam/internal/core/app"
	shared "kam/internal/core/app/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What an app may do is named with the permissions of roles: a part of access.OAuthGrantable that its person has. The owner
// of an app decides what it can ask for, and the person who signs in decides what it gets. Both only take away: an app
// never has more than the person has at that moment. Someone's own inbox and My work need none.
const (
	ReadProject   = "project.read"
	WriteItems    = "items.write"
	WriteComments = "comments.write"
	ReadWiki      = "wiki.read"
	WriteWiki     = "wiki.write"
	UseMCP        = "mcp.use"
	// Someone's own reminders.
	ReadReminders  = "reminders.read"
	WriteReminders = "reminders.write"
	// What Pilot remembers for someone.
	ReadMemories  = "memories.read"
	WriteMemories = "memories.write"
	// CreateApps is what a role has to allow for someone to make apps of their own. No app is given it.
	CreateApps = "apps.create"
)

var (
	MCPRights = []string{ReadProject, WriteItems, WriteComments, ReadWiki, ReadReminders, WriteReminders, ReadMemories, WriteMemories}
	reads     = []string{ReadProject, ReadWiki, ReadReminders, ReadMemories}
)

func only(rights []string, keep func(string) bool) []string {
	kept := []string{}
	for _, one := range rights {
		if keep(one) {
			kept = append(kept, one)
		}
	}
	return kept
}

func Both(a, b []string) []string {
	return only(a, func(one string) bool { return slices.Contains(b, one) })
}

func Reads(rights []string) []string { return Both(rights, reads) }

func Writes(rights []string) bool { return len(Reads(rights)) < len(rights) }

func ValidRights(chosen, from []string) bool {
	return len(chosen) > 0 && len(chosen) <= len(from) && len(Both(chosen, from)) == len(chosen) && len(Both(from, chosen)) == len(chosen)
}

// Offered are the permissions of the list that may be given to an app of someone who has these anywhere: kam-wide,
// or in at least one project.
func Offered(list, has []string) []string {
	return only(Both(list, access.OAuthGrantable), func(one string) bool { return access.Can(has, one) })
}

// Counts are the rights that an app has at this moment: those on the allow-list that its person's role allows now.
// A project permission is checked in each project, so it counts here.
func Counts(rights, permissions []string) []string {
	return only(Both(rights, access.OAuthGrantable), func(one string) bool {
		return slices.Contains(access.ProjectPermissions, one) || access.Can(permissions, one)
	})
}

const MCPOff = "MCP is switched off in this " + product.Name + ". The people who run it can switch it on under External Apps in the settings."

const StoppedApp = "This app does not work now. OAuth apps are switched off in this " + product.Name + ", or the role of its owner does not allow them."

func MCPProblem(on bool, permissions []string) string {
	if !on {
		return MCPOff
	}
	if !access.Can(permissions, UseMCP) {
		return "Your role does not allow MCP. An admin can give you a role that does."
	}
	return ""
}

// Needed are the rights for an address of the API. Apps never reach settings, accounts, Pilot or anything new until it is added
// here. Commenting is the route's flag base.Commenting: in a project it needs only the right to write comments.
func Needed(method, path string, commenting bool) (rights []string, open bool) {
	read := method == http.MethodGet
	if read && path == "/api/me" {
		return nil, true
	}
	rest, ok := strings.CutPrefix(path, "/api/v1/")
	if !ok {
		return nil, false
	}
	area, below, _ := strings.Cut(rest, "/")
	choose := func(get, post string) ([]string, bool) {
		if read {
			return []string{get}, true
		}
		return []string{post}, post != ""
	}
	switch area {
	case "files":
		// Files of items and of wiki pages, whatever is asked for.
		return []string{ReadProject, ReadWiki}, read
	case "wiki", "wiki-files":
		return choose(ReadWiki, WriteWiki)
	case "reminders":
		return choose(ReadReminders, WriteReminders)
	case "inbox", "my-work":
		// Someone's own; any app that acts for them may use it.
		return nil, true
	case "search", "item-references":
		return choose(ReadProject, "")
	case "projects":
		if commenting {
			return choose(ReadProject, WriteComments)
		}
		return choose(ReadProject, projectRight(below))
	}
	return nil, false
}

// projectRight is for addresses that change something in a project. It is empty where no app may.
func projectRight(path string) string {
	_, path, _ = strings.Cut(path, "/")
	item, inItem := strings.CutPrefix(path, "items/:item")
	switch {
	case path == "pilot" || path == "summary" || item == "/summary" || strings.HasPrefix(path, "members"), path == "archived", path == "delete", path == "imports/:id/suggest":
		// These cost money, change who may do what, or end a project.
		return ""
	case path == "items" || item == "/children":
		return WriteItems
	case strings.HasPrefix(item, "/comments"):
		return WriteComments
	case inItem, strings.HasPrefix(path, "bulk-"), path == "archive", path == "cycle-items", path == "modules/:module/items":
		return WriteItems
	}
	// Off the allow-list, so no OAuth app gets it; a machine account's role decides for its key.
	return "project.manage"
}

func (s Service) Has(ctx context.Context, person app.Person) ([]string, error) {
	inProjects, err := s.Shared().ProjectPermissionsAnywhere(ctx, person.ID)
	return append(slices.Clone(person.Permissions), inProjects...), err
}

// PersonOf finds who an app acts for, when it may use this right over MCP now for what it asked for earlier, and else
// gives pgx.ErrNoRows. The person, the app, their access and the rules of this kam all count as they are at this moment.
func (s Service) PersonOf(ctx context.Context, grant uuid.UUID, right string) (uuid.UUID, error) {
	person, err := s.Shared().SessionPerson(ctx, shared.SessionPersonParams{GrantID: support.Maybe(grant)})
	if err != nil {
		return uuid.Nil, err
	}
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	if person.Role == "" || person.Stopped || person.MustLink || MCPProblem(settings.Mcp, person.Permissions) != "" ||
		!slices.Contains(Counts(person.Rights, person.Permissions), right) {
		return uuid.Nil, pgx.ErrNoRows
	}
	return person.ID, nil
}
