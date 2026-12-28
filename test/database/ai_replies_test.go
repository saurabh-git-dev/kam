package database

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const askPilotText = "[@Pilot](person:00000000-0000-4000-8000-000000000001) "

func testPilotReplies(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	one := func(sql string, args ...any) (text string) {
		t.Helper()
		if err := s.db.QueryRow(t.Context(), sql, args...).Scan(&text); err != nil {
			t.Fatal(err, sql)
		}
		return text
	}
	item := one("SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1")
	s.exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member') ON CONFLICT DO NOTHING", s.projects["TST"], s.member)
	secret := one("INSERT INTO wiki_pages(title,body,updated_by,created_by,private_to) VALUES('Salary checkout plan','numbers nobody sees',$1,$1,$1) RETURNING id::text", s.owner)
	details := "/projects/TST/items/" + item
	answered := func() (string, string) {
		t.Helper()
		for range 100 {
			if s.number("SELECT count(*) FROM pilot_replies WHERE status='running'")+s.number("SELECT count(*) FROM pilot_requests WHERE status='running'") == 0 {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		return one("SELECT status||' '||message FROM pilot_replies ORDER BY question_id DESC LIMIT 1"),
			one("SELECT coalesce((SELECT c.body FROM item_comments c WHERE c.id=r.answer_id AND c.author=pilot()),'') FROM pilot_replies r ORDER BY question_id DESC LIMIT 1")
	}
	ask := func(as, text string) (string, string) {
		t.Helper()
		before := s.number("SELECT count(*) FROM pilot_replies")
		raw, _ := json.Marshal(map[string]string{"body": text})
		s.call(as, "POST", details+"/comments", string(raw), 201)
		if s.number("SELECT count(*) FROM pilot_replies") == before {
			return "", ""
		}
		return answered()
	}

	script(
		scripted("tool_use", block{"text", "Let me look.", ""}, block{"tool", "search_items", `{"query":"checkout"}`}, block{"tool", "search_wiki", `{"query":"checkout"}`},
			block{"tool", "get_item", `{"key":"SEC-1"}`}, block{"tool", "get_wiki_page", `{"id":"` + secret + `"}`}, block{"tool", "project_overview", `{"project":"SEC"}`}, block{"tool", "list_items", `{}`}),
		scripted("tool_use", block{"tool", "suggest_changes", `{"changes":[{"key":"TST-1","priority":"high"}]}`}),
		scripted("end_turn", block{"thinking", "sig-comment", "Thought about checkout"}, block{"text", fmt.Sprintf("See SEC-1, and tell [@Jordan](person:%s). ![x](file:%s)", s.member, secret), ""}))
	first := len(sent())
	status, answer := ask("owner", askPilotText+"what about checkout?")
	if status != "done " || answer != "See SEC-1, and tell @Jordan. x" {
		t.Fatalf("got %q %q", status, answer)
	}
	// SEC lets comments read it, as projects do unless they say no. The private page gives only its address.
	all := strings.Join(sent()[first:], "\n")
	s.check(all, true, "Everyone who can open the item reads it", "SEC checkout", "wiki:"+secret, "My title", "@Pilot what about checkout?", "so it is not read here")
	s.check(all, false, `"display"`, "Salary", "numbers nobody sees", "hunter2")

	// Everyone reads the answer and who asked. The suggestion is only for the person who asked.
	mine, others := s.call("owner", "GET", details+"/comments", "", 200), s.call("member", "GET", details+"/comments", "", 200)
	asked := `"askedBy":{"id":"` + s.owner.String() + `","name":"Casey"}`
	s.check(mine, true, `"status":"done"`, asked, `"suggests":true`, "See SEC-1", `"privateAnswer":null`)
	s.check(others, true, `"status":"done"`, asked, `"suggests":false`, `"chat":null`, "See SEC-1")
	chat := one("SELECT session_id::text FROM pilot_replies WHERE session_id IS NOT NULL ORDER BY question_id DESC LIMIT 1")
	s.check(mine+others, false, "Thought about checkout")
	s.check(others, false, chat)
	s.call("member", "GET", "/ai/chats/"+chat+"/suggestions", "", 404)
	s.check(s.call("owner", "GET", "/ai/chats/"+chat+"/suggestions", "", 200), true, `"priority"`, `"open"`)
	if n := s.number("SELECT count(*) FROM inbox_entries e JOIN pilot_replies r ON r.answer_id=e.activity_id WHERE e.recipient=$1", s.owner); n != 1 {
		t.Fatalf("the person who asked should hear of the answer once, got %d", n)
	}
	// It shows in their inbox by their rules, which take a comment right away.
	if n := s.number("SELECT count(*) FROM inbox_entries e JOIN pilot_replies r ON r.answer_id=e.activity_id WHERE e.recipient=$1 AND e.shown_at<=now()", s.owner); n != 1 {
		t.Fatalf("the answer should show in the inbox of the person who asked, got %d", n)
	}

	// Pilot reads a project that keeps its findings out of other projects' comments in full, with the asker's access, and an
	// answer that read it is only for the person who asked.
	s.call("owner", "POST", "/projects/OPS/ai", `{"inComments":false}`, 204)
	s.check(s.call("owner", "GET", "/ai", "", 200), true, `"key":"OPS"`, `"inComments":false`)
	script(scripted("tool_use", block{"tool", "get_item", `{"key":"OPS-1"}`}, block{"tool", "list_items", `{"project":"OPS"}`}),
		scripted("end_turn", block{"text", "OPS-1 is in progress.", ""}))
	first = len(sent())
	if status, answer = ask("owner", askPilotText+"is OPS-1 done?"); status != "done " || answer != "" {
		t.Fatalf("the answer should not be a comment: %q %q", status, answer)
	}
	all = strings.Join(sent()[first:], "\n")
	s.check(all, true, "If you read anything in OPS work (OPS), your answer is shown only to Casey", "OPS-1: OPS checkout", "Description:")
	s.check(all, false, "only the status")
	private := one("SELECT question_id::text FROM pilot_replies ORDER BY question_id DESC LIMIT 1")
	// A person's questions on one item go on in one session.
	if n := s.number("SELECT count(*) FROM pilot_sessions WHERE surface='comment' AND person_id=$1 AND place_key=$2", s.owner, item); n != 1 {
		t.Fatalf("the person's questions on the item should share one session, got %d", n)
	}
	// The question carries Pilot's state, which only the person who asked reads while the answer is private.
	s.check(s.call("owner", "GET", details+"/comments", "", 200), true, `"answerId":null`, `"privateAnswer":"OPS-1 is in progress."`)
	others = s.call("member", "GET", details+"/comments", "", 200)
	s.check(others, false, "OPS-1 is in progress.", `"answerId":null`)
	if n := s.number("SELECT count(*) FROM item_comments WHERE answers=$1::bigint", private); n != 0 {
		t.Fatal("a private answer became a comment", n)
	}
	// With the switch off, an answer that did not read the project is still a comment for everyone.
	script(scripted("end_turn", block{"text", "Nothing to look up.", ""}))
	if status, answer = ask("owner", askPilotText+"say hi"); status != "done " || answer != "Nothing to look up." {
		t.Fatalf("an answer that read no closed project should be a comment: %q %q", status, answer)
	}
	// With the switch on, the same question gets a comment that everyone reads.
	s.call("owner", "POST", "/projects/OPS/ai", `{"inComments":true}`, 204)
	script(scripted("tool_use", block{"tool", "get_item", `{"key":"OPS-1"}`}), scripted("end_turn", block{"text", "OPS-1 is ready.", ""}))
	first = len(sent())
	if status, answer = ask("owner", askPilotText+"is OPS ready too?"); status != "done " || answer != "OPS-1 is ready." {
		t.Fatalf("got %q %q", status, answer)
	}
	s.check(strings.Join(sent()[first:], "\n"), true, "OPS checkout", "Description:")
	s.check(s.call("member", "GET", details+"/comments", "", 200), true, "OPS-1 is ready.")
	// An earlier answer to the same question, from before, still shows as Pilot's to everyone, with nothing private.
	question := one("SELECT question_id::text FROM pilot_replies ORDER BY question_id DESC LIMIT 1")
	earlier := one(addComments("SELECT item_id,pilot() AS author,'Earlier.' AS body,now() AS at,coalesce(reply_to,id) AS reply_to,id AS answers FROM item_comments WHERE id=$1::bigint"), question)
	s.check(s.call("member", "GET", details+"/comments", "", 200), true, `{"id":`+earlier+`,"author":{"id":"`, `"answers":`+question+`,`)

	// Only the person who asked reads why there is no answer.
	script("not a stream")
	if status, answer = ask("owner", askPilotText+"and now?"); !strings.HasPrefix(status, "failed Pilot could not answer") || answer != "" {
		t.Fatalf("got %q %q", status, answer)
	}
	s.check(s.call("owner", "GET", details+"/comments", "", 200), true, "Pilot could not answer")
	s.check(s.call("member", "GET", details+"/comments", "", 200), false, "Pilot could not answer")

	// Pilot is offered only to people who may use it, where AI is on.
	board := func(want bool) {
		t.Helper()
		s.check(s.call("member", "GET", "/projects/TST/board", "", 200), want, `"name":"Pilot"`)
	}
	board(true)
	s.exec("DELETE FROM role_permissions WHERE kind='instance' AND role='member' AND permission='ai.use'")
	board(false)
	if status, _ := ask("member", askPilotText+"hello"); status != "" {
		t.Fatal("someone without the permission got an answer:", status)
	}
	s.exec("INSERT INTO role_permissions(kind,role,permission) VALUES('instance','member','ai.use')")
	s.call("owner", "POST", "/projects/TST/ai", `{"mode":"off"}`, 204)
	board(false)
	if status, _ := ask("owner", askPilotText+"hello"); status != "" {
		t.Fatal("Pilot answered where AI is off:", status)
	}
	s.call("owner", "POST", "/projects/TST/ai", `{"mode":"propose"}`, 204)
	if status, _ := ask("owner", "Pilot without a mention"); status != "" {
		t.Fatal("Pilot answered without being asked")
	}
}

func testPilotSources(t *testing.T, s suggestionTest, store func(id uuid.UUID, text string), script func(...string), sent func() []string) {
	one := func(sql string, args ...any) (text string) {
		t.Helper()
		if err := s.db.QueryRow(t.Context(), sql, args...).Scan(&text); err != nil {
			t.Fatal(err, sql)
		}
		return text
	}
	item := one("SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1")
	file, picture := uuid.New(), uuid.New()
	s.exec("INSERT INTO files(id,file_name,size_bytes,uploaded_by,media_type,sha256) VALUES($1,'export.log',40,$3,'text/plain','x'),($2,'plan.png',40,$3,'image/png','x')", file, picture, s.owner)
	s.exec("INSERT INTO item_attachments(id,item_id,uploaded_by) VALUES($1,$3,$4),($2,$3,$4)", file, picture, item, s.owner)
	store(picture, "\x89PNG\r\n\x1a\n"+strings.Repeat("p", 32))
	store(file, "Export failed at 12:04.\npassword=hunter2hunter2\nDB_PASSWORD=correcthorse\n{\"apiKey\": \"battery staple\"}\n"+strings.Repeat("more ", 2500)+"\nLAST LINE")
	s.exec("INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret,app) VALUES (gen_random_uuid(),'github','GitHub','https://github.com','','\\x','\\x',true) ON CONFLICT DO NOTHING")
	for number, repo := range map[int]int{7: 71, 8: 72, 9: 73} {
		s.exec("INSERT INTO code_host_objects(host,repository_id,ref,kind,title,state,source_updated_at) VALUES((SELECT id::text FROM code_hosts WHERE app AND kind='github'),$1,$2::bigint::text,'pull_request',$3,'open',now())", repo, number, fmt.Sprintf("Title of %d", number))
		s.exec("INSERT INTO item_code_links(item_id,object_id,source) SELECT $1,id,'manual' FROM code_host_objects WHERE host=(SELECT id::text FROM code_hosts WHERE app AND kind='github') AND repository_id=$2 AND number=$3", item, repo, number)
	}
	open, private := "https://github.com/example/open/pull/7", "https://github.com/example/private/pull/8"
	chat := func() string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(s.call("owner", "POST", "/ai/chats", `{}`, 201)), &made); err != nil {
			t.Fatal(err)
		}
		return "/ai/chats/" + made.ID
	}
	look := func(blocks ...block) string {
		t.Helper()
		script(scripted("tool_use", blocks...), scripted("end_turn", block{"text", "Done.", ""}))
		s.call("owner", "POST", chat()+"/messages", `{"text":"Look"}`, 200)
		all := sent()
		// Only the last message, which has the results. The tools themselves are part of every request.
		var request struct{ Messages []json.RawMessage }
		if err := json.Unmarshal([]byte(all[len(all)-1]), &request); err != nil {
			t.Fatal(err)
		}
		return string(request.Messages[len(request.Messages)-1])
	}
	item1, readLog := block{"tool", "get_item", `{"key":"TST-1"}`}, block{"tool", "read_file", `{"id":"` + file.String() + `"}`}
	readPR := func(address string) block {
		return block{"tool", "read_linked", `{"item":"TST-1","address":"` + address + `"}`}
	}
	got := look(item1, readLog, readPR(open))
	s.check(got, false, "github.com", "Export failed", "Title of")
	// Files can still be attached as copies, so they are listed without being read.
	s.check(got, true, "Not found, or not available", "export.log · 40 bytes · ID", "can be attached, but not read")
	s.call("member", "POST", "/projects/TST/ai", `{"readFiles":true}`, 404)
	s.call("owner", "POST", "/projects/TST/ai", `{"readFiles":true,"readCode":true}`, 204)
	s.check(s.call("owner", "GET", "/ai", "", 200), true, `"readFiles":true`, `"mode":"propose"`, `"codeHosts":["GitHub"]`)

	got = look(item1, readLog, readPR(open), readPR(private), readPR("https://github.com/example/hidden/pull/9"), readPR("https://github.com/example/open/pull/99"),
		block{"tool", "read_file", `{"id":"` + file.String() + `","part":2}`}, block{"tool", "read_file", `{"id":"` + picture.String() + `"}`})
	s.check(got, true, "export.log", "Export failed at 12:04", "Part 1 of 2", "LAST LINE", `"type":"image"`, `"media_type":"image/png"`, open, private, "Title of 7", "Title of 8",
		"Changes of 7", "+const limit = 25", "Asked for changes. Too small", "main.go", "Changes of 8")
	s.check(got, false, "hunter2", "correcthorse", "battery staple", "ENV_VALUE", "Title of 9", "example/hidden", "ghp_", "lockfile-noise")

	// For a comment, the private repository is only an address. The file is open to everyone on the item.
	before := len(sent())
	script(scripted("tool_use", item1, readLog, readPR(open), readPR(private)), scripted("end_turn", block{"text", "Both are open.", ""}))
	raw, _ := json.Marshal(map[string]string{"body": askPilotText + "what do the changes do?"})
	s.call("owner", "POST", "/projects/TST/items/"+item+"/comments", string(raw), 201)
	for range 100 {
		if s.number("SELECT count(*) FROM pilot_requests WHERE status='running'") == 0 && len(sent()) >= before+2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	got = strings.Join(sent()[before:], "\n")
	s.check(got, true, "Export failed at 12:04", "Changes of 7", private, "so it is not read here")
	s.check(got, false, "Title of 8", "Changes of 8")

	// Without a linked account, nobody else's is used.
	s.exec("DELETE FROM github_accounts WHERE person_id=$1", s.owner)
	s.check(look(item1), true, "GitHub: this person has no linked account there")
	s.exec("DELETE FROM item_code_links")
	s.call("owner", "POST", "/projects/TST/ai", `{"readFiles":false,"readCode":false}`, 204)
}
