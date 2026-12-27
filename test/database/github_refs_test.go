package database

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const refCommit = "0123abc456789def0123abc456789def01234567"

// testRefsByHand links a branch and a commit of GitHub to an item by their addresses.
func testRefsByHand(t *testing.T, item string, call func(name, method, path, body string) *httptest.ResponseRecorder, view func(name string) development) {
	manual := item + "/development"
	post := func(status int, name, body string) string {
		t.Helper()
		res := call(name, http.MethodPost, manual, body)
		if res.Code != status {
			t.Fatalf("%s POST %s: got %d, want %d: %s", name, body, res.Code, status, res.Body)
		}
		return res.Body.String()
	}
	refs := func() (links, events []string) {
		t.Helper()
		seen := view("owner")
		for _, link := range seen.Links {
			if link.Ref != "" {
				links = append(links, link.Kind+" "+link.Ref+" "+link.Title+" "+link.URL)
			}
		}
		for _, event := range seen.Activity {
			if event.Ref == "" {
				continue
			}
			change := "unlinked"
			if event.Linked {
				change = "linked"
			}
			if event.Automatic || event.Name != "owner" || event.Person == "" {
				t.Fatalf("not noted as the owner's own: %+v", event)
			}
			events = append(events, change+" "+event.Kind+" "+event.Ref)
		}
		return links, events
	}
	expect := func(wantLinks, wantEvents []string) {
		t.Helper()
		links, events := refs()
		if strings.Join(links, "|") != strings.Join(wantLinks, "|") || strings.Join(events, "|") != strings.Join(wantEvents, "|") {
			t.Fatalf("got links %q and history %q, want %q and %q", links, events, wantLinks, wantEvents)
		}
	}

	// Who may not, and what is not there.
	branch := `{"url":"http://www.github.com/example/app/tree/feature/panel/src"}`
	post(404, "viewer", branch)
	post(404, "outsider", branch)
	post(409, "unlinked", branch)
	post(422, "colleague", branch)
	post(422, "owner", `{"url":"https://github.com/example/app/commit/fff0000"}`)
	post(422, "owner", `{"url":"https://github.com/example/app/tree/gone"}`)
	if body := post(422, "owner", `{"url":"https://github.com/example/app/blob/main/README.md"}`); !strings.Contains(body, "issue, pull request, branch or commit") {
		t.Fatalf("an unknown address is refused with %s", body)
	}
	if body := post(422, "owner", `{"url":"https://github.com/example/other/tree/main"}`); !strings.Contains(body, "not linked to the project") {
		t.Fatalf("a repository of no project is refused with %s", body)
	}
	expect(nil, nil)

	// A commit by a short hash, and a branch whose name holds a slash, from an address into one of its folders.
	post(204, "owner", `{"url":"https://github.com/example/app/commit/0123abc"}`)
	post(204, "owner", branch)
	post(204, "owner", branch)
	commit := "commit " + refCommit + " Add the panel https://github.com/example/app/commit/" + refCommit
	panel := "branch feature/panel feature/panel https://github.com/example/app/tree/feature/panel"
	expect([]string{panel, commit}, []string{"linked branch feature/panel", "linked commit " + refCommit})

	// Unlinked by hand, then linked again.
	for range 2 {
		if res := call("owner", http.MethodPost, manual+"/remove", `{"host":"`+view("owner").Hosts[0].ID.String()+
			`","repositoryId":30,"kind":"branch","ref":"feature/panel"}`); res.Code != http.StatusNoContent {
			t.Fatalf("unlink: %d %s", res.Code, res.Body)
		}
	}
	expect([]string{commit}, []string{"unlinked branch feature/panel", "linked branch feature/panel", "linked commit " + refCommit})
	post(204, "owner", `{"url":"https://github.com/example/app/pull/8/commits/`+refCommit+`"}`)
	post(204, "owner", branch)
	expect([]string{panel, commit}, []string{"linked branch feature/panel", "unlinked branch feature/panel", "linked branch feature/panel", "linked commit " + refCommit})
}
