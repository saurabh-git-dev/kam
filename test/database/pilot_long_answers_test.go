package database

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"strings"
	"testing"
)

// testLongAnswers covers answers that reach the most tokens one reply may use.
func testLongAnswers(t *testing.T, s suggestionTest, reply func(...string), sent func() []string) {
	ask := func(t *testing.T, chat, body string) (said, logged string) {
		t.Helper()
		var lines bytes.Buffer
		log.SetOutput(&lines)
		defer log.SetOutput(os.Stderr)
		return s.call("member", "POST", chat+"/messages", body, 200), lines.String()
	}

	type saved struct {
		Messages []struct {
			Role, Ending string
			Parts        []struct{ Text string }
		}
	}
	// answer reads the chat again and expects one question and one answer of one text.
	answer := func(t *testing.T, chat, ending, text string) {
		t.Helper()
		var view saved
		if err := json.Unmarshal([]byte(s.call("member", "GET", chat, "", 200)), &view); err != nil {
			t.Fatal(err)
		}
		if len(view.Messages) != 2 || view.Messages[1].Ending != ending || len(view.Messages[1].Parts) != 1 || view.Messages[1].Parts[0].Text != text {
			t.Fatalf("want one answer %q that ended %q, got %+v", text, ending, view.Messages)
		}
	}
	cut := func(blocks ...block) string { return scripted("max_tokens", blocks...) }

	t.Run("it goes on in the middle of a sentence", func(t *testing.T) {
		chat, before := s.start("member", `{}`), len(sent())
		reply(cut(block{"thinking", "sig-long", ""}, block{"text", "The release ", ""}, block{"tool", "get_item", `{"ke`}),
			cut(block{"text", "waits on", ""}), scripted("end_turn", block{"thinking", "sig-more", ""}, block{"text", " two items.", ""}))
		said, logged := ask(t, chat, `{"text":"What is it waiting for?"}`)
		s.check(said, true, `{"text":"The release "}`, `{"text":" two items."}`, `{"end":true,"ending":"","message":""}`)
		s.check(said, false, "length limit")
		if n := strings.Count(logged, `stop reason "max_tokens"`); n != 2 {
			t.Fatalf("logged %d times: %s", n, logged)
		}
		answer(t, chat, "", "The release waits on two items.")
		second := sent()[before+1]
		s.check(second, true, `"signature":"sig-long"`, "The release ", "length limit", `"max_tokens":128000`)
		// A call that was cut off can't be sent back.
		s.check(second, false, "tool_use")
	})
	t.Run("it goes on twice at most, and a retry starts over", func(t *testing.T) {
		chat, before := s.start("member", `{}`), len(sent())
		reply(cut(block{"text", "One, ", ""}), cut(block{"text", "two, ", ""}), cut(block{"text", "three, ", ""}))
		said, _ := ask(t, chat, `{"text":"Count"}`)
		s.check(said, true, `"ending":"cut_off"`)
		if n := len(sent()) - before; n != 3 {
			t.Fatalf("asked the model %d times", n)
		}
		answer(t, chat, "cut_off", "One, two, three, ")
		reply(scripted("end_turn", block{"text", "One to ten.", ""}))
		ask(t, chat, `{"retry":true}`)
		answer(t, chat, "", "One to ten.")
		s.check(sent()[before+3], false, "One, ", "length limit")
	})
	t.Run("the person can continue it", func(t *testing.T) {
		chat := s.start("member", `{}`)
		reply(cut(block{"text", "One, ", ""}), cut(block{"text", "two, ", ""}), cut(block{"text", "three, ", ""}))
		ask(t, chat, `{"text":"Count"}`)
		s.call("member", "POST", chat+"/messages", `{"continue":true,"retry":true}`, 422)
		s.call("member", "POST", chat+"/messages", `{"continue":true,"text":"More"}`, 422)
		before := len(sent())
		reply(scripted("end_turn", block{"text", "four.", ""}))
		said, _ := ask(t, chat, `{"continue":true}`)
		s.check(said, true, `{"text":"four."}`, `"ending":""`)
		s.check(sent()[before], true, "three, ", "length limit")
		answer(t, chat, "", "One, two, three, four.")
		s.check(s.call("member", "POST", chat+"/messages", `{"continue":true}`, 409), true, "nothing to continue")
	})
	t.Run("it continues after a last part without text", func(t *testing.T) {
		chat := s.start("member", `{}`)
		thinking := cut(block{"thinking", "sig-lost", ""})
		reply(cut(block{"text", "One, ", ""}), thinking, thinking)
		ask(t, chat, `{"text":"Count"}`)
		answer(t, chat, "cut_off", "One, ")
		before := len(sent())
		reply(scripted("end_turn", block{"text", "two.", ""}))
		ask(t, chat, `{"continue":true}`)
		answer(t, chat, "", "One, two.")
		if n := strings.Count(sent()[before], "length limit"); n != 1 {
			t.Fatalf("asked to go on %d times", n)
		}
	})
	t.Run("a reply with nothing to keep is tried once more", func(t *testing.T) {
		chat, before := s.start("member", `{}`), len(sent())
		thinking, call := cut(block{"thinking", "sig-lost", ""}), cut(block{"tool", "get_item", `{"ke`})
		reply(thinking, scripted("end_turn", block{"text", "Short.", ""}))
		ask(t, chat, `{"text":"Think"}`)
		answer(t, chat, "", "Short.")
		s.check(sent()[before+1], false, "sig-lost", "length limit")

		chat, before = s.start("member", `{}`), len(sent())
		reply(call, thinking)
		said, _ := ask(t, chat, `{"text":"Think"}`)
		s.check(said, true, `"ending":"cut_off"`)
		if n := len(sent()) - before; n != 2 {
			t.Fatalf("asked the model %d times", n)
		}
	})

	t.Run("the person sees a summary of what it thinks", func(t *testing.T) {
		chat, before := s.start("member", `{}`), len(sent())
		reply(scripted("tool_use", block{"thinking", "sig-1", "Which item?"}, block{"thinking", "sig-2", "The first."}, block{"tool", "get_item", `{"key":"TST-1"}`}),
			cut(block{"thinking", "sig-3", "Enough."}, block{"text", "Two ", ""}), scripted("end_turn", block{"text", "items.", ""}))
		said, logged := ask(t, chat, `{"text":"What is it waiting for?"}`)
		s.check(said, true, `{"thinking":true}`+"\n"+`{"thought":"Which item?"}`+"\n"+`{"thought":"\n\n"}`+"\n"+`{"thought":"The first."}`+"\n"+`{"thinking":false}`)
		s.check(said, false, "sig-")
		s.check(logged, false, "Which item?", "Enough.")
		s.check(sent()[before], true, `"display":"summarized"`)
		// The thinking goes back as it came. In the middle of a sentence no summary is asked for.
		s.check(sent()[before+2], true, `"signature":"sig-1"`, `"thinking":"Which item?"`)
		s.check(sent()[before+2], false, `"display"`)
		view := s.call("member", "GET", chat, "", 200)
		s.check(view, true, `{"thought":"Which item?\n\nThe first."}`, `{"thought":"Enough."},{"text":"Two items."}`)
		s.check(view, false, "sig-")
	})
	t.Run("a declined answer keeps no summary", func(t *testing.T) {
		chat := s.start("member", `{}`)
		reply(scripted("refusal", block{"thinking", "sig-no", "Something private"}, block{"text", "No", ""}))
		_, logged := ask(t, chat, `{"text":"Try this"}`)
		s.check(logged, false, "Something private")
		s.check(s.call("member", "GET", chat, "", 200), false, "Something private")
	})
	t.Run("text for a page has no summary", func(t *testing.T) {
		chat, before := s.start("member", `{}`), len(sent())
		reply(scripted("end_turn", block{"thinking", "sig-page", ""}, block{"text", "A page.", ""}))
		said, _ := ask(t, chat, `{"text":"Write it","writing":{"title":"Plan"}}`)
		s.check(said, true, `{"text":"A page."}`)
		s.check(said, false, `"thought"`)
		s.check(sent()[before], false, `"display"`)
	})

	t.Run("why it ended early is logged, without its text", func(t *testing.T) {
		chat := s.start("member", `{}`)
		reply(scripted("refusal", block{"text", "Private words", ""}))
		_, logged := ask(t, chat, `{"text":"Try this"}`)
		s.check(logged, true, `(normal, declined)`, `stop reason "refusal"`, "claude-opus-5-5", "1000 input and 100 output tokens")
		s.check(logged, false, "Private words", "Try this")

		reply(strings.Split(scripted("end_turn", block{"text", "Private words", ""}), "event: message_delta")[0])
		_, logged = ask(t, chat, `{"retry":true}`)
		s.check(logged, true, `(chat, connection failed)`, `stop reason ""`)
		s.check(logged, false, "Private words")
	})
}
