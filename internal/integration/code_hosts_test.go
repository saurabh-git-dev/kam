package integration

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/codehost"
	"kam/internal/core/app"
	"kam/internal/core/codehosts"
	"kam/test/fakes"
	"github.com/google/uuid"
)

// testCodeHosts runs after the GitHub test, in the same database, so both kinds of links live next to each other.
func testCodeHosts(t *testing.T, s app.App, handler http.Handler, people map[string]uuid.UUID, items []uuid.UUID) {
	db := s.DB
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(sql string, args ...any) (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	fake := &fakes.FakeForgejo{}
	set := func(change func()) { fake.Mu.Lock(); change(); fake.Mu.Unlock() }
	machine := httptest.NewServer(fake)
	defer machine.Close()
	address := machine.URL + "/git"
	const api = "/api/v1"
	call := func(status int, name, method, path, body string) []byte {
		t.Helper()
		req := httptest.NewRequest(method, api+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", "https://kam.example.test")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s %s: got %d %s, want %d", name, method, path, res.Code, res.Body, status)
		}
		for _, secret := range []string{"-token", "encrypted"} {
			if strings.Contains(res.Body.String(), secret) {
				t.Fatalf("%s shows a secret: %s", path, res.Body)
			}
		}
		return res.Body.Bytes()
	}
	const hosts = "/integrations/code-hosts"

	// Only an admin connects a host, and only a real one.
	call(403, "viewer", "GET", hosts, "")
	call(403, "viewer", "POST", hosts, `{"address":"`+address+`","token":"admin-token"}`)
	exec("UPDATE members SET role='admin' WHERE person_id=$1", people["owner"])
	call(400, "owner", "POST", hosts, `{"address":"`+address+`","token":"bad-token"}`)
	call(422, "owner", "POST", hosts, `{"address":"`+machine.URL+`?x=1","token":"admin-token"}`)
	// Every wrong field comes back in one answer.
	if got := string(call(422, "owner", "POST", hosts, `{"address":"nowhere","name":"`+strings.Repeat("x", 41)+`","family":"github"}`)); !strings.Contains(got, `"pointer":"#/address"`) ||
		!strings.Contains(got, `"pointer":"#/name"`) || !strings.Contains(got, `"pointer":"#/token"`) || !strings.Contains(got, `"pointer":"#/family"`) {
		t.Errorf("not every wrong field: %s", got)
	}
	call(400, "owner", "POST", hosts, `{"address":"http://169.254.169.254","token":"admin-token"}`)
	if n := count("SELECT count(*) FROM code_hosts WHERE NOT app"); n != 0 {
		t.Fatalf("%d hosts saved", n)
	}
	var made struct{ ID string }
	call(400, "owner", "POST", hosts, `{"address":"`+address+`","token":"admin-token","family":"gitlab"}`)
	_ = json.Unmarshal(call(201, "owner", "POST", hosts, `{"family":"forgejo","name":"Our Forgejo","address":"`+address+`/","token":"admin-token"}`), &made)
	call(409, "owner", "POST", hosts, `{"address":"`+address+`","token":"admin-token"}`)
	host := hosts + "/" + made.ID
	if got := string(call(200, "owner", "GET", hosts, "")); !strings.Contains(got, `"kind":"forgejo"`) || !strings.Contains(got, `"login":"admin"`) {
		t.Fatalf("host: %s", got)
	}
	// The project adds what its admin's own account can open. The webhook is added with the account of the host.
	accounts, repositories := "/integrations/code-host-accounts/"+made.ID, "/projects/TST/repositories"
	add := `{"host":"` + made.ID + `","repositoryId":70}`
	// Every kind of mention links items here (ATL-285).
	linkAll := `{"host":"` + made.ID + `","repositoryId":70,"linkPullRequests":true,"linkIssues":true,"linkBranches":true,"linkCommits":true}`
	call(409, "owner", "POST", repositories, add)
	call(204, "owner", "POST", accounts, `{"token":"reader-token"}`)
	if got := string(call(200, "owner", "GET", repositories+"/choices?host="+made.ID, "")); got != `{"items":[{"id":70,"name":"team/app","addable":true}],"next":""}` {
		t.Fatalf("repositories: %s", got)
	}
	call(404, "viewer", "GET", repositories, "")

	// Each repository has a webhook of its own, with its own address and secret.
	secret, hook, delivery := "", "/api/webhooks/code/"+made.ID+"/70", ""
	send := func(status int, event, body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, hook, strings.NewReader(body))
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(body))
		// Gitea sends only its own header, and Forgejo sends both.
		req.Header.Set("X-Gitea-Signature", hex.EncodeToString(mac.Sum(nil)))
		req.Header.Set("X-Gitea-Event", event)
		if delivery != "" {
			req.Header.Set("X-Gitea-Delivery", delivery)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s: got %d, want %d", event, res.Code, status)
		}
	}
	pull := func(title, branch, state, updated string) string {
		return `{"action":"edited","repository":{"id":70,"full_name":"team/app"},"pull_request":{"id":5,"number":7,"title":"` + title + `","state":"` + state +
			`","merged":` + fmt.Sprint(state == "closed") + `,"updated_at":"` + updated + `","head":{"ref":"` + branch + `"}}}`
	}
	send(401, "pull_request", pull("Early TST-3", "x", "open", "2026-12-01T10:00:00Z"))
	call(404, "owner", "POST", "/projects/NOPE/repositories", add)
	call(404, "owner", "POST", repositories, `{"host":"`+made.ID+`","repositoryId":71}`)
	call(204, "owner", "POST", repositories, add)
	call(204, "owner", "POST", repositories+"/linking", linkAll)
	if got := string(call(200, "owner", "GET", repositories, "")); !strings.Contains(got, `"repositoryId":70,"name":"team/app","hidden":false,"state":"connected"`) {
		t.Fatalf("list: %s", got)
	}
	call(204, "owner", "POST", accounts+"/remove", "")
	config, _ := fake.Hook["config"].(map[string]any)
	if config["url"] != "https://kam.example.test"+hook || len(fmt.Sprint(config["secret"])) < 32 {
		t.Fatalf("webhook: %v", fake.Hook)
	}
	secret = fmt.Sprint(config["secret"])

	type development struct {
		Status   string
		Links    []codehosts.DevelopmentLink
		Hidden   []codehosts.HiddenLink
		Activity []codehosts.DevelopmentEvent
		Hosts    []struct {
			Status     string
			Unverified bool
		}
	}
	view := func(name string, item int) (found development) {
		t.Helper()
		if err := json.Unmarshal(call(200, name, "GET", "/projects/TST/items/"+items[item].String()+"/development", ""), &found); err != nil {
			t.Fatal(err)
		}
		// The GitHub links of the test before this one stay as they were.
		found.Links = slices.DeleteFunc(found.Links, func(one codehosts.DevelopmentLink) bool { return one.Host == "" })
		found.Activity = slices.DeleteFunc(found.Activity, func(one codehosts.DevelopmentEvent) bool { return one.Host == "" })
		found.Hidden = slices.DeleteFunc(found.Hidden, func(one codehosts.HiddenLink) bool { return one.Host == "" })
		return found
	}
	want := func(name string, item int, titles ...string) development {
		t.Helper()
		got, found := []string{}, view(name, item)
		for _, link := range found.Links {
			got = append(got, link.Kind+" "+link.State+" "+link.Title)
		}
		if !slices.Equal(got, titles) {
			t.Fatalf("%s sees %q, want %q", name, got, titles)
		}
		return found
	}

	send(202, "pull_request", pull("Forgejo panel TST-3 ghp_abcdefghijklmnopqrstuvwxyz0123", "tst-1_x", "open", "2026-12-01T10:00:00Z"))
	// Each person needs an own account that can open the repository.
	// Without an account the link still shows, with its kind and nothing else.
	if got := want("owner", 2); got.Hosts[0].Status != "unlinked" || len(got.Hidden) != 1 || got.Hidden[0].Kind != "pull_request" || got.Hidden[0].Why != "unlinked" {
		t.Fatalf("hosts %+v, hidden %+v", got.Hosts, got.Hidden)
	}
	call(400, "owner", "POST", accounts, `{"token":"bad-token"}`)
	call(204, "owner", "POST", accounts, `{"token":"reader-token"}`)
	call(204, "colleague", "POST", accounts, `{"token":"stranger-token"}`)
	call(204, "viewer", "POST", accounts, `{"token":"reader-token"}`)
	call(204, "outsider", "POST", accounts, `{"token":"reader-token"}`)
	got := want("owner", 2, "pull_request open Forgejo panel TST-3 [secret removed]")
	if link := got.Links[0]; link.URL != address+"/team/app/pulls/7" || link.Repository != "team/app" ||
		link.Progress == nil || *link.Progress != (codehost.Progress{Review: codehost.ChangesRequested, Checks: codehost.ChecksFailed}) {
		t.Fatalf("link %+v", link)
	}
	want("owner", 0, "pull_request open Forgejo panel TST-3 [secret removed]")
	if len(got.Activity) != 1 || got.Activity[0].Name != "Our Forgejo" || !got.Activity[0].Automatic {
		t.Fatalf("activity %+v", got.Activity)
	}
	hidden := string(call(200, "colleague", "GET", "/projects/TST/items/"+items[2].String()+"/development", ""))
	if strings.Contains(hidden, "panel") || strings.Contains(hidden, "team/app") || strings.Contains(hidden, `"unverified":true`) || strings.Contains(hidden, "pulls/7") {
		t.Fatalf("colleague sees %s", hidden)
	}
	if got := view("colleague", 2).Hidden; len(got) != 1 || got[0].Why != "denied" {
		t.Fatalf("colleague hidden %+v", got)
	}
	if got := view("owner", 2).Hidden; len(got) != 0 {
		t.Fatalf("owner hidden %+v", got)
	}
	want("outsider", 2)
	board := func(name string) string { return string(call(200, name, "GET", "/projects/TST/development", "")) }
	if !strings.Contains(board("owner"), "Forgejo panel") || strings.Contains(board("colleague"), "Forgejo panel") || strings.Contains(board("outsider"), "Forgejo panel") {
		t.Fatal("wrong links on the board")
	}
	// What the host does not confirm stays hidden.
	set(func() { fake.Down = true })
	if got := want("owner", 2); !got.Hosts[0].Unverified || len(got.Hidden) != 1 || got.Hidden[0].Why != "unverified" {
		t.Fatalf("hosts %+v", got.Hosts)
	}
	set(func() { fake.Down, fake.Ended = false, "reader-token" })
	if got := want("owner", 2); got.Hosts[0].Status != "reconnect" {
		t.Fatalf("hosts %+v", got.Hosts)
	}
	set(func() { fake.Ended = "" })

	// Newer news moves a link, older news changes nothing, and other repositories are ignored. The host's bot completes
	// the item, so the project adds it first.
	exec("INSERT INTO project_members(project_id,person_id,role) SELECT p.id,host_bot($1),'bot' FROM projects p WHERE p.key='TST'", made.ID)
	call(204, "owner", "POST", "/projects/TST/items/"+items[1].String()+"/development/done-when-merged", `{"on":true}`)
	send(202, "pull_request", pull("Forgejo panel TST-2", "x", "closed", "2026-12-01T12:00:00Z"))
	if n := count("SELECT count(*) FROM work_items w JOIN project_states s ON s.id=w.state_id WHERE w.id=$1 AND s.state_group='completed'", items[1]); n != 1 {
		t.Fatal("the merged pull request did not complete the item")
	}
	if got := view("owner", 1).Activity; len(got) == 0 || !got[0].Completed {
		t.Fatalf("activity %+v", got)
	}
	send(202, "pull_request", pull("Old TST-3", "x", "open", "2026-12-01T11:00:00Z"))
	want("owner", 2)
	want("owner", 1, "pull_request merged Forgejo panel TST-2")

	// The webhook of one repository cannot speak for another, also not for one that is connected (ATL-208).
	host70 := made.ID
	exec("INSERT INTO code_host_repositories(host_id,repository_id,name,hook_id) VALUES ($1,71,'team/other',901)", host70)
	other := strings.Replace(pull("Other TST-2", "x", "closed", "2026-12-02T11:00:00Z"), `"id":70,"full_name":"team/app"`, `"id":71,"full_name":"team/other"`, 1)
	send(401, "pull_request", other)
	hook = "/api/webhooks/code/" + made.ID + "/71"
	send(401, "pull_request", other)
	hook = "/api/webhooks/code/" + made.ID + "/70"
	if n := count("SELECT count(*) FROM code_host_objects WHERE repository_id=71"); n != 0 {
		t.Fatalf("%d items of another repository", n)
	}
	exec("DELETE FROM code_host_repositories WHERE host_id=$1 AND repository_id=71", host70)

	// A time far ahead does not freeze a pull request. These use another one, so that the times below stay newer.
	// Steps of ten seconds stay within the clock skew that kam allows a host.
	soon := func(step int) string {
		return time.Now().Add(time.Duration(step) * 10 * time.Second).UTC().Format(time.RFC3339)
	}
	eleven := func(title, updated string) string {
		return strings.Replace(pull(title, "x", "open", updated), `"number":7`, `"number":11`, 1)
	}
	title := func() (found string) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT title FROM code_host_objects WHERE host=$1 AND repository_id=70 AND number=11", host70).Scan(&found); err != nil {
			t.Fatal(err)
		}
		return found
	}
	send(202, "pull_request", eleven("Frozen", "2099-01-01T00:00:00Z"))
	send(202, "pull_request", eleven("Thawed", soon(1)))
	if got := title(); got != "Thawed" {
		t.Fatalf("title %q", got)
	}

	// A delivery is read once.
	delivery = "6f1c2d3e-0000-4000-8000-000000000001"
	send(202, "pull_request", eleven("Delivered", soon(2)))
	send(200, "pull_request", eleven("Delivered again", soon(3)))
	if got := title(); got != "Delivered" {
		t.Fatalf("a repeated delivery was read again: %q", got)
	}
	delivery = "6f1c2d3e-0000-4000-8000-000000000002"
	send(202, "pull_request", eleven("Delivered again", soon(3)))
	delivery = ""
	if got := title(); got != "Delivered again" {
		t.Fatalf("title %q", got)
	}
	exec("DELETE FROM code_host_objects WHERE host=$1 AND repository_id=70 AND number=11", host70)

	// Webhooks from before share the secret of their host and send to its address. They keep working until kam has
	// moved them to a webhook of their own, and then the old address refuses them.
	var sealed []byte
	if err := db.QueryRow(ctx, "SELECT encrypted_secret FROM code_hosts WHERE id=$1", host70).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	shared, err := s.IntegrationCipher.Open(nil, nil, sealed, codehosts.CodeHostSecretScope(uuid.MustParse(host70)))
	if err != nil {
		t.Fatal(err)
	}
	exec("UPDATE code_host_repositories SET own_secret=false WHERE host_id=$1", host70)
	own := secret
	send(401, "pull_request", eleven("Not yet moved", soon(5)))
	secret, hook = string(shared), "/api/webhooks/code/"+host70
	send(202, "pull_request", eleven("Old hook", soon(5)))
	if got := title(); got != "Old hook" {
		t.Fatalf("title %q", got)
	}
	var unhooked int
	set(func() { fake.Hook, unhooked = nil, fake.Unhooked })
	if moved, err := codehosts.NewService(&s).MoveSharedHooks(ctx); moved != 1 || err != nil {
		t.Fatalf("moved %d: %v", moved, err)
	}
	config, _ = fake.Hook["config"].(map[string]any)
	if config["url"] != "https://kam.example.test/api/webhooks/code/"+host70+"/70" || config["secret"] != own || fake.Unhooked != unhooked+1 {
		t.Fatalf("moved to %v, %d removed", fake.Hook, fake.Unhooked-unhooked)
	}
	if n := count("SELECT count(*) FROM code_host_repositories WHERE host_id=$1 AND own_secret AND hook_id=900", host70); n != 1 {
		t.Fatal("the webhook was not moved")
	}
	if moved, err := codehosts.NewService(&s).MoveSharedHooks(ctx); moved != 0 || err != nil {
		t.Fatalf("moved %d again: %v", moved, err)
	}
	send(401, "pull_request", eleven("Forged", soon(6)))
	secret, hook = own, "/api/webhooks/code/"+host70+"/70"
	send(202, "pull_request", eleven("New hook", soon(6)))
	if got := title(); got != "New hook" {
		t.Fatalf("title %q", got)
	}
	set(func() { fake.Unhooked = unhooked })
	exec("DELETE FROM code_host_objects WHERE host=$1 AND repository_id=70 AND number=11", host70)
	good := secret
	secret = "wrong"
	send(401, "pull_request", pull("Forged TST-3", "x", "open", "2026-12-03T11:00:00Z"))
	secret = ""
	send(401, "pull_request", pull("Forged TST-3", "x", "open", "2026-12-03T11:00:00Z"))
	secret = good
	want("owner", 2)

	// The same number on GitHub is another thing, so a link of one host never removes one of the other.
	if n := count("SELECT count(*) FROM code_host_objects WHERE repository_id=30 AND number=7 AND host=(SELECT id::text FROM code_hosts WHERE app AND kind='github')"); n != 1 {
		t.Fatalf("%d GitHub items", n)
	}

	// Branches and commits.
	hash := strings.Repeat("ab", 20)
	push := func(ref, after string) string {
		return `{"ref":"` + ref + `","after":"` + after + `","repository":{"id":70,"full_name":"team/app"},"commits":[{"id":"` + hash + `","message":"Fix panel\n\nFor TST-3"},{"id":"nothash","message":"TST-3"}]}`
	}
	send(202, "push", push("refs/heads/feature/tst-3_panel", hash))
	send(202, "push", push("refs/heads/feature/tst-3_panel", hash))
	send(202, "push", push("refs/tags/tst-3", hash))
	got = want("owner", 2, "branch open feature/tst-3_panel", "commit open Fix panel")
	if got.Links[0].URL != address+"/team/app/src/branch/feature/tst-3_panel" || got.Links[1].URL != address+"/team/app/commit/"+hash || len(got.Activity) != 4 {
		t.Fatalf("refs %+v %+v", got.Links, got.Activity)
	}
	want("colleague", 2)
	item := "/projects/TST/items/" + items[2].String() + "/development"
	ref := `{"host":"` + made.ID + `","repositoryId":70,"kind":"commit","ref":"` + hash + `"}`
	call(404, "viewer", "POST", item+"/remove", ref)
	call(204, "owner", "POST", item+"/remove", ref)
	send(202, "push", push("refs/heads/main", hash))
	want("owner", 2, "branch open feature/tst-3_panel")
	send(202, "delete", `{"ref":"feature/tst-3_panel","ref_type":"branch","repository":{"id":70}}`)
	want("owner", 2)

	// By hand.
	call(404, "viewer", "POST", item, `{"url":"`+address+`/team/app/pulls/8"}`)
	call(422, "owner", "POST", item, `{"url":"`+machine.URL+`/team/app/pulls/8"}`)
	call(422, "colleague", "POST", item, `{"url":"`+address+`/team/app/pulls/8"}`)
	call(409, "unlinked", "POST", item, `{"url":"`+address+`/team/app/pulls/8"}`)
	call(204, "owner", "POST", item, `{"url":"`+address+`/team/app/issues/8"}`)
	want("owner", 2, "pull_request draft By hand")
	call(204, "owner", "POST", item+"/remove", `{"host":"`+made.ID+`","repositoryId":70,"number":8}`)
	want("owner", 2)

	// A repository of one project does not touch the others.
	exec("INSERT INTO projects(key,name) VALUES('OTH','Other')")
	exec("INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'member' FROM projects WHERE key='OTH'", people["owner"])
	call(204, "owner", "POST", "/projects/OTH/repositories", add)
	call(204, "owner", "POST", "/projects/OTH/repositories/linking", linkAll)
	if got := string(call(200, "owner", "POST", repositories+"/remove", add)); !strings.Contains(got, `"hookLeft":false`) || fake.Unhooked != 0 {
		t.Fatalf("the webhook of a repository that OTH lists went: %s", got)
	}
	issue := `{"action":"%s","repository":{"id":70},"issue":{"number":9,"title":"Bug TST-3","state":"open","updated_at":"2026-12-05T10:00:00Z"}}`
	send(202, "issues", fmt.Sprintf(issue, "opened"))
	want("owner", 2)
	call(204, "owner", "POST", repositories, add)
	call(204, "owner", "POST", repositories+"/linking", linkAll)
	send(202, "issues", fmt.Sprintf(issue, "opened"))
	want("owner", 2, "issue open Bug TST-3")
	send(202, "issues", fmt.Sprintf(issue, "deleted"))
	want("owner", 2)
	send(202, "issues", fmt.Sprintf(issue, "opened"))

	// Opening a repository is not enough. Each person sees only the kinds that their token can read.
	send(202, "pull_request", pull("Secret plan TST-3", "x", "open", "2026-12-06T12:00:00Z"))
	send(202, "push", push("refs/heads/tst-3_secret", strings.Repeat("0", 39)+"1"))
	const openIssue, openPull, branch = "issue open Bug TST-3", "pull_request open Secret plan TST-3", "branch open tst-3_secret"
	want("owner", 2, openPull, openIssue, branch)
	for token, titles := range map[string][]string{"tester-token": {openIssue}, "coder-token": {branch}} {
		call(204, "colleague", "POST", accounts, `{"token":"`+token+`"}`)
		set(func() { fake.Asked = nil })
		got := want("colleague", 2, titles...)
		// One question for the repository, and one for each kind.
		if len(fake.Asked) != 4 || got.Hosts[0].Unverified {
			t.Fatalf("%s asked %q, hosts %+v", token, fake.Asked, got.Hosts)
		}
		for _, one := range got.Activity {
			if !strings.HasPrefix(titles[0], one.Kind) {
				t.Fatalf("%s sees activity %+v", token, one)
			}
		}
		if strings.Contains(board("colleague"), "Secret plan") || strings.Contains(board("colleague"), "Bug TST-3") != (token == "tester-token") {
			t.Fatalf("wrong links on the board for %s", token)
		}
	}
	// No answer is not a yes.
	set(func() { fake.Broken = "/repos/team/app/pulls" })
	if got := want("owner", 2, openIssue, branch); !got.Hosts[0].Unverified {
		t.Fatalf("hosts %+v", got.Hosts)
	}
	set(func() { fake.Broken = "" })
	call(204, "colleague", "POST", accounts, `{"token":"stranger-token"}`)

	// Removing a repository stops its news. Removing the host removes everything of it, and nothing of GitHub.
	if got := string(call(200, "owner", "POST", host+"/repositories/remove", `{"repositoryId":70}`)); !strings.Contains(got, "false") || fake.Unhooked != 1 {
		t.Fatalf("webhook stayed: %s", got)
	}
	send(204, "issues", fmt.Sprintf(issue, "closed"))
	call(204, "owner", "POST", host+"/token", `{"token":"admin-token"}`)
	call(204, "owner", "POST", host, `{"name":"  Our   code "}`)
	call(422, "owner", "POST", host, `{"name":"`+strings.Repeat("x", 41)+`"}`)
	call(403, "colleague", "POST", host, `{"name":"Mine"}`)
	if got := count("SELECT count(*) FROM code_hosts WHERE name='Our code'"); got != 1 {
		t.Fatal("the host was not renamed")
	}
	for _, one := range fake.Asked {
		if strings.HasPrefix(one, "stranger-token /repos/team/app/") {
			t.Fatalf("read more than allowed: %s", one)
		}
	}
	github := count("SELECT count(*) FROM item_code_links l JOIN code_host_objects o ON o.id=l.object_id WHERE o.host=(SELECT id::text FROM code_hosts WHERE app AND kind='github')")

	// Removed and connected again. The links to GitHub stay.
	call(200, "owner", "POST", host+"/remove", `{}`)
	if n := count("SELECT count(*) FROM item_code_links"); n != github || n == 0 {
		t.Fatalf("%d links left, want %d", n, github)
	}
	_ = json.Unmarshal(call(201, "owner", "POST", hosts, `{"address":"`+address+`","token":"admin-token"}`), &made)
	host = hosts + "/" + made.ID
	call(204, "owner", "POST", "/integrations/code-host-accounts/"+made.ID, `{"token":"reader-token"}`)
	call(204, "owner", "POST", repositories, `{"host":"`+made.ID+`","repositoryId":70}`)
	call(204, "owner", "POST", repositories+"/linking", `{"host":"`+made.ID+`","repositoryId":70,"linkIssues":true}`)
	config, _ = fake.Hook["config"].(map[string]any)
	secret, hook = fmt.Sprint(config["secret"]), "/api/webhooks/code/"+made.ID+"/70"
	send(202, "issues", fmt.Sprintf(issue, "opened"))
	call(200, "owner", "POST", host+"/remove", `{}`)
	send(404, "issues", fmt.Sprintf(issue, "opened"))
	if n := count("SELECT count(*) FROM code_host_objects WHERE host<>(SELECT id::text FROM code_hosts WHERE app AND kind='github')"); n != 0 || fake.Unhooked != 2 {
		t.Fatalf("%d items left, %d webhooks removed", n, fake.Unhooked)
	}
	if n := count("SELECT count(*) FROM item_code_links"); n != github {
		t.Fatalf("%d GitHub links, want %d", n, github)
	}

	t.Run("GitLab", func(t *testing.T) { testGitLab(t, db, handler, people, items) })
}
