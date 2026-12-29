package database

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"kam/internal/integrations/github"
	"net/http"
	"strings"
	"testing"
	"time"

	"kam/test/fakes"
)

func shopCode(t *testing.T) []byte {
	var out bytes.Buffer
	press := gzip.NewWriter(&out)
	pack := tar.NewWriter(press)
	for name, text := range map[string]string{
		"shop/pay/total.go":    "package pay\n\nconst apiKey = \"hunter2hunter2\"\n\nfunc Total(items []int) (sum int) {\n\tfor i := 1; i < len(items); i++ {\n\t\tsum += items[i]\n\t}\n\treturn sum\n}\n",
		"shop/README.md":       "# Shop\n",
		"shop/.env":            "KEY=never-shown-value\n",
		"shop/go.sum":          "lockfile-noise\n",
		"shop/web/checkout.ts": "export const total = (items: number[]) => call('Total', items)\n",
	} {
		if err := pack.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o600, Size: int64(len(text))}); err != nil {
			t.Fatal(err)
		}
		_, _ = pack.Write([]byte(text))
	}
	pack.Close()
	press.Close()
	return out.Bytes()
}

// testPilotCode reads repositories as the person who asks. Casey is the owner and has a GitHub account, Jordan has none.
func testPilotCode(t *testing.T, s suggestionTest, script func(...string), sent func() []string, stream func(func(*http.Request) io.ReadCloser)) {
	const commit = "0123456789abcdef0123456789abcdef01234567"
	downloads := 0
	raw := shopCode(t)
	github.UserTransport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		status, body, header := 200, "", http.Header{}
		switch path := req.URL.Path; {
		case req.URL.Host == "codeload.github.com":
			downloads++
			body = string(raw)
		case path == "/repositories/81":
			body = `{"id":81,"full_name":"example/shop","default_branch":"main","private":false}`
		case path == "/repositories/82":
			body = `{"id":82,"full_name":"example/back","default_branch":"main","private":true}`
		case path == "/repositories/85":
			body = `{"id":85,"full_name":"example/tools","default_branch":"main","private":true}`
		case path == "/user/installations/12/repositories":
			// What Casey can open in the App's installation: 84 belongs to OPS, which keeps Pilot out of its code.
			body = `{"total_count":4,"repositories":[{"id":81,"full_name":"example/shop"},{"id":82,"full_name":"example/back"},{"id":84,"full_name":"example/ops"},{"id":85,"full_name":"example/tools"}]}`
		case strings.HasSuffix(path, "/commits/main"):
			body = `{"sha":"` + commit + `"}`
		case strings.HasSuffix(path, "/commits"):
			body = `[{"sha":"` + commit + `","commit":{"message":"Start at one","author":{"name":"Nora","date":"2026-12-01T00:00:00Z"}}}]`
		case strings.Contains(path, "/tarball/"):
			status = 302
			header.Set("Location", "https://codeload.github.com"+path)
		default:
			status, body = 404, `{}`
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	defer func() { github.UserTransport = nil }()
	for repo, project := range map[int]string{81: "TST", 82: "TST", 83: "TST", 84: "OPS"} {
		s.exec("INSERT INTO project_repositories(project_id,host,repository_id,installation_id) SELECT id,(SELECT id::text FROM code_hosts WHERE app AND kind='github'),$1,12 FROM projects WHERE key=$2", repo, project)
	}
	newChat := func(as, body string) string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(s.call(as, "POST", "/pilot/sessions", body, 201)), &made); err != nil {
			t.Fatal(err)
		}
		return "/pilot/sessions/" + made.ID
	}
	type request struct {
		Messages []json.RawMessage
		Output   struct{ Effort string } `json:"output_config"`
	}
	last := func() (out request) {
		t.Helper()
		all := sent()
		if err := json.Unmarshal([]byte(all[len(all)-1]), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	look := func(as, chat string, blocks ...block) string {
		t.Helper()
		script(scripted("tool_use", blocks...), scripted("end_turn", block{"text", "Done.", ""}))
		s.call(as, "POST", chat+"/messages", `{"text":"Look"}`, 200)
		messages := last().Messages
		return string(messages[len(messages)-1])
	}
	list := block{"tool", "list_code", `{}`}
	read := block{"tool", "read_code", `{"repository":"example/shop","file":"pay/total.go"}`}

	// Reading code is off until someone who manages the project allows it. Linked pull requests are another yes.
	s.call("owner", "POST", "/projects/TST/pilot", `{"readCode":true}`, 204)
	// A private chat lists the other repositories that the person can open, but not those of projects that keep Pilot out.
	got := look("owner", newChat("owner", `{}`), list, read)
	s.check(got, true, "No project that this chat may use lets Pilot read code", "example/tools", "Pilot can't read example/shop")
	s.check(got, false, "func Total", "example/ops")
	s.check(s.call("owner", "GET", "/pilot/repositories?project=TST", "", 200), true, `"key":"TST","allowed":false`, `"repositories":[]`)
	s.call("member", "POST", "/projects/TST/pilot", `{"readSource":true}`, 404)
	s.call("owner", "POST", "/projects/TST/pilot", `{"readSource":true}`, 204)

	found := s.call("owner", "GET", "/pilot/repositories?project=TST", "", 200)
	s.check(found, true, `"key":"TST","allowed":true`, `"missing":false`, "example/shop", "example/back")
	s.check(s.call("member", "GET", "/pilot/repositories?project=TST", "", 200), true, `"missing":true`, `"repositories":[]`)
	s.check(s.call("member", "GET", "/pilot/repositories?project=SEC", "", 200), true, `"projects":[]`, `"missing":false`)
	s.check(s.call("member", "GET", "/pilot/repositories", "", 200), false, "SEC")

	got = look("owner", newChat("owner", `{}`), list, read, block{"tool", "search_code", `{"repository":"EXAMPLE/shop","query":"total("}`},
		block{"tool", "search_code", `{"repository":"example/shop","query":"hunter2"}`}, block{"tool", "read_code", `{"repository":"example/shop","file":".env"}`},
		block{"tool", "code_history", `{"repository":"example/shop","file":"pay"}`}, block{"tool", "list_code", `{"repository":"example/shop"}`}, block{"tool", "read_code", `{"repository":"example/shop","file":"../secret"}`})
	s.check(got, true, "used by TST", `for i := 1`, "https://github.com/example/shop/blob/"+commit+"/pay/total.go", `5: func Total`, "Nothing found", "Start at one", "pay/ · 1 files", "There is no such file")
	s.check(got, false, "hunter2hunter2", "never-shown-value", "lockfile-noise")
	if downloads != 1 {
		t.Fatalf("one answer loaded the code %d times", downloads)
	}
	// An outline lists the lines that declare something; a range reads only those lines.
	got = look("owner", newChat("owner", `{}`), block{"tool", "read_code", `{"repository":"example/shop","file":"pay/total.go","outline":true}`},
		block{"tool", "read_code", `{"repository":"example/shop","file":"pay/total.go","from":6,"to":7}`})
	s.check(got, true, `The outline of lines 1 to 11 of 11`, `1\tpackage pay`, `5\tfunc Total`, `Lines 6 to 7 of 11`, `7\t\t\tsum += items[i]`)
	s.check(got, false, `8\t\t}`, "hunter2hunter2")
	// A person without an account gets nothing.
	s.check(look("member", newChat("member", `{}`), list, read), true, "no linked account on GitHub")

	// A private chat for other projects still reads what the workspace's hosts reach and the person can open, by name or
	// by address. Not a repository of a project that keeps Pilot out, and nothing the person can't open.
	wide := newChat("owner", `{"projects":["OPS"]}`)
	got = look("owner", wide, block{"tool", "list_code", `{"find":"TOOLS"}`},
		block{"tool", "read_code", `{"repository":"https://github.com/example/tools/blob/main/pay/total.go","file":"pay/total.go"}`},
		block{"tool", "read_code", `{"repository":"example/shop","file":"pay/total.go"}`},
		block{"tool", "read_code", `{"repository":"example/ops","file":"pay/total.go"}`}, block{"tool", "read_code", `{"repository":"example/nothing","file":"a.go"}`})
	s.check(got, true, "example/tools", "https://github.com/example/tools/blob/"+commit+"/pay/total.go", "func Total(items", "Pilot can't read example/ops", "Pilot can't read example/nothing")
	s.check(s.call("owner", "GET", wide, "", 200), true, `"repository":"example/tools"`, `"repository":"example/shop"`)

	s.call("owner", "POST", "/pilot/sessions", `{"start":"cause"}`, 422)
	s.call("owner", "POST", "/pilot/sessions", `{"start":"other","item":"TST-1"}`, 422)
	chat := newChat("owner", `{"start":"cause","item":"TST-1"}`)
	script(scripted("tool_use", read), scripted("end_turn", block{"text", "It starts at 1.", ""}))
	s.call("owner", "POST", chat+"/messages", `{"text":"Find the cause of TST-1","repositories":["example/shop"]}`, 200)
	s.check(string(last().Messages[0]), true, "## Cause", "The person chose these repositories: example/shop.", "TST-1")
	// Research thinks as hard as the chat's model is set to, like any chat.
	if effort := last().Output.Effort; effort != "medium" {
		t.Fatalf("research had the effort %q", effort)
	}
	view := s.call("owner", "GET", chat, "", 200)
	s.check(view, true, `"category":"cause"`, `"research":true`, `"working":false`, "It starts at 1.", `"text":"Find the cause of TST-1"`)
	s.check(view, false, "## Cause")
	if s.number("SELECT count(*) FROM pilot_requests WHERE category='cause' AND kind='answer' AND research") != 1 {
		t.Fatal("the research answer was not counted as research")
	}

	// It goes on when the page is closed, other questions still work, and Stop ends it.
	chat = newChat("owner", `{"start":"plan","item":"TST-1"}`)
	waiting := make(chan struct{})
	stream(func(req *http.Request) io.ReadCloser {
		from, to := io.Pipe()
		go func() {
			close(waiting)
			<-req.Context().Done()
			to.CloseWithError(req.Context().Err())
		}()
		return from
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.call("owner", "POST", chat+"/messages", `{"text":"Make a plan for TST-1"}`, 200)
	}()
	<-waiting
	stream(nil)
	s.check(s.call("owner", "GET", chat, "", 200), true, `"working":true`)
	s.check(s.call("owner", "GET", "/pilot/sessions", "", 200), true, `"working":true`)
	s.check(s.call("owner", "GET", "/pilot/session-status", "", 200), true, `"working":true`)
	s.check(s.call("member", "GET", "/pilot/session-status", "", 200), true, `"working":false`)
	s.call("owner", "POST", chat+"/messages", `{"text":"And?"}`, 409)
	second := newChat("owner", `{"start":"cause","item":"TST-1"}`)
	s.call("owner", "POST", second+"/messages", `{"text":"Find"}`, 409)
	// Research mode is chosen for each message, and the chat keeps the last choice.
	script(scripted("end_turn", block{"text", "Hello.", ""}))
	plain := newChat("owner", `{}`)
	s.call("owner", "POST", plain+"/messages", `{"text":"Hi"}`, 200)
	s.call("owner", "POST", plain+"/messages", `{"text":"Look deeper","research":true}`, 409)
	s.check(s.call("owner", "GET", plain, "", 200), true, `"category":"chat"`, `"research":false`)
	s.call("member", "POST", chat+"/stop", "", 404)
	s.call("owner", "POST", chat+"/stop", "", 204)
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("research went on after Stop")
	}
	s.check(s.call("owner", "GET", "/pilot/sessions", "", 200), false, `"working":true`)
	s.check(s.call("owner", "GET", "/pilot/session-status", "", 200), true, `"working":false`)
	s.check(s.call("owner", "GET", chat, "", 200), true, `"working":false`, `"ending":"stopped"`)
	if n := s.number("SELECT count(*) FROM pilot_requests WHERE status='running'"); n != 0 {
		t.Fatal("a stopped answer still counts as running")
	}

	// An answer that others read only uses repositories that are open to everyone.
	script(scripted("tool_use", list, read, block{"tool", "read_code", `{"repository":"example/back","file":"pay/total.go"}`}), scripted("end_turn", block{"text", "Done.", ""}),
		scripted("end_turn", block{"text", "(nothing more)", ""}))
	var item string
	if err := s.db.QueryRow(t.Context(), "SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1").Scan(&item); err != nil {
		t.Fatal(err)
	}
	before := len(sent())
	comment, _ := json.Marshal(map[string]string{"body": askPilotText + "where is the sum?"})
	s.call("owner", "POST", "/projects/TST/items/"+item+"/comments", string(comment), 201)
	for range 100 {
		if s.number("SELECT count(*) FROM pilot_replies WHERE request_id IS NULL AND answer_id IS NULL")+s.number("SELECT count(*) FROM pilot_requests WHERE status='running'") == 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	// The public part, then the private one.
	if len(sent()) != before+3 {
		t.Fatalf("Pilot asked %d times", len(sent())-before)
	}
	var public struct{ Messages []json.RawMessage }
	if err := json.Unmarshal([]byte(sent()[before+1]), &public); err != nil {
		t.Fatal(err)
	}
	messages := public.Messages
	got = string(messages[len(messages)-1])
	s.check(got, true, "example/shop · used by TST", "func Total", "so it is not read here")
	s.check(got, false, "example/back")
}
