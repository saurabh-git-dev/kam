package database

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"kam/internal/core/pilot"

	"github.com/google/uuid"
)

func testPilotFiles(t *testing.T, s suggestionTest, stored *testStorage, script func(...string), sent func() []string) {
	one := func(sql string, args ...any) (text string) {
		t.Helper()
		if err := s.db.QueryRow(t.Context(), sql, args...).Scan(&text); err != nil {
			t.Fatal(err, sql)
		}
		return text
	}
	newChat := func(as string) string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(s.call(as, "POST", "/pilot/sessions", `{}`, 201)), &made); err != nil {
			t.Fatal(err)
		}
		return "/pilot/sessions/" + made.ID
	}
	last := func() string {
		all := sent()
		return all[len(all)-1]
	}
	picture := "\x89PNG\r\n\x1a\n" + strings.Repeat("q", 40)
	chat := newChat("owner")
	var added struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("owner", "POST", chat+"/files?name=shot.png", picture, 201)), &added); err != nil {
		t.Fatal(err)
	}
	s.call("owner", "POST", chat+"/files?name=empty.txt", "", 413)
	// Only the person whose chat it is can open the file.
	s.check(s.call("owner", "GET", chat+"/files/"+added.ID, "", 200), true, "qqqq")
	s.call("member", "GET", chat+"/files/"+added.ID, "", 404)
	s.call("owner", "POST", chat+"/messages", `{"text":"What is this?","files":["`+uuid.NewString()+`"]}`, 422)

	// Pilot looks at it only in the answer that opens it. The saved chat keeps a note, not the picture.
	script(scripted("tool_use", block{"tool", "read_file", `{"id":"` + added.ID + `"}`}), scripted("end_turn", block{"text", "A screenshot.", ""}))
	s.call("owner", "POST", chat+"/messages", `{"text":"What is this?","files":["`+added.ID+`"]}`, 200)
	s.check(last(), true, `"type":"image"`, `"media_type":"image/png"`, "The person added these files", "shot.png")
	s.check(one("SELECT string_agg(content::text,'') FROM pilot_messages WHERE session_id=$1::uuid", strings.TrimPrefix(chat, "/pilot/sessions/")), false, `"base64"`)
	s.check(one("SELECT files::text FROM pilot_messages WHERE session_id=$1::uuid AND files IS NOT NULL", strings.TrimPrefix(chat, "/pilot/sessions/")), true,
		`"id": "`+added.ID+`"`, `"key": ""`, `"name": "shot.png"`, `"type": "image/png"`, `"size": 48`)
	s.check(s.call("owner", "GET", chat, "", 200), true, `"files":[{"id":"`+added.ID+`","name":"shot.png","mediaType":"image/png"`)

	// A new work item takes copies of the ticked files: the picture from the chat, but not the unticked log.
	log := one("SELECT a.id::text FROM item_attachments a JOIN files f ON f.id=a.id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND f.file_name='export.log'")
	script(scripted("tool_use", block{"tool", "suggest_new_items", `{"project":"TST","items":[{"title":"Broken screen","files":["` + added.ID + `","` + log + `"]}]}`}),
		scripted("end_turn", block{"text", "Here it is.", ""}))
	s.call("owner", "POST", chat+"/messages", `{"text":"Make a bug with the screenshot"}`, 200)
	var shown []pilot.ShownAction
	if err := json.Unmarshal(listItems(s.call("owner", "GET", chat+"/actions", "", 200)), &shown); err != nil {
		t.Fatal(err)
	}
	made := shown[len(shown)-1]
	var take []int
	for i, field := range made.Fields {
		if field.Name != "file" || field.New == added.ID {
			take = append(take, i)
		}
		if field.Name == "file" && (field.File == nil || field.NewText == "") {
			t.Fatalf("a file to attach does not say what it is: %+v", field)
		}
	}
	if len(take) != len(made.Fields)-1 {
		t.Fatalf("the card should list both files: %+v", made.Fields)
	}
	raw, _ := json.Marshal(map[string]any{"action": "apply", "ids": []uuid.UUID{made.ID}, "take": map[uuid.UUID][]int{made.ID: take}})
	s.check(s.call("owner", "POST", chat+"/actions", string(raw), 200), true, `{"problems":{},"offers":{}}`)
	copied := one("SELECT string_agg(a.id::text||' '||f.file_name||' '||p.key,',') FROM item_attachments a JOIN files f ON f.id=a.id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id WHERE w.title='Broken screen' AND a.deleted_at IS NULL")
	id, rest, _ := strings.Cut(copied, " ")
	if rest != "shot.png TST" || id == added.ID || id == log {
		t.Fatalf("want one copy of the picture under a new ID on the new item, got %q", copied)
	}
	stored.Lock()
	same := stored.files[id] == picture && stored.files[added.ID] == picture
	stored.Unlock()
	if !same {
		t.Fatal("the copy and the original should both be stored")
	}
	// The copy follows its item: whoever reads TST sees it. The original stays in the owner's chat only.
	s.check(s.call("member", "GET", "/projects/TST/items/"+one("SELECT id::text FROM work_items WHERE title='Broken screen'")+"/attachments/"+id, "", 200), true, "qqqq")
	s.call("member", "GET", chat+"/files/"+added.ID, "", 404)

	// A picture that the person adds while editing belongs to the item once the suggestion is applied.
	upload := func(name string) string {
		t.Helper()
		var file struct{ ID string }
		if err := json.Unmarshal([]byte(s.call("owner", "POST", "/files?name="+name, picture+name, 201)), &file); err != nil {
			t.Fatal(err)
		}
		return file.ID
	}
	editAndApply := func(field, text string) {
		t.Helper()
		if err := json.Unmarshal(listItems(s.call("owner", "GET", chat+"/actions", "", 200)), &shown); err != nil {
			t.Fatal(err)
		}
		id := shown[len(shown)-1].ID
		body, _ := json.Marshal(map[string]string{field: text})
		s.call("owner", "POST", chat+"/actions/"+id.String(), string(body), 204)
		s.check(s.call("owner", "POST", chat+"/actions", `{"action":"apply","ids":["`+id.String()+`"]}`, 200), true, `{"problems":{},"offers":{}}`)
	}
	onItem := func(file string) string {
		t.Helper()
		return one("SELECT count(*)::text FROM item_attachments a JOIN work_items w ON w.id=a.item_id WHERE a.id=$1::uuid AND NOT a.draft AND w.title='With a picture'", file)
	}
	drawn, noted := upload("drawn.png"), upload("noted.png")
	script(scripted("tool_use", block{"tool", "suggest_new_items", `{"project":"TST","items":[{"title":"With a picture","description":"Before"}]}`}),
		scripted("end_turn", block{"text", "Here it is.", ""}))
	s.call("owner", "POST", chat+"/messages", `{"text":"Make another"}`, 200)
	link := "[#TST-1](item:" + one("SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1") + ")"
	described := "See " + link + "\n\n![drawn.png](file:" + drawn + ")"
	editAndApply("description", described)
	if got := one("SELECT description FROM work_items WHERE title='With a picture'"); got != described || onItem(drawn) != "1" {
		t.Fatalf("the picture of the edited description is not on the item, or its text changed: %q", got)
	}
	key := one("SELECT 'TST-'||number FROM work_items WHERE title='With a picture'")
	script(scripted("tool_use", block{"tool", "suggest_changes", `{"changes":[{"key":"` + key + `","comment":"Before"}]}`}),
		scripted("end_turn", block{"text", "Here it is.", ""}))
	s.call("owner", "POST", chat+"/messages", `{"text":"Comment on it"}`, 200)
	editAndApply("comment", "![noted.png](file:"+noted+")")
	if onItem(noted) != "1" {
		t.Fatal("the picture of the edited comment is not on the item")
	}

	// Nobody can attach a file they can't see, such as someone else's chat file.
	theirs := newChat("member")
	script(scripted("tool_use", block{"tool", "suggest_new_items", `{"project":"TST","items":[{"title":"Taken","files":["` + added.ID + `"]}]}`}),
		scripted("end_turn", block{"text", "No.", ""}))
	s.call("member", "POST", theirs+"/messages", `{"text":"Attach that picture"}`, 200)
	s.check(last(), true, "Not found, or not available")
	if strings.Contains(s.call("member", "GET", theirs+"/actions", "", 200), `"name":"file"`) {
		t.Fatal("a file that the person can't see was offered")
	}
	if slices.Contains([]string{"0"}, one("SELECT count(*)::text FROM pilot_session_files")) {
		t.Fatal("the chat's file is gone")
	}
	// Deleting the chat leaves its files linked nowhere, for the sweep of unlinked files to delete.
	s.call("owner", "POST", chat+"/remove", "", 204)
	s.check(one("SELECT count(*)::text FROM files WHERE id=$1::uuid AND NOT file_linked(id)", added.ID), true, "1")
}
