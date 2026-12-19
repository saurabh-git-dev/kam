package imports

import (
	"encoding/json"
	"testing"
)

// adfDoc wraps block nodes in a document.
func adfDoc(blocks string) json.RawMessage {
	return json.RawMessage(`{"type":"doc","version":1,"content":[` + blocks + `]}`)
}

// adfPara wraps inline nodes in a paragraph.
func adfPara(inline string) string {
	return `{"type":"paragraph","content":[` + inline + `]}`
}

func adfT(text string) string {
	b, _ := json.Marshal(text)
	return `{"type":"text","text":` + string(b) + `}`
}

func adfTM(text, marks string) string {
	b, _ := json.Marshal(text)
	return `{"type":"text","text":` + string(b) + `,"marks":[` + marks + `]}`
}

func TestADFToMarkdown(t *testing.T) {
	cases := []struct {
		name string
		in   json.RawMessage
		want string
	}{
		{"nil", nil, ""},
		{"null", json.RawMessage(`null`), ""},
		{"empty doc", adfDoc(``), ""},
		{"plain string", json.RawMessage(`"already text"`), "already text"},
		{"paragraphs", adfDoc(adfPara(adfT("one")) + "," + adfPara(adfT("two"))), "one\n\ntwo"},
		{"strong", adfDoc(adfPara(adfT("a ") + "," + adfTM("bold", `{"type":"strong"}`))), "a **bold**"},
		{"em", adfDoc(adfPara(adfTM("soft", `{"type":"em"}`))), "_soft_"},
		{"code", adfDoc(adfPara(adfTM("go test *", `{"type":"code"}`))), "`go test *`"},
		{"code with backtick", adfDoc(adfPara(adfTM("a`b", `{"type":"code"}`))), "``a`b``"},
		{"strike", adfDoc(adfPara(adfTM("gone", `{"type":"strike"}`))), "~~gone~~"},
		{"link", adfDoc(adfPara(adfTM("site", `{"type":"link","attrs":{"href":"https://example.com"}}`))), "[site](https://example.com)"},
		{"bold link", adfDoc(adfPara(adfTM("site", `{"type":"strong"},{"type":"link","attrs":{"href":"https://example.com/a b"}}`))),
			"[**site**](<https://example.com/a b>)"},
		{"space kept outside marks", adfDoc(adfPara(adfT("a") + "," + adfTM(" b ", `{"type":"strong"}`) + "," + adfT("c"))), "a **b** c"},
		{"same marks merged", adfDoc(adfPara(adfTM("a", `{"type":"strong"}`) + "," + adfTM("b", `{"type":"strong"}`))), "**ab**"},
		{"heading", adfDoc(`{"type":"heading","attrs":{"level":2},"content":[` + adfT("Plan") + `]}`), "## Plan"},
		{"heading level clamped", adfDoc(`{"type":"heading","attrs":{"level":9},"content":[` + adfT("Deep") + `]}`), "###### Deep"},
		{"bullet list nested", adfDoc(`{"type":"bulletList","content":[
			{"type":"listItem","content":[` + adfPara(adfT("a")) + `,{"type":"bulletList","content":[
				{"type":"listItem","content":[` + adfPara(adfT("a1")) + `]}]}]},
			{"type":"listItem","content":[` + adfPara(adfT("b")) + `]}]}`),
			"- a\n  - a1\n- b"},
		{"ordered list", adfDoc(`{"type":"orderedList","attrs":{"order":3},"content":[
			{"type":"listItem","content":[` + adfPara(adfT("three")) + `]},
			{"type":"listItem","content":[` + adfPara(adfT("four")) + `,{"type":"orderedList","content":[
				{"type":"listItem","content":[` + adfPara(adfT("inner")) + `]}]}]}]}`),
			"3. three\n4. four\n   1. inner"},
		{"code block", adfDoc(`{"type":"codeBlock","attrs":{"language":"go"},"content":[` + adfT("x := *p\nreturn x") + `]}`),
			"```go\nx := *p\nreturn x\n```"},
		{"code block without language", adfDoc(`{"type":"codeBlock","content":[` + adfT("plain") + `]}`), "```\nplain\n```"},
		{"blockquote", adfDoc(`{"type":"blockquote","content":[` + adfPara(adfT("said")) + `,` + adfPara(adfT("more")) + `]}`),
			"> said\n>\n> more"},
		{"panel", adfDoc(`{"type":"panel","attrs":{"panelType":"info"},"content":[` + adfPara(adfT("note")) + `]}`), "> note"},
		{"rule", adfDoc(adfPara(adfT("a")) + `,{"type":"rule"},` + adfPara(adfT("b"))), "a\n\n---\n\nb"},
		{"hard break", adfDoc(adfPara(adfT("a") + `,{"type":"hardBreak"},` + adfT("b"))), "a\\\nb"},
		{"mention", adfDoc(adfPara(`{"type":"mention","attrs":{"id":"x","text":"@Jane Doe"}},` + adfT(" ok"))), "@Jane Doe ok"},
		{"mention without at", adfDoc(adfPara(`{"type":"mention","attrs":{"id":"x","text":"Sam"}}`)), "@Sam"},
		{"emoji text", adfDoc(adfPara(`{"type":"emoji","attrs":{"shortName":":smile:","text":"😄"}}`)), "😄"},
		{"emoji short name", adfDoc(adfPara(`{"type":"emoji","attrs":{"shortName":":party:"}}`)), ":party:"},
		{"inline card", adfDoc(adfPara(`{"type":"inlineCard","attrs":{"url":"https://example.com/x"}}`)),
			"[https://example.com/x](https://example.com/x)"},
		{"block card", adfDoc(`{"type":"blockCard","attrs":{"url":"https://example.com/y"}}`), "[https://example.com/y](https://example.com/y)"},
		{"status", adfDoc(adfPara(adfT("state: ") + `,{"type":"status","attrs":{"text":"IN REVIEW","color":"blue"}}`)), "state: IN REVIEW"},
		{"date", adfDoc(adfPara(adfT("due ") + `,{"type":"date","attrs":{"timestamp":"1709251200000"}}`)), "due 2024-03-01"},
		{"media", adfDoc(adfPara(adfT("see")) + `,{"type":"mediaSingle","content":[{"type":"media","attrs":{"id":"m","type":"file"}}]}`),
			"see\n\n[attachment]"},
		{"media group", adfDoc(`{"type":"mediaGroup","content":[{"type":"media","attrs":{}},{"type":"media","attrs":{}}]}`),
			"[attachment] [attachment]"},
		{"table", adfDoc(`{"type":"table","content":[
			{"type":"tableRow","content":[
				{"type":"tableHeader","content":[` + adfPara(adfT("Name")) + `]},
				{"type":"tableHeader","content":[` + adfPara(adfT("Note")) + `]}]},
			{"type":"tableRow","content":[
				{"type":"tableCell","content":[` + adfPara(adfT("a")) + `]},
				{"type":"tableCell","content":[` + adfPara(adfT("x | y")) + `,` + adfPara(adfT("z")) + `]}]}]}`),
			"| Name | Note |\n| --- | --- |\n| a | x \\| y z |"},
		{"table without header", adfDoc(`{"type":"table","content":[
			{"type":"tableRow","content":[
				{"type":"tableCell","content":[` + adfPara(adfT("a")) + `]},
				{"type":"tableCell","content":[` + adfPara(adfT("b")) + `]}]}]}`),
			"|  |  |\n| --- | --- |\n| a | b |"},
		{"unknown block keeps text", adfDoc(`{"type":"bodiedExtension","content":[` + adfPara(adfT("inside")) + `]}`), "inside"},
		{"unknown inline keeps text", adfDoc(adfPara(`{"type":"inlineThing","attrs":{"text":"shown"}}`)), "shown"},
		{"expand", adfDoc(`{"type":"expand","attrs":{"title":"More"},"content":[` + adfPara(adfT("hidden")) + `]}`), "**More**\n\nhidden"},
		{"escapes formatting", adfDoc(adfPara(adfT("2 * 3 and [x](y) and `z`"))), "2 \\* 3 and \\[x\\](y) and \\`z\\`"},
		{"keeps snake_case", adfDoc(adfPara(adfT("use user_id or _private_"))), "use user_id or \\_private\\_"},
		{"escapes line start", adfDoc(adfPara(adfT("# not a heading"))), "\\# not a heading"},
		{"escapes list start", adfDoc(adfPara(adfT("1. not a list"))), "1\\. not a list"},
		{"escapes dash start", adfDoc(adfPara(adfT("- not a list"))), "\\- not a list"},
		{"leaves dash inside", adfDoc(adfPara(adfT("a - b # c > d"))), "a - b # c > d"},
		{"escapes html", adfDoc(adfPara(adfT("a <div> b < c"))), "a \\<div> b < c"},
		{"escapes after hard break", adfDoc(adfPara(adfT("a") + `,{"type":"hardBreak"},` + adfT("> b"))), "a\\\n\\> b"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := adfToMarkdown(c.in); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}
