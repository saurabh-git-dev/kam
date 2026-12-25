package oauth

import (
	"strings"
	"testing"
)

func TestNeeded(t *testing.T) {
	const at = "/api/v1/"
	for _, one := range []struct{ method, path, want string }{
		{"GET", at + "projects/:key/board", ReadProject},
		{"GET", at + "projects/:key/items/:item/summary", ReadProject},
		{"POST", at + "projects", "project.manage"},
		{"POST", at + "projects/:key/items", WriteItems},
		{"POST", at + "projects/:key/items/:item/children", WriteItems},
		{"POST", at + "projects/:key/items/:item", WriteItems},
		{"POST", at + "projects/:key/bulk-move", WriteItems},
		{"POST", at + "projects/:key/items/:item/comments/:comment/remove", WriteComments},
		{"POST", at + "projects/:key/items/:item/chat-threads/:thread/share", WriteItems},
		{"POST", at + "projects/:key/labels", "project.manage"},
		{"POST", at + "projects/:key/modules/:module", "project.manage"},
		{"POST", at + "projects/:key/modules/:module/items", WriteItems},
		{"GET", at + "wiki/:page", ReadWiki},
		{"POST", at + "wiki-files/attachments", WriteWiki},
		{"GET", at + "files/:file", ReadProject + " " + ReadWiki},
		{"GET", at + "my-work", ""},
		{"POST", at + "inbox/read", ""},
		{"GET", at + "reminders", ReadReminders},
		{"POST", at + "reminders/:reminder/remove", WriteReminders},
		{"GET", "/api/me", ""},
		{"POST", at + "projects/:key/ai", "no"},
		{"POST", at + "projects/:key/summary", "no"},
		{"POST", at + "projects/:key/items/:item/summary", "no"},
		{"POST", at + "projects/:key/members", "no"},
		{"POST", at + "projects/:key/members/remove", "no"},
		{"POST", at + "search", "no"},
		{"GET", at + "ai/chats", "no"},
		{"GET", at + "webhooks", "no"},
		{"GET", "/api/own-apps", "no"},
		{"POST", "/api/connected-apps/:app", "no"},
		{"GET", "/api/settings/machines", "no"},
	} {
		rights, open := Needed(one.method, one.path, false)
		got := strings.Join(rights, " ")
		if !open {
			got = "no"
		}
		if got != one.want {
			t.Errorf("%s %s: got %q, want %q", one.method, one.path, got, one.want)
		}
	}
}

// A route about an item that only posts a comment, such as a provider's that shares one in a chat thread, says so with
// its flag, whatever its path.
func TestNeededCommenting(t *testing.T) {
	const share = "/api/v1/projects/:key/items/:item/chat-threads/:thread/share"
	if rights, open := Needed("POST", share, true); !open || strings.Join(rights, " ") != WriteComments {
		t.Errorf("a commenting route: %v %v", rights, open)
	}
	if rights, open := Needed("GET", share, true); !open || strings.Join(rights, " ") != ReadProject {
		t.Errorf("reading a commenting route: %v %v", rights, open)
	}
	if _, open := Needed("POST", "/api/v1/webhooks", true); open {
		t.Error("the flag opens only project routes")
	}
}

func TestRights(t *testing.T) {
	// The allow-list and the role decide: a project permission is checked in each project.
	all := []string{ReadProject, WriteItems, WriteComments, ReadWiki, WriteWiki, "project.manage", "roles.manage", ReadReminders, WriteReminders}
	if got := Counts(all, []string{"wiki.read", "roles.manage"}); strings.Join(got, " ") != "project.read items.write comments.write wiki.read reminders.read reminders.write" {
		t.Error(got)
	}
	// Only what the person has anywhere, and only what an app may ever be given. Everyone has their own reminders.
	if got := Offered(all, []string{"*"}); strings.Join(got, " ") != "project.read items.write comments.write wiki.read wiki.write reminders.read reminders.write" {
		t.Error(got)
	}
	if got := Offered(all, []string{"project.read", "wiki.read", "roles.manage"}); strings.Join(got, " ") != "project.read wiki.read reminders.read reminders.write" {
		t.Error(got)
	}
	if ValidRights(nil, all) || ValidRights([]string{ReadProject, ReadProject}, all) || ValidRights([]string{WriteWiki}, MCPRights) || !ValidRights(MCPRights, all) {
		t.Error("wrong rights pass")
	}
	if Writes(reads) || !Writes([]string{WriteComments}) {
		t.Error("reading is mixed up with changing")
	}
}
