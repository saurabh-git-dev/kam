package database

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/inference"
	"kam/internal/core/pilot/assistant"
	"kam/internal/database/migration"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The messages of the chats saved before kam had its own blocks, one row each, in the order of a chat.
var blocksBefore = []struct{ role, content string }{
	{"user", `[{"type":"text","text":"<context>today</context>"},{"type":"text","text":"What is TST-1?"}]`},
	{"assistant", `[{"signature":"sig","thinking":"Which item?","type":"thinking"},{"citations":[{"url":"https://a.example","encrypted_index":"e"}],"text":"See","type":"text"},{"caller":{"type":"direct"},"id":"toolu_1","input":{"key":"TST-1","all":true},"name":"get_item","type":"tool_use"}]`},
	{"user", `[{"type":"tool_result","tool_use_id":"toolu_1","content":"TST-1: Start"},{"type":"tool_result","tool_use_id":"toolu_2","content":"Not found","is_error":true},{"type":"tool_result","tool_use_id":"toolu_3"}]`},
	// Two lookups at once: both calls, then both results.
	{"assistant", `[{"id":"srvtoolu_1","input":{"query":"kam"},"name":"web_search","type":"server_tool_use"},{"id":"srvtoolu_2","input":{"url":"https://a.example/b"},"name":"web_fetch","type":"server_tool_use"},` +
		`{"content":[{"encrypted_content":"x","title":"A","url":"https://a.example","page_age":null,"type":"web_search_result"}],"tool_use_id":"srvtoolu_1","type":"web_search_tool_result"},` +
		`{"content":{"type":"web_fetch_result","url":"https://a.example/b","content":{"type":"document","title":"B"}},"tool_use_id":"srvtoolu_2","type":"web_fetch_tool_result"},{"text":"Found it.","type":"text"}]`},
	// A search whose result came with the next reply, after a call of kam's.
	{"assistant", `[{"id":"toolu_4","input":{},"name":"list_code","type":"tool_use"},{"id":"srvtoolu_3","input":{"query":"later"},"name":"web_search","type":"server_tool_use"}]`},
	{"user", `[{"type":"tool_result","tool_use_id":"toolu_4","content":"None"}]`},
	{"assistant", `[{"content":{"type":"web_search_tool_result_error","error_code":"unavailable"},"tool_use_id":"srvtoolu_3","type":"web_search_tool_result"},{"text":"Nothing.","type":"text"}]`},
	// OpenAI's lookups, as it saved them in Claude's format.
	{"assistant", `[{"type":"server_tool_use","id":"ws_1","name":"web_search","input":{"query":"q"}},{"type":"web_search_tool_result","tool_use_id":"ws_1","content":[{"type":"web_search_result","url":"https://q.example","title":""}]},` +
		`{"type":"server_tool_use","id":"ws_2","name":"web_fetch","input":{"url":"https://q.example/p"}},{"type":"web_fetch_tool_result","tool_use_id":"ws_2","content":{"type":"web_fetch_tool_error","error_code":"unavailable"}},{"type":"text","text":"Done."}]`},
	{"assistant", `[{"type":"redacted_thinking","data":"r"},{"type":"fallback","from":"one"},{"type":"text","text":""}]`},
	{"assistant", `[]`},
	{"summary", `[{"type":"text","text":"So far."}]`},
}

