package slack

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
)

// An answer is one message: its words, what it changes in kam and its reminders, in that order with a divider
// between them, each reminder once with one row of buttons.
func TestAnswerIsOneMessage(t *testing.T) {
	h := Hub{plug: &provider.Plug{Origin: "https://kam.test"}}
	session, reminder := uuid.New(), uuid.New()
	answer := assistant.Answer{Session: session, Number: 7, Text: "**[PCK-2](PCK-2)** is In Progress.",
		Plan: []assistant.Step{{ID: uuid.New(), Line: "PCK-3 · Basket", Details: "Priority: None → High", State: "open", OnlySuggests: "Pilot check"}},
		// Pilot made the reminder and then changed it: it is one part.
		Actions: []assistant.Action{{Reminder: reminder, Once: true}, {Reminder: reminder, Once: true}}}
	here := &threadPlace{Channel: "C1", Thread: "1.2", People: map[string]string{"Max": "U2"}}
	kept := keptOf(answer, true, here)
	if len(kept.Reminders) != 1 || kept.Here.People != nil {
		t.Fatalf("a reminder changed twice should be kept once, without the names of the question: %+v", kept)
	}
	view := answerView{Answer: answer, Kept: kept, Reminders: map[uuid.UUID]chat.Reminder{reminder: {ID: reminder, Title: "Check PCK-2", When: "tomorrow at 10:00 (in 20 h)", Once: true}}}
	_, blocks := h.answerMessage(view, true, time.Now())
	var kinds []string
	for _, block := range blocks {
		kinds = append(kinds, block["type"].(string))
	}
	if got := strings.Join(kinds, " "); got != "rich_text divider section actions actions divider section actions context" {
		t.Errorf("the parts are out of order: %s", got)
	}
	raw, _ := json.Marshal(blocks)
	for _, want := range []string{"https://kam.test/projects/PCK?item=PCK-2", "⏰ *Tomorrow at 10:00 (in 20 h)* · Check PCK-2", "Pilot only suggests in Pilot check.",
		`"block_id":"pa:` + session.String() + `:7:`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the message misses %q: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "](PCK-2)") || strings.Count(string(raw), "Cancel") != 1 || strings.Contains(string(raw), "Share in channel") {
		t.Errorf("a raw link, a second row of reminder buttons or Share is in the message: %s", raw)
	}
	if got, number, ok := answerOfBlock(answerKey(session, 7, 3)); !ok || got != session || number != 7 {
		t.Error("the answer is not read back from its block")
	}
	// An answer that is only its steps has no words and no empty block.
	view = answerView{Answer: assistant.Answer{Session: session, Number: 8, Plan: []assistant.Step{{ID: uuid.New(), Line: "PCK-3 · Basket", State: "applied", Direct: true}}}}
	text, blocks := h.answerMessage(view, true, time.Now())
	if text != "PCK-3 · Basket" || blocks[0]["type"] != "rich_text" || blocks[1]["type"] != "actions" {
		raw, _ = json.Marshal(blocks)
		t.Errorf("the steps alone should be the message: %q %s", text, raw)
	}
}

// Work items the answer names are shown as themselves: one as its card, more as a row each and a link to the rest.
func TestAnswerShowsItems(t *testing.T) {
	h := Hub{plug: &provider.Plug{Origin: "https://kam.test"}}
	session := uuid.New()
	card := func(n int64, title string) chat.Card {
		return chat.Card{ID: uuid.New(), ProjectKey: "PCK", Number: n, Title: title, State: "Todo", Priority: "urgent", CanEdit: true}
	}
	view := answerView{Answer: assistant.Answer{Session: session, Number: 3, Text: "7 open items have no owner."},
		Kept: answerKept{Items: []string{"PCK-10", "PCK-11"}, Total: 7}, Cards: []chat.Card{card(10, "Checkout is slow"), card(11, "Checkout fails")}}
	_, blocks := h.answerMessage(view, true, time.Now())
	raw, _ := json.Marshal(blocks)
	for _, want := range []string{"PCK-10 · Checkout is slow", "Todo · Urgent", "And 5 more.", "Open the list in kam"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the rows miss %q: %s", want, raw)
		}
	}
	if strings.Count(string(raw), `"Details"`) != 2 || strings.Count(string(raw), `"Edit"`) != 2 || strings.Contains(string(raw), "Comment") {
		t.Errorf("each row should have Details and Edit: %s", raw)
	}
	// The count is said once: Pilot's line when it wrote one, the count only when it wrote none.
	if strings.Contains(string(raw), "7 work items") {
		t.Errorf("the count is said twice: %s", raw)
	}
	view.Answer.Text = ""
	_, blocks = h.answerMessage(view, true, time.Now())
	if raw, _ = json.Marshal(blocks); !strings.Contains(string(raw), "7 work items") {
		t.Errorf("without Pilot's line the count should stand above the rows: %s", raw)
	}
	view.Kept, view.Cards = answerKept{Items: []string{"PCK-2"}, Total: 1}, []chat.Card{card(2, "Made by Claude")}
	_, blocks = h.answerMessage(view, true, time.Now())
	if raw, _ = json.Marshal(blocks); !strings.Contains(string(raw), "Comment") || strings.Contains(string(raw), "more.") {
		t.Errorf("one item should be its card: %s", raw)
	}
}

// New work Pilot filed in the backlog can move on to Todo from under the plan.
func TestMoveToTodo(t *testing.T) {
	h := Hub{plug: &provider.Plug{Origin: "https://kam.test"}}
	view := answerView{Answer: assistant.Answer{Session: uuid.New(), Number: 4, Plan: []assistant.Step{{ID: uuid.New(), Line: "New item PCK-17 · Plan look",
		Details: "State: Backlog", State: "applied", Direct: true, Item: "PCK-17", Made: true}}}, Backlog: []string{"PCK-17"}}
	_, blocks := h.answerMessage(view, true, time.Now())
	raw, _ := json.Marshal(blocks)
	if !strings.Contains(string(raw), `"Move to Todo"`) || !strings.Contains(string(raw), `\"k\":\"PCK-17\"`) || !strings.Contains(string(raw), `"Undo"`) {
		t.Errorf("the new item should offer Move to Todo beside Undo: %s", raw)
	}
	// They are one row: Undo, then Move to Todo.
	var rows []string
	for _, block := range blocks {
		if block["type"] == "actions" {
			one, _ := json.Marshal(block)
			rows = append(rows, string(one))
		}
	}
	if len(rows) != 1 || strings.Index(rows[0], `"Undo"`) > strings.Index(rows[0], `"Move to Todo"`) {
		t.Errorf("Undo and Move to Todo should be one row, in that order: %v", rows)
	}
}
