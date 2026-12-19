package oauth

import (
	"slices"
	"strings"
	"testing"
)

func TestNeeded(t *testing.T) {
	const at = "/api/v1/"
	for _, one := range []struct{ method, path, want string }{
		{"GET", at + "projects/:key/board", ReadItems},
		{"GET", at + "projects/:key/items/:item/summary", ReadItems},
		{"POST", at + "projects", ManageProjects},
		{"POST", at + "projects/:key/items", CreateItems},
		{"POST", at + "projects/:key/items/:item/children", CreateItems},
		{"POST", at + "projects/:key/items/:item", ChangeItems},
		{"POST", at + "projects/:key/bulk-move", ChangeItems},
		{"POST", at + "projects/:key/items/:item/comments/:comment/remove", WriteComments},
		{"POST", at + "projects/:key/items/:item/slack-threads/:thread/share", WriteComments},
		{"POST", at + "projects/:key/items/:item/slack-threads/:thread", ChangeItems},
		{"POST", at + "projects/:key/labels", ManageProjects},
		{"POST", at + "projects/:key/modules/:module", ManageProjects},
		{"POST", at + "projects/:key/modules/:module/items", ChangeItems},
		{"GET", at + "wiki/:page", ReadWiki},
		{"POST", at + "wiki-files/attachments", WriteWiki},
		{"GET", at + "files/:file", ReadItems + " " + ReadWiki},
		{"GET", at + "my-work", ReadInbox},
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
		rights, open := Needed(one.method, one.path)
		got := strings.Join(rights, " ")
		if !open {
			got = "no"
		}
		if got != one.want {
			t.Errorf("%s %s: got %q, want %q", one.method, one.path, got, one.want)
		}
	}
}

func TestRights(t *testing.T) {
	if got := Counts(AllRights, []string{"wiki.read"}); slices.Contains(got, WriteWiki) || len(got) != len(AllRights)-1 {
		t.Error(got)
	}
	if got := Blocked(AllRights, []string{"*"}); len(got) != 0 {
		t.Error(got)
	}
	if ValidRights(nil, AllRights) || ValidRights([]string{ReadItems, ReadItems}, AllRights) || ValidRights([]string{WriteWiki}, MCPRights) || !ValidRights(MCPRights, AllRights) {
		t.Error("wrong rights pass")
	}
	if Writes(reads) || !Writes([]string{WriteComments}) {
		t.Error("reading is mixed up with changing")
	}
}