// What the way up makes of them.
var blocksAfter = []string{
	`[{"kind":"text","text":"<context>today</context>"},{"kind":"text","text":"What is TST-1?"}]`,
	`[{"kind":"thought","text":"Which item?","own":{"provider":"anthropic","data":{"signature":"sig"}}},{"kind":"text","text":"See","own":{"provider":"anthropic","data":{"citations":[{"url":"https://a.example","encrypted_index":"e"}]}}},` +
		`{"kind":"call","id":"toolu_1","name":"get_item","input":{"key":"TST-1","all":true},"own":{"provider":"anthropic","data":{"caller":{"type":"direct"}}}}]`,
	`[{"kind":"result","id":"toolu_1","text":"TST-1: Start"},{"kind":"result","id":"toolu_2","text":"Not found","failed":true},{"kind":"result","id":"toolu_3"}]`,
	`[{"kind":"search","id":"srvtoolu_1","query":"kam","found":[{"url":"https://a.example","title":"A"}],"own":{"provider":"anthropic","data":{"id":"srvtoolu_1","input":{"query":"kam"},"name":"web_search","type":"server_tool_use"}}},` +
		`{"kind":"page","id":"srvtoolu_2","url":"https://a.example/b","title":"B","own":{"provider":"anthropic","data":{"id":"srvtoolu_2","input":{"url":"https://a.example/b"},"name":"web_fetch","type":"server_tool_use"}}},` +
		`{"kind":"opaque","own":{"provider":"anthropic","data":{"content":[{"encrypted_content":"x","title":"A","url":"https://a.example","page_age":null,"type":"web_search_result"}],"tool_use_id":"srvtoolu_1","type":"web_search_tool_result"}}},` +
		`{"kind":"opaque","own":{"provider":"anthropic","data":{"content":{"type":"web_fetch_result","url":"https://a.example/b","content":{"type":"document","title":"B"}},"tool_use_id":"srvtoolu_2","type":"web_fetch_tool_result"}}},{"kind":"text","text":"Found it."}]`,
	`[{"kind":"call","id":"toolu_4","name":"list_code","input":{}},{"kind":"search","id":"srvtoolu_3","query":"later","pending":true,"own":{"provider":"anthropic","data":{"id":"srvtoolu_3","input":{"query":"later"},"name":"web_search","type":"server_tool_use"}}}]`,
	`[{"kind":"result","id":"toolu_4","text":"None"}]`,
	`[{"kind":"opaque","own":{"provider":"anthropic","data":{"content":{"type":"web_search_tool_result_error","error_code":"unavailable"},"tool_use_id":"srvtoolu_3","type":"web_search_tool_result"}}},{"kind":"text","text":"Nothing."}]`,
	`[{"kind":"search","id":"ws_1","query":"q","found":[{"url":"https://q.example"}],"own":{"provider":"openai","data":{"type":"server_tool_use","id":"ws_1","name":"web_search","input":{"query":"q"}}}},` +
		`{"kind":"opaque","own":{"provider":"openai","data":{"type":"web_search_tool_result","tool_use_id":"ws_1","content":[{"type":"web_search_result","url":"https://q.example","title":""}]}}},` +
		`{"kind":"page","id":"ws_2","url":"https://q.example/p","failed":true,"own":{"provider":"openai","data":{"type":"server_tool_use","id":"ws_2","name":"web_fetch","input":{"url":"https://q.example/p"}}}},` +
		`{"kind":"opaque","own":{"provider":"openai","data":{"type":"web_fetch_tool_result","tool_use_id":"ws_2","content":{"type":"web_fetch_tool_error","error_code":"unavailable"}}}},{"kind":"text","text":"Done."}]`,
	`[{"kind":"opaque","own":{"provider":"anthropic","data":{"type":"redacted_thinking","data":"r"}}},{"kind":"opaque","own":{"provider":"anthropic","data":{"type":"fallback","from":"one"}}},{"kind":"text"}]`,
	`[]`,
	`[{"kind":"text","text":"So far."}]`,
}

