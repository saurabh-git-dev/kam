package codehosts

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"kam/internal/contracts/codehost"
	"kam/test/fakes"
)

// TestCodeHostRights checks what a person sees of a repository that they can open. It needs no database.
func TestCodeHostRights(t *testing.T) {
	forgejo, gitlab := &fakes.FakeForgejo{}, &fakes.FakeGitLab{Version: "18.4.1"}
	one, two := httptest.NewServer(forgejo), httptest.NewServer(gitlab)
	defer one.Close()
	defer two.Close()
	see := func(kind, token string) (seen string, view *CodeHostView) {
		t.Helper()
		address, id, request := one.URL+"/git", int64(70), int64(7)
		if kind == codehost.GitLab {
			address, id, request = two.URL+"/gitlab", 80, -7
		}
		host, err := codehost.Open(kind, address, token)
		if err != nil {
			t.Fatal(err)
		}
		view = &CodeHostView{Status: "ready", Host: host}
		view.Look(t.Context(), []CodeThing{{id, 7, codehost.Issue}, {id, request, codehost.PullRequest}, CodeOf(id), CodeOf(id)})
		for name, thing := range map[string]CodeThing{"issue": {id, 7, codehost.Issue}, "pull": {id, request, codehost.PullRequest}, "code": CodeOf(id)} {
			if view.Path(thing) != "" {
				seen += name + " "
			}
		}
		words := strings.Fields(seen)
		slices.Sort(words)
		return strings.Join(words, " "), view
	}
	for _, test := range []struct{ kind, token, want string }{
		{codehost.Forgejo, "reader-token", "code issue pull"},
		{codehost.Gitea, "tester-token", "issue"},
		{codehost.Gitea, "coder-token", "code"},
		{codehost.Forgejo, "stranger-token", ""},
		{codehost.GitLab, "reader-token", "code issue pull"},
		{codehost.GitLab, "guest-token", "issue"},
		{codehost.GitLab, "stranger-token", ""},
	} {
		forgejo.Asked, gitlab.Asked = nil, nil
		got, view := see(test.kind, test.token)
		if got != test.want || view.Unverified || view.Status != "ready" {
			t.Errorf("%s %s sees %q, want %q, %+v", test.kind, test.token, got, test.want, view)
		}
		if asked := len(forgejo.Asked) + len(gitlab.Asked); asked > 4 {
			t.Errorf("%s %s: %d requests", test.kind, test.token, asked)
		}
	}
	forgejo.Broken = "/repos/team/app/pulls"
	if got, view := see(codehost.Forgejo, "reader-token"); got != "code issue" || !view.Unverified {
		t.Errorf("a failing list: %q %t", got, view.Unverified)
	}
	forgejo.Ended = "reader-token"
	if got, view := see(codehost.Forgejo, "reader-token"); got != "" || view.Status != "reconnect" {
		t.Errorf("an ended token: %q %s", got, view.Status)
	}
	forgejo.Down = true
	if got, view := see(codehost.Forgejo, "reader-token"); got != "" || !view.Unverified {
		t.Errorf("a host that is down: %q %t", got, view.Unverified)
	}
}
