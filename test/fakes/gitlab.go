package fakes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// FakeGitLab answers like the API of GitLab, under a path of its own. Everyone but the stranger can open project 80. The
// guest can read its issues that are not confidential, and no merge requests or code.
type FakeGitLab struct {
	Mu       sync.Mutex
	Version  string
	Blocked  bool // It may not send to kam.
	Down     bool
	Hook     map[string]any
	Unhooked int
	Asked    []string
}

func (f *FakeGitLab) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Mu.Lock()
	defer f.Mu.Unlock()
	say := func(status int, body string) { w.WriteHeader(status); fmt.Fprint(w, body) }
	token := r.Header.Get("PRIVATE-TOKEN")
	path, ok := strings.CutPrefix(r.URL.EscapedPath(), "/gitlab/api/v4")
	f.Asked = append(f.Asked, token+r.Header.Get("Authorization")+" "+r.URL.EscapedPath())
	const project = `{"id":80,"path_with_namespace":"group/sub/app","permissions":{"project_access":null,"group_access":{"access_level":40}}}`
	const when = `"updated_at":"2026-12-01T00:00:00.000Z","project_id":80`
	confidential := `{"iid":6,"title":"Hidden leak","state":"opened","confidential":true,` + when + `}`
	list := func(things map[string]string) {
		found := []string{}
		for _, iid := range r.URL.Query()["iids[]"] {
			if things[iid] != "" {
				found = append(found, things[iid])
			}
		}
		say(200, "["+strings.Join(found, ",")+"]")
	}
	path = strings.Replace(path, "/projects/group%2Fsub%2Fapp", "/projects/80", 1)
	switch {
	case !ok:
		say(404, "<html>")
	case f.Down:
		say(503, "")
	case token == "" || token == "bad-token":
		say(401, `{"message":"401 Unauthorized"}`)
	case path == "/version":
		say(200, `{"version":"`+f.Version+`","revision":"abc"}`)
	case path == "/user":
		say(200, `{"id":3,"username":"`+strings.TrimSuffix(token, "-token")+`"}`)
	// The admin is a Maintainer and the reader a Reporter.
	case path == "/projects" && r.URL.Query().Get("membership") == "true" && (token == "admin-token" ||
		token == "reader-token" && r.URL.Query().Get("min_access_level") == "20"):
		say(200, "["+project+"]")
	case path == "/projects":
		say(200, `[]`)
	case token == "stranger-token":
		say(404, `{"message":"404 Project Not Found"}`)
	case path == "/projects/80":
		say(200, project)
	case path == "/projects/80/hooks" && r.Method == http.MethodPost && f.Blocked:
		say(422, `{"error":"Invalid url given"}`)
	case path == "/projects/80/hooks" && r.Method == http.MethodPost && token == "admin-token":
		f.Hook = nil
		_ = json.NewDecoder(r.Body).Decode(&f.Hook)
		say(201, `{"id":900}`)
	case path == "/projects/80/hooks/900" && r.Method == http.MethodDelete:
		f.Unhooked++
		w.WriteHeader(204)
	case path == "/projects/80/issues":
		things := map[string]string{"7": `{"iid":7,"title":"Issue seven","state":"opened",` + when + `}`}
		if token == "reader-token" {
			things["6"] = confidential
		}
		list(things)
	case token == "guest-token":
		say(403, `{"message":"403 Forbidden"}`)
	case path == "/projects/80/merge_requests":
		list(map[string]string{
			"7": `{"iid":7,"title":"Request seven ghp_abcdefghijklmnopqrstuvwxyz0123","state":"merged",` + when + `}`,
			"8": `{"iid":8,"title":"By hand","state":"opened","draft":true,` + when + `}`})
	case path == "/projects/80/merge_requests/8":
		say(200, `{"iid":8,"title":"By hand","state":"opened","draft":true,`+when+`}`)
	case path == "/projects/80/issues/6":
		say(200, confidential)
	case path == "/projects/80/repository/branches":
		say(200, `[{"name":"main"}]`)
	default:
		say(404, `{"message":"404 Not Found"}`)
	}
}
