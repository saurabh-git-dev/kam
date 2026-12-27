package fakes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// FakeForgejo answers like the API of Forgejo. Only admin, reader and those with fewer rights may see repository 70. The
// tester reads only its issues, and the coder only its code.
type FakeForgejo struct {
	Mu       sync.Mutex
	Hook     map[string]any
	Unhooked int
	Down     bool
	Ended    string
	Broken   string // The list that fails.
	Asked    []string
}

func (f *FakeForgejo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	say := func(status int, body string) { w.WriteHeader(status); fmt.Fprint(w, body) }
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	path := strings.TrimPrefix(r.URL.Path, "/git/api/v1")
	f.Asked = append(f.Asked, token+" "+path)
	const repo = `{"id":70,"full_name":"team/app","permissions":{"admin":%t}}`
	all := token == "admin-token" || token == "reader-token"
	tester, coder := token == "tester-token", token == "coder-token"
	sees := all || tester || coder
	list := func(may bool, body string) {
		switch {
		case f.Broken == path:
			say(500, "")
		case !may:
			say(404, `{"message":"The target couldn't be found."}`)
		default:
			say(200, body)
		}
	}
	switch {
	case f.Down:
		say(503, "")
	case path == "/version":
		say(200, `{"version":"11.0.1+gitea-1.22.0"}`)
	case token == "" || token == f.Ended || token == "bad-token":
		say(401, `{}`)
	case path == "/user":
		say(200, `{"id":3,"login":"`+strings.TrimSuffix(token, "-token")+`"}`)
	case path == "/user/repos" && (r.URL.Query().Get("page") != "1" || !sees):
		say(200, `[]`)
	case path == "/user/repos":
		say(200, "["+fmt.Sprintf(repo, token == "admin-token")+"]")
	case !sees:
		say(404, `{}`)
	case path == "/repositories/70", path == "/repos/team/app":
		say(200, fmt.Sprintf(repo, token == "admin-token"))
	case path == "/repos/team/app/hooks" && r.Method == http.MethodPost && token == "admin-token":
		_ = json.NewDecoder(r.Body).Decode(&f.Hook)
		say(201, `{"id":900}`)
	case path == "/repos/team/app/hooks/900" && r.Method == http.MethodDelete:
		f.Unhooked++
		w.WriteHeader(204)
	case path == "/repos/team/app/issues" && r.URL.Query().Get("type") == "issues" && r.URL.Query().Get("state") == "all":
		list(all || tester, `[{"number":9}]`)
	case path == "/repos/team/app/pulls" && r.URL.Query().Get("state") == "all":
		list(all, `[{"number":7}]`)
	case path == "/repos/team/app/branches":
		list(all || coder, `[{"name":"main"}]`)
	// Reviews and the commit status of pull request 7, for those who read pull requests.
	case path == "/repos/team/app/pulls/7":
		list(all, `{"number":7,"head":{"sha":"f7"}}`)
	case path == "/repos/team/app/pulls/7/reviews":
		list(all, `[{"user":{"login":"lee"},"state":"APPROVED"},{"user":{"login":"sam"},"state":"REQUEST_CHANGES"}]`)
	case path == "/repos/team/app/commits/f7/status":
		list(all, `{"state":"failure","total_count":2}`)
	// A branch and a commit linked by hand, for those who read code.
	case path == "/repos/team/app/branches/feature/panel":
		list(all || coder, `{"name":"feature/panel"}`)
	case path == "/repos/team/app/git/commits/0123abc":
		list(all || coder, `{"sha":"0123abc456789def0123abc456789def01234567","commit":{"message":"Add the panel\n\nWith more"}}`)
	case path == "/repos/team/app/issues/8":
		say(200, `{"id":1,"number":8,"title":"Served as an issue","state":"open","updated_at":"2026-12-01T00:00:00Z","pull_request":{"merged":false}}`)
	case path == "/repos/team/app/pulls/8":
		say(200, `{"id":1,"number":8,"title":"By hand","state":"open","draft":true,"updated_at":"2026-12-01T00:00:00Z"}`)
	default:
		say(404, `{}`)
	}
}
