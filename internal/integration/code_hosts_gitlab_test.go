package integration

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"kam/internal/core/codehosts"
	"kam/test/fakes"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testGitLab(t *testing.T, db *pgxpool.Pool, handler http.Handler, people map[string]uuid.UUID, items []uuid.UUID) {
	ctx := t.Context()
	fake := &fakes.FakeGitLab{Version: "18.4.1-ee"}
	set := func(change func()) { fake.Mu.Lock(); change(); fake.Mu.Unlock() }
	machine := httptest.NewServer(fake)
	defer machine.Close()
	address := machine.URL + "/gitlab"
	call := func(status int, name, method, path, body string) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", "https://kam.example.test")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s %s: got %d %s, want %d", name, method, path, res.Code, res.Body, status)
		}
		if strings.Contains(res.Body.String(), "-token") {
			t.Fatalf("%s shows a secret: %s", path, res.Body)
		}
		return res.Body.String()
	}
	count := func(sql string, args ...any) (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// An address that is no host never gets the token.
	const hosts = "/integrations/code-hosts"
	call(400, "owner", "POST", hosts, `{"address":"`+machine.URL+`","token":"admin-token"}`)
	for _, one := range fake.Asked {
		if !strings.HasPrefix(one, " ") {
			t.Fatalf("token sent to %s", one)
		}
	}
	set(func() { fake.Asked = nil })
	call(400, "owner", "POST", hosts, `{"address":"`+address+`","token":"bad-token"}`)
	if fake.Asked[0] != " /gitlab/api/v4/version" || slices.ContainsFunc(fake.Asked, func(one string) bool { return strings.Contains(one, "/api/v1/") }) {
		t.Fatalf("asked %q", fake.Asked)
	}
	var made struct{ ID string }
	call(400, "owner", "POST", hosts, `{"address":"`+address+`","token":"admin-token","family":"gitea"}`)
	_ = json.Unmarshal([]byte(call(201, "owner", "POST", hosts, `{"family":"gitlab","name":"Our GitLab","address":"`+address+`/","token":"admin-token"}`)), &made)
	host := hosts + "/" + made.ID
	if got := call(200, "owner", "GET", hosts, ""); !strings.Contains(got, `"kind":"gitlab"`) || !strings.Contains(got, `"login":"admin"`) {
		t.Fatalf("host: %s", got)
	}
	// The project adds what its admin's own account can open.
	accounts := "/integrations/code-host-accounts/" + made.ID
	repositories := "/projects/TST/repositories"
	call(409, "owner", "GET", repositories+"/choices?host="+made.ID, "")
	call(204, "owner", "POST", accounts, `{"token":"reader-token"}`)
	if got := call(200, "owner", "GET", repositories+"/choices?host="+made.ID, ""); got != `{"items":[{"id":80,"name":"group/sub/app","addable":true}],"next":""}` {
		t.Fatalf("repositories: %s", got)
	}
	add := `{"host":"` + made.ID + `","repositoryId":80}`
	linkAll := `{"host":"` + made.ID + `","repositoryId":80,"linkPullRequests":true,"linkIssues":true,"linkBranches":true,"linkCommits":true}`

	const project = `"project":{"id":80,"path_with_namespace":"group/sub/app"}`
	thing := func(kind string, iid int, title, state, updated, more string) string {
		return fmt.Sprintf(`{"object_kind":"%s",%s,"object_attributes":{"iid":%d,"title":"%s","description":"","state":"%s","action":"update","updated_at":"%s"%s}}`, kind, project, iid, title, state, updated, more)
	}
	post := func(status int, body string, headers map[string]string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/code/"+made.ID+"/80", strings.NewReader(body))
		for name, value := range headers {
			req.Header.Set(name, value)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s: got %d, want %d", body, res.Code, status)
		}
	}
	secret := ""
	send := func(status int, body string) {
		t.Helper()
		post(status, body, map[string]string{"X-Gitlab-Token": secret})
	}
	send(401, thing("issue", 7, "Early TST-3", "opened", "2026-12-01 10:00:00 UTC", ""))
	set(func() { fake.Blocked = true })
	if got := call(400, "owner", "POST", repositories, add); !strings.Contains(got, "local network") {
		t.Fatalf("blocked: %s", got)
	}
	set(func() { fake.Blocked = false })
	call(204, "owner", "POST", repositories, add)
	call(204, "owner", "POST", repositories+"/linking", linkAll)
	secret, _ = fake.Hook["token"].(string)
	if fake.Hook["url"] != "https://kam.example.test/api/webhooks/code/"+made.ID+"/80" || len(secret) < 32 || fake.Hook["signing_token"] != nil || fake.Hook["confidential_issues_events"] != false {
		t.Fatalf("webhook: %v", fake.Hook)
	}

	for name, token := range map[string]string{"owner": "reader-token", "colleague": "guest-token", "viewer": "stranger-token"} {
		call(204, name, "POST", accounts, `{"token":"`+token+`"}`)
	}
	item := "/projects/TST/items/" + items[2].String() + "/development"
	type development struct {
		Links    []codehosts.DevelopmentLink
		Activity []codehosts.DevelopmentEvent
		Hosts    []struct {
			Kind, Status string
			Unverified   bool
		}
	}
	want := func(name string, titles ...string) (found development) {
		t.Helper()
		if err := json.Unmarshal([]byte(call(200, name, "GET", item, "")), &found); err != nil {
			t.Fatal(err)
		}
		found.Links = slices.DeleteFunc(found.Links, func(one codehosts.DevelopmentLink) bool { return one.Host == "" })
		found.Activity = slices.DeleteFunc(found.Activity, func(one codehosts.DevelopmentEvent) bool { return one.Host == "" })
		got := []string{}
		for _, link := range found.Links {
			got = append(got, fmt.Sprint(link.Kind, " ", link.Number, " ", link.State, " ", link.Title))
		}
		slices.Sort(got)
		if !slices.Equal(got, titles) {
			t.Fatalf("%s sees %q, want %q", name, got, titles)
		}
		return found
	}

	// An issue and a merge request with the same number are two things. Each person sees what their token can read.
	const issue, request = "issue 7 open Issue seven", "pull_request -7 merged Request seven [secret removed]"
	send(202, thing("issue", 7, "Issue TST-3", "opened", "2026-12-01 10:00:00 UTC", ""))
	send(202, thing("merge_request", 7, "Request", "opened", "2026-12-01T10:00:00.000Z", `,"draft":true,"source_branch":"tst-3_x"`))
	got := want("owner", issue, request)
	if len(got.Activity) != 2 || got.Hosts[0].Kind != "gitlab" || got.Links[0].Repository != "group/sub/app" {
		t.Fatalf("owner %+v", got)
	}
	for _, link := range got.Links {
		if part := map[string]string{"issue": "issues", "pull_request": "merge_requests"}[link.Kind]; link.URL != address+"/group/sub/app/-/"+part+"/7" {
			t.Fatalf("link %+v", link)
		}
	}
	if got := want("colleague", issue); len(got.Activity) != 1 || got.Hosts[0].Unverified {
		t.Fatalf("colleague %+v", got)
	}
	if got := call(200, "viewer", "GET", item, ""); strings.Contains(got, "seven") || strings.Contains(got, "group/sub") {
		t.Fatalf("viewer sees %s", got)
	}
	// A merged merge request completes the item that waits for it, done by the host's bot that the project added.
	if _, err := db.Exec(ctx, "INSERT INTO project_members(project_id,person_id,role) SELECT p.id,host_bot($1),'bot' FROM projects p WHERE p.key='TST'", made.ID); err != nil {
		t.Fatal(err)
	}
	call(204, "owner", "POST", item+"/done-when-merged", `{"on":true}`)
	if _, err := db.Exec(ctx, "UPDATE code_host_objects SET state='merged' WHERE kind='pull_request' AND host=(SELECT id::text FROM code_hosts WHERE app AND kind='github')"); err != nil {
		t.Fatal(err)
	}
	send(202, thing("merge_request", 7, "Request TST-3", "merged", "2026-12-01T11:00:00.000Z", `,"source_branch":"x"`))
	if n := count("SELECT count(*) FROM work_items w JOIN project_states s ON s.id=w.state_id WHERE w.id=$1 AND s.state_group='completed'", items[2]); n != 1 {
		t.Fatal("the merged merge request did not complete the item")
	}
	board := func(name string) string { return call(200, name, "GET", "/projects/TST/development", "") }
	if !strings.Contains(board("owner"), "Request seven") || strings.Contains(board("colleague"), "Request seven") || !strings.Contains(board("colleague"), "Issue seven") || strings.Contains(board("viewer"), "seven") {
		t.Fatal("wrong links on the board")
	}
	set(func() { fake.Down = true })
	if got := want("owner"); !got.Hosts[0].Unverified {
		t.Fatalf("hosts %+v", got.Hosts)
	}
	set(func() { fake.Down = false })

	// Confidential issues. A message about one changes nothing, and a link by hand shows only to who can read it.
	send(202, thing("issue", 6, "Hidden leak TST-3", "opened", "2026-12-01T10:00:00Z", `,"confidential":true`))
	want("owner", issue, request)
	call(422, "colleague", "POST", item, `{"url":"`+address+`/group/sub/app/-/issues/6"}`)
	call(204, "owner", "POST", item, `{"url":"`+address+`/group/sub/app/-/work_items/6"}`)
	want("owner", "issue 6 open Hidden leak", issue, request)
	if got := call(200, "colleague", "GET", item, ""); strings.Contains(got, "leak") || strings.Contains(got, "onfidential") || strings.Contains(got, "issues/6") {
		t.Fatalf("colleague sees %s", got)
	}
	if strings.Contains(board("colleague"), "issues/6") {
		t.Fatal("a confidential issue on the board")
	}
	if n := count("SELECT count(*) FROM code_host_objects WHERE title LIKE '%leak%'"); n != 0 {
		t.Fatal("kept the title of a confidential issue")
	}

	// By hand, and away again without touching the issue of the same number.
	call(204, "owner", "POST", item+"/remove", `{"host":"`+made.ID+`","repositoryId":80,"number":6,"kind":"issue"}`)
	call(204, "owner", "POST", item+"/remove", `{"host":"`+made.ID+`","repositoryId":80,"number":-7,"kind":"pull_request"}`)
	want("owner", issue)
	call(204, "owner", "POST", item, `{"url":"`+address+`/group/sub/app/-/merge_requests/8"}`)
	want("owner", issue, "pull_request -8 draft By hand")
	call(204, "owner", "POST", item+"/remove", `{"host":"`+made.ID+`","repositoryId":80,"number":-8,"kind":"pull_request"}`)

	// Branches and commits are only for who can read code.
	hash := strings.Repeat("cd", 20)
	push := func(after string) string {
		return `{"object_kind":"push","ref":"refs/heads/fix/tst-3","after":"` + after + `",` + project + `,"commits":[{"id":"` + hash + `","message":"Fix it\n\nFor TST-3"}]}`
	}
	send(202, push(hash))
	got = want("owner", "branch 0 open fix/tst-3", "commit 0 open Fix it", issue)
	for _, link := range got.Links {
		if link.Kind == "branch" && link.URL != address+"/group/sub/app/-/tree/fix/tst-3" || link.Kind == "commit" && link.URL != address+"/group/sub/app/-/commit/"+hash {
			t.Fatalf("link %+v", link)
		}
	}
	want("colleague", issue)
	send(202, strings.Replace(push(strings.Repeat("0", 40)), `"commits":[{"id":"`+hash+`","message":"Fix it\n\nFor TST-3"}]`, `"commits":[]`, 1))
	want("owner", "commit 0 open Fix it", issue)

	// Other projects and other senders.
	// The webhook of one project cannot speak for another (ATL-208).
	send(401, strings.Replace(thing("issue", 9, "Other TST-3", "opened", "2026-12-01T10:00:00Z", ""), `"id":80`, `"id":81`, 1))
	good := secret
	for _, secret = range []string{"", "wrong"} {
		send(401, thing("issue", 9, "Forged TST-3", "opened", "2026-12-01T10:00:00Z", ""))
	}
	if n := count("SELECT count(*) FROM code_host_objects WHERE number=9 AND host=$1", made.ID); n != 0 {
		t.Fatal("saved a message that is not from the project")
	}

	// A version that signs its messages never gets the secret itself.
	call(200, "owner", "POST", repositories+"/remove", add)
	set(func() { fake.Version = "19.2.0" })
	call(204, "owner", "POST", repositories, add)
	call(204, "owner", "POST", repositories+"/linking", linkAll)
	sealed, _ := fake.Hook["signing_token"].(string)
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(sealed, "whsec_"))
	if err != nil || len(key) != 32 || fake.Hook["token"] != nil || strings.Contains(fmt.Sprint(fake.Hook), good) {
		t.Fatalf("webhook: %v", fake.Hook)
	}
	sign := func(body string) map[string]string {
		stamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte("id-1." + stamp + "." + body))
		return map[string]string{"webhook-id": "id-1", "webhook-timestamp": stamp, "webhook-signature": "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))}
	}
	body := thing("issue", 7, "Issue without a key", "opened", "2026-12-02T10:00:00Z", "")
	post(401, body+" ", sign(body))
	post(202, body, sign(body))
	want("owner", "commit 0 open Fix it")
	// GitLab sends the same Idempotency-Key when it tries again. The message is read once.
	again := thing("issue", 7, "Issue sent twice", "opened", "2026-12-03T10:00:00Z", "")
	headers := sign(again)
	headers["Idempotency-Key"] = "3f0a7c4e-1111-4222-8333-444455556666"
	post(202, again, headers)
	if _, err := db.Exec(t.Context(), "UPDATE code_host_objects SET title='Changed since' WHERE host=$1 AND number=7", made.ID); err != nil {
		t.Fatal(err)
	}
	post(200, again, headers)
	if n := count("SELECT count(*) FROM code_host_objects WHERE host=$1 AND number=7 AND title='Changed since'", made.ID); n != 1 {
		t.Fatal("a repeated delivery was read again")
	}

	// Removing the host takes everything of it along.
	github := count("SELECT count(*) FROM item_code_links l JOIN code_host_objects o ON o.id=l.object_id WHERE o.host=(SELECT id::text FROM code_hosts WHERE app AND kind='github')")
	call(200, "owner", "POST", host+"/remove", `{}`)
	if count("SELECT count(*) FROM code_hosts WHERE NOT app") != 0 || count("SELECT count(*) FROM code_host_objects WHERE host<>(SELECT id::text FROM code_hosts WHERE app AND kind='github')") != 0 || count("SELECT count(*) FROM item_code_links") != github {
		t.Fatal("something of GitLab stayed, or something else went")
	}
	if fake.Unhooked != 2 {
		t.Fatalf("%d webhooks removed", fake.Unhooked)
	}
}
