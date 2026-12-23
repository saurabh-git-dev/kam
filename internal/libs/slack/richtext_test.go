package slack

import (
	"encoding/json"
	"strings"
	"testing"
)

func readRich(t *testing.T, value any) RichText {
	t.Helper()
	encoded, ok := value.(string)
	if !ok {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		encoded = string(raw)
	}
	var read RichText
	if err := json.Unmarshal([]byte(encoded), &read); err != nil {
		t.Fatal(err)
	}
	return read
}

func TestRichTextMarkdown(t *testing.T) {
	section := func(runs string) string { return `{"type":"rich_text_section","elements":[` + runs + `]}` }
	text := func(text, style string) string {
		encoded, _ := json.Marshal(text)
		if style != "" {
			style = `,"style":{"` + strings.ReplaceAll(style, " ", `":true,"`) + `":true}`
		}
		return `{"type":"text","text":` + string(encoded) + style + `}`
	}
	list := func(kind string, indent, offset string, items ...string) string {
		for i, item := range items {
			items[i] = section(item)
		}
		return `{"type":"rich_text_list","style":"` + kind + `","indent":` + indent + `,"offset":` + offset + `,"elements":[` + strings.Join(items, ",") + `]}`
	}
	for _, test := range []struct{ name, blocks, want string }{
		{"mention", section(text("Ask ", "") + `,{"type":"user","user_id":"U123"},` + text(" today", "")), "Ask <U123> today"},
		{"marks", section(text("a ", "") + "," + text("b", "bold") + "," + text(" ", "") + "," + text("c", "italic") + "," + text(" ", "") + "," + text("d", "strike") + "," + text(" ", "") + "," + text("e_f", "code")), "a **b** _c_ ~~d~~ `e_f`"},
		{"marks over a space", section(text("bold words ", "bold") + "," + text("then plain", "")), "**bold words** then plain"},
		{"marks over lines", section(text("one\ntwo", "bold")), "**one**\n**two**"},
		{"marks in marks", section(text("bold ", "bold") + "," + text("both", "bold italic")), "**bold _both_**"},
		{"italic in a word", section(text("un", "") + "," + text("believ", "italic") + "," + text("able", "")), "un*believ*able"},
		{"typed marks", section(text("5 * 3 a*b*c snake_case_name 100% [x](https://x.test) `q`", "")), "5 * 3 a\\*b\\*c snake_case_name 100% \\[x](https://x.test) \\`q\\`"},
		{"a lone sign", section(text("~5 minutes, C:\\dir, $5", "")), "~5 minutes, C:\\dir, $5"},
		{"links", section(`{"type":"link","url":"https://x.test/a_b"},` + text(" ", "") + `,{"type":"link","url":"https://x.test/b_(c)","text":"the [docs]"},` + text(" ", "") + `,{"type":"link","url":"slack://x","text":"app"}`), "https://x.test/a_b [the (docs)](https://x.test/b_%28c%29) app"},
		{"emoji and others", section(`{"type":"emoji","name":"tada","unicode":"1f389"},{"type":"emoji","name":"ours"},{"type":"broadcast","range":"here"},{"type":"channel","channel_id":"C1"}`), "🎉:ours:@herea channel"},
		{"item key", section(text("See #ATL-12", "")), "See #ATL-12"},
		{"lists", section(text("Intro\n", "")) + "," + list("bullet", "0", "0", text("one", "")) + "," + list("ordered", "1", "0", text("a", ""), text("b\nmore", "")) + "," + list("bullet", "0", "0", text("☑ two", "")) + "," + section(text("End", "")),
			"Intro\n\n- one\n  1. a\n  2. b\n     more\n- [x] two\n\nEnd"},
		{"ordered goes on", list("ordered", "0", "2", text("c", "")), "3. c"},
		{"quote", `{"type":"rich_text_quote","elements":[` + text("a\nb", "") + `]},` + section(text("c", "")), "> a\n> b\n\nc"},
		{"code block", `{"type":"rich_text_preformatted","elements":[` + text("a **b**\n```\n", "") + `]}`, "````\na **b**\n```\n````"},
		{"code with a tick", section(text("a`b`", "code")), "`` a`b` ``"},
		{"empty", section(text(" \n", "")), ""},
	} {
		read := readRich(t, `{"type":"rich_text","elements":[`+test.blocks+`]}`)
		if got := read.Markdown(func(member string) string { return "<" + member + ">" }); got != test.want {
			t.Errorf("%s:\n got  %q\n want %q", test.name, got, test.want)
		}
	}
}

func TestRichValue(t *testing.T) {
	member := func(member string) string { return "@" + member }
	for _, text := range []string{
		"Plain text\n\nin two paragraphs",
		"**bold** _italic_ ~~gone~~ `code`",
		"**bold _both_** and [docs](https://x.test/a)",
		"Ask @U123 about https://x.test/a_b now",
		"Steps\n\n1. one\n2. two\n   - deep\n   - deeper\n3. three\n\nEnd",
		"- [ ] open\n- [x] done",
		"> quoted\n> words\n\nafter",
		"```\nif a {\n\tb @U123\n}\n```\n\nafter `@U123`",
		"5\\*3\\*2 and snake_case",
	} {
		value := RichValue(text)
		got := readRich(t, value).Markdown(member)
		if strings.ReplaceAll(got, "\n\n", "\n") != strings.ReplaceAll(text, "\n\n", "\n") {
			t.Errorf("came back changed:\n got  %q\n want %q", got, text)
		}
	}
	if members := readRich(t, RichValue("**@U123** and `@U456`")).Members(); len(members) != 1 || members[0] != "U123" {
		t.Errorf("got members %v", members)
	}
	if RichValue(" \n") != nil {
		t.Error("no text has no value")
	}
}

func FuzzRichText(f *testing.F) {
	for _, seed := range []string{"**a _b_**", "- a\n  - b\n c", "`` ` ``", "a\\", "@U123_*b*", "> a\n- b", "~~a~~b", "\x80*a"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if value := RichValue(text); value != nil {
			readRich(t, value).Markdown(func(member string) string { return member })
		}
		run := RichText{Type: "text", Text: text, Style: richStyle{Italic: true}}
		RichText{Elements: []RichText{{Type: "rich_text_section", Elements: []RichText{run, {Type: "text", Text: text}, run}}}}.Markdown(nil)
	})
}