// Saved chats move to kam's blocks and back without losing anything: the way down gives every block back as it was,
// the way up again makes the same blocks, and kam reads what the way up wrote. A lookup that OpenAI saved after the way
// up goes down as OpenAI saved them before.
func TestPilotBlocksMigration(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_BLOCKS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_BLOCKS_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	down := func() {
		t.Helper()
		for {
			done, err := migration.Applied(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(done, "core/0030") {
				return
			}
			if err := migration.Run(ctx, db, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	rows := func() (ids []int64, contents []string) {
		t.Helper()
		got, err := db.Query(ctx, "SELECT id, content::text FROM pilot_messages ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		defer got.Close()
		for got.Next() {
			var id int64
			var content string
			if err := got.Scan(&id, &content); err != nil {
				t.Fatal(err)
			}
			ids, contents = append(ids, id), append(contents, content)
		}
		return ids, contents
	}
	down()
	var chat string
	err = db.QueryRow(ctx, `WITH p AS (INSERT INTO people(email, name) VALUES ('blocks@example.com', 'Blocks') RETURNING id)
INSERT INTO pilot_chats(person_id) SELECT id FROM p RETURNING id::text`).Scan(&chat)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range blocksBefore {
		if _, err := db.Exec(ctx, "INSERT INTO pilot_messages(chat_id, role, content) VALUES ($1, $2, $3::json)", chat, one.role, one.content); err != nil {
			t.Fatal(err)
		}
	}

	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	ids, up := rows()
	for i, content := range up {
		sameJSON(t, "up", content, blocksAfter[i])
	}
	// The input of a call keeps its text, which a provider sends on as it is.
	if !strings.Contains(up[1], `"input" : {"key":"TST-1","all":true}`) {
		t.Errorf("the input of a call changed: %s", up[1])
	}
	var steps []string
	for _, entry := range readsBlocks(t, up) {
		for _, piece := range entry.Parts {
			if piece.Step != nil {
				steps = append(steps, fmt.Sprintf("%s|%s|%t", piece.Step.Text, piece.Step.Title, piece.Step.Failed))
			}
		}
	}
	// The search that answered with the next reply shows as asked, as it did while it ran.
	want := []string{"Read||false", "Searched the web for “kam”||false", "Read|B|false", "Looked up the repositories||false",
		"Searched the web for “later”||false", "Searched the web for “q”||false", "Read||true"}
	if !slices.Equal(steps, want) {
		t.Errorf("steps %q", steps)
	}

	// Written after the way up: a search of OpenAI's, which has no data of its own.
	if _, err := db.Exec(ctx, "INSERT INTO pilot_messages(chat_id, role, content) VALUES ($1, 'assistant', $2)", chat,
		inference.Pack(inference.Block{Kind: inference.KindSearch, ID: "ws_9", Query: "new", Found: []inference.Found{{URL: "https://n.example", Title: "N"}}},
			inference.Block{Kind: inference.KindPage, ID: "ws_8", URL: "https://n.example/p"}, inference.Block{Kind: inference.KindSearch, ID: "ws_7", Query: "off", Failed: true})); err != nil {
		t.Fatal(err)
	}
	down()
	_, back := rows()
	for i, one := range blocksBefore {
		sameJSON(t, "down", back[i], one.content)
	}
	if !strings.Contains(back[1], `"input" : {"key":"TST-1","all":true}`) {
		t.Errorf("the input of a call changed on the way down: %s", back[1])
	}
	sameJSON(t, "down of a new search", back[len(blocksBefore)], `[{"type":"server_tool_use","id":"ws_9","name":"web_search","input":{"query":"new"}},`+
		`{"type":"web_search_tool_result","tool_use_id":"ws_9","content":[{"type":"web_search_result","url":"https://n.example","title":"N"}]},`+
		`{"type":"server_tool_use","id":"ws_8","name":"web_fetch","input":{"url":"https://n.example/p"}},{"type":"web_fetch_tool_result","tool_use_id":"ws_8","content":{"type":"web_fetch_result","url":"https://n.example/p"}},`+
		`{"type":"server_tool_use","id":"ws_7","name":"web_search","input":{"query":"off"}},{"type":"web_search_tool_result","tool_use_id":"ws_7","content":{"type":"web_search_tool_result_error","error_code":"unavailable"}}]`)

	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	again, upAgain := rows()
	for i := range ids {
		if again[i] != ids[i] || upAgain[i] != up[i] {
			t.Errorf("row %d went up again as %s, not %s", ids[i], upAgain[i], up[i])
		}
	}
}

func sameJSON(t *testing.T, step, got, want string) {
	t.Helper()
	var a, b any
	if err := json.Unmarshal([]byte(got), &a); err != nil {
		t.Fatalf("%s: %v in %s", step, err, got)
	}
	if err := json.Unmarshal([]byte(want), &b); err != nil {
		t.Fatalf("%s: %v in the wanted %s", step, err, want)
	}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	if string(x) != string(y) {
		t.Errorf("%s:\n got  %s\n want %s", step, x, y)
	}
}

// readsBlocks shows the chat as its owner sees it, which reads every block.
func readsBlocks(t *testing.T, contents []string) []assistant.Entry {
	t.Helper()
	roles := []string{}
	for _, one := range blocksBefore {
		roles = append(roles, one.role)
	}
	messages := make([]assistant.Message, len(contents))
	endings := make([]string, len(contents))
	times := make([]time.Time, len(contents))
	for i, content := range contents {
		messages[i] = assistant.Message{Role: roles[i], Content: json.RawMessage(content)}
		if _, err := inference.Unpack(messages[i].Content); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
	}
	shown, err := assistant.Show(messages, endings, times)
	if err != nil {
		t.Fatal(err)
	}
	return shown
}
