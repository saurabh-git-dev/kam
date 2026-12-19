package oauth

import (
	"net/http"
	"slices"
	"strings"

	"kam/internal/core/access"
	"kam/internal/platform/product"
)

// What an app may do. The owner of an app decides what it can ask for, and the person who signs in decides what it gets. Both
// only take away: an app never has more than the person has at that moment.
const (
	ReadItems      = "items.read"
	CreateItems    = "items.create"
	ChangeItems    = "items.change"
	WriteComments  = "comments.write"
	ReadWiki       = "wiki.read"
	WriteWiki      = "wiki.write"
	ReadInbox      = "inbox.read"
	WriteInbox     = "inbox.write"
	ManageProjects = "projects.manage"
)

// What a role has to allow.
const (
	UseMCP     = "mcp.use"
	CreateApps = "apps.create"
)

var (
	AllRights = []string{ReadItems, CreateItems, ChangeItems, WriteComments, ReadWiki, WriteWiki, ReadInbox, WriteInbox, ManageProjects}
	// MCPRights are those that the MCP server has tools for.
	MCPRights = []string{ReadItems, CreateItems, ChangeItems, WriteComments, ReadWiki}
	reads     = []string{ReadItems, ReadWiki, ReadInbox}
	// Permissions of a role that a right is of no use without. What someone may do in a project is checked there.
	rolePermission = map[string]string{ReadWiki: "wiki.read", WriteWiki: "wiki.write"}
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

// Both are the rights that are in the two lists.
func Both(a, b []string) []string {
	return only(a, func(one string) bool { return slices.Contains(b, one) })
}

// Reads leaves out everything that changes something.
func Reads(rights []string) []string { return Both(rights, reads) }

// Writes tells whether one of the rights changes something.
func Writes(rights []string) bool { return len(Reads(rights)) < len(rights) }

// ValidRights checks what a person chose against what they could choose from.
func ValidRights(chosen, from []string) bool {
	return len(chosen) > 0 && len(chosen) <= len(from) && len(Both(chosen, from)) == len(chosen) && len(Both(from, chosen)) == len(chosen)
}

// Blocked are the rights that the role of the person does not allow now. They count again when the role does.
func Blocked(rights, permissions []string) []string {
	return only(rights, func(one string) bool {
		needs := rolePermission[one]
		return needs != "" && !access.Can(permissions, needs)
	})
}

// Counts are the rights that an app has at this moment.
func Counts(rights, permissions []string) []string {
	blocked := Blocked(rights, permissions)
	return only(rights, func(one string) bool { return !slices.Contains(blocked, one) })
}

// MCPOff is why nobody can connect now.
const MCPOff = "MCP is switched off in this " + product.Name + ". The people who run it can switch it on under External Apps in the settings."

// StoppedApp is for an app that a person added.
const StoppedApp = "This app does not work now. OAuth apps are switched off in this " + product.Name + ", or the role of its owner does not allow them."

// MCPProblem tells why someone cannot use MCP now. It is empty when they can.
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
// here.
func Needed(method, path string) (rights []string, open bool) {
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
		return []string{ReadItems, ReadWiki}, read
	case "wiki", "wiki-files":
		return choose(ReadWiki, WriteWiki)
	case "inbox", "my-work":
		return choose(ReadInbox, WriteInbox)
	case "search", "item-references":
		return choose(ReadItems, "")
	case "projects":
		return choose(ReadItems, projectRight(below))
	}
	return nil, false
}

// projectRight is for addresses that change something in a project. It is empty where no app may.
func projectRight(path string) string {
	_, path, _ = strings.Cut(path, "/")
	item, inItem := strings.CutPrefix(path, "items/:item")
	switch {
	case path == "ai" || path == "summary" || item == "/summary" || strings.HasPrefix(path, "members"), path == "archived", path == "delete":
		// These cost money, change who may do what, or end a project.
		return ""
	case path == "items" || item == "/children":
		return CreateItems
	case strings.HasPrefix(item, "/comments"), strings.HasPrefix(item, "/slack-threads") && strings.HasSuffix(item, "/share"):
		// Sharing posts a comment in Slack.
		return WriteComments
	case inItem, strings.HasPrefix(path, "bulk-"), path == "archive", path == "cycle-items", path == "modules/:module/items":
		return ChangeItems
	}
	return ManageProjects
}
