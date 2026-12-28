package slack

import (
	"encoding/json"
	"strings"
	"testing"

	"kam/internal/platform/support"
)

func TestSlackMarkdown(t *testing.T) {
	// shape writes rich text in a short form, such as [bold:word] and {bullet0 one | two}.
	var shape func(elements []support.H) string
	shape = func(elements []support.H) string {
		var out strings.Builder
		for _, element := range elements {
			inner, _ := element["elements"].([]support.H)
			switch kind := strings.TrimPrefix(element["type"].(string), "rich_text_"); kind {
			case "text", "link":
				text := element["text"].(string)
				style, _ := element["style"].(support.H)
				for _, name := range []string{"bold", "italic", "strike", "code"} {
					if style[name] == true {
						text = "[" + name + ":" + text + "]"
					}
				}
				if kind == "link" {
					text = "<" + element["url"].(string) + "|" + text + ">"
				}
				out.WriteString(text)
			case "list":
				encoded, _ := json.Marshal(element["indent"])
				out.WriteString("{" + element["style"].(string) + string(encoded))
				for _, item := range inner {
					out.WriteString(" | " + shape([]support.H{item}))
				}
				out.WriteString("}")
			case "section":
				out.WriteString(shape(inner))
			default:
				out.WriteString("{" + kind + " " + shape(inner) + "}")
			}
		}
		return out.String()
	}
	for input, want := range map[string]string{
		"a **b** _c_ ~~d~~ `e*f*` *g*":          "a [bold:b] [italic:c] [strike:d] [code:e*f*] [italic:g]",
		"**bold _both_**":                       "[bold:bold ][italic:[bold:both]]",
		"snake_case_name 2 * 3 * 4 ** x":        "snake_case_name 2 * 3 * 4 ** x",
		"[a](https://x.test/b_(c)) and more":    "<https://x.test/b_(c)|a> and more",
		"(see https://x.test/a_b_c).":           "(see <https://x.test/a_b_c|https://x.test/a_b_c>).",
		"[a](javascript:alert(1)) <!channel>":   "[a](javascript:alert(1)) <!channel>",
		"## Title\nText\n\nMore":                "[bold:Title]\nText\n\nMore",
		"Intro\n- one\n  - two\n- [x] three":    "Intro{bullet0 | one}{bullet1 | two}{bullet0 | ☑ three}",
		"1. a\n2. b\n   more\n\nEnd":            "{ordered0 | a | b\nmore}\nEnd",
		"> q **r**\n> s\n```go\na **b**\n```\n": "{quote q [bold:r]\ns}{preformatted a **b**}",
		"**a b\nc** d **e\nf\ng**":              "[bold:a b]\n[bold:c] d [bold:e]\n[bold:f]\n[bold:g]",
		"- **a\n  b** c\n- **d\n- e**":          "{bullet0 | [bold:a]\n[bold:b] c | **d | e**}",
		"> **a\n> b** c":                        "{quote [bold:a]\n[bold:b] c}",
		"**a\n\nb** and 2 ** 3\nc**":            "**a\n\nb** and 2 ** 3\nc**",
		"```\n**a\nb**\n```":                    "{preformatted **a\nb**}",
		"***":                                   "",
		"Who:\n| Name | Role | Since |\n|---|:-:|--:|\n| Alex | **Lead** | 2024 |\n| `a|b` | x\\|y | |\nEnd": "Who:{bullet0 | [bold:Alex] · Role: [bold:Lead] · Since: 2024 | [code:a|b] · Role: x|y}\nEnd",
		"| A | B |\n|---|---|\n| one | two |":                    "{bullet0 | [bold:one] · two}",
		"```\n| a | b |\n|---|---|\n```\na | b":                  "{preformatted | a | b |\n|---|---|}\na | b",
		"1 \\* 2 \\_x\\_ C:\\dir":                                "1 * 2 _x_ C:\\dir",
		"![plan](https://x.test/a.png)":                          "<https://x.test/a.png|plan>",
		"See [Guide](wiki:0ec12e4f-8138-4c9f-84fc-26a60f8488ae)": "See [bold:Guide]",
		"## **Steps** now":                                       "[bold:Steps][bold: now]",
		"*é* ключ_слово_":                                        "[italic:é] ключ_слово_",
		"** ` [ _ ~~ https://":                                   "** ` [ _ ~~ https://",
	} {
		if got := shape(Markdown(input)); got != want {
			t.Errorf("%q\n got  %q\n want %q", input, got, want)
		}
	}
	if got := shape(Quoted("## A\n- b\n- [ ] c\n> d", 100)); got != "[bold:A]\n• b\n☐ c\nd" {
		t.Errorf("got quote %q", got)
	}

	if got := shape(Quoted("| A | B |\n|--|--|\n| one | two |", 100)); got != "• [bold:one] · two" {
		t.Errorf("got quoted table %q", got)
	}
	if got := Preview("| A | B |\n|--|--|\n| one | two |", 100); got != "one · two" {
		t.Errorf("got table preview %q", got)
	}

	if title := "**Fix** the `save_all` call"; Title(title) != "Fix the save_all call" || shape(Heading("ATL-1", title)["elements"].([]support.H)) != "[bold:ATL-1 · ][bold:Fix][bold: the ][code:[bold:save_all]][bold: call]" {
		t.Errorf("got title %q", Title(title))
	}
	if heading := Heading("ATL-1", "Plain_title with 2 * 3"); heading["type"] != "header" {
		t.Errorf("a plain title should keep Slack's header, got %v", heading)
	}

	page := "---\ntitle: \"Find PCs\"\ntags: [a]\n---\n\n## Context\n\nThe **launchers** use `SR_TEST`.\n- one"
	if got := Preview(page, 300); got != "The launchers use SR_TEST. one" {
		t.Errorf("got preview %q", got)
	}
	if got := Preview("Ask [@Nora *N* Shah](person:0ec12e4f-8138-4c9f-84fc-26a60f8488ae) today", 300); got != "Ask @Nora *N* Shah today" {
		t.Fatalf("got mention %q", got)
	}
	if got := Preview("See [#ATL-4](item:0ec12e4f-8138-4c9f-84fc-26a60f8488ae)", 300); got != "See #ATL-4" {
		t.Fatalf("got reference %q", got)
	}
	if got := Preview("Look ![a *b*.png](file:0ec12e4f-8138-4c9f-84fc-26a60f8488ae) here", 300); got != "Look 📎 a *b*.png here" {
		t.Fatalf("got file %q", got)
	}
	if got := Preview("**Bold over\ntwo lines** and `2**3`", 300); got != "Bold over two lines and 2**3" {
		t.Errorf("got preview %q", got)
	}
	if got := Preview("## Only a title", 300); got != "Only a title" {
		t.Errorf("got preview %q", got)
	}
	if got := Preview("---\nNot a header", 300); got != "Not a header" {
		t.Errorf("got preview %q", got)
	}
	encoded, _ := json.Marshal(Description(page))
	if text := string(encoded); strings.Contains(text, "tags") || !strings.Contains(text, "page header is only shown in kam") {
		t.Errorf("got description %s", text)
	}
	encoded, _ = json.Marshal(Description("---\ntitle: x\n---"))
	if !strings.Contains(string(encoded), "title: x") {
		t.Errorf("a description with only a header must still show it: %s", encoded)
	}
	encoded, _ = json.Marshal(Description(strings.Repeat("Some **bold** words\n", 400)))
	if text := string(encoded); strings.Contains(text, "**") || !strings.Contains(text, "Full description in kam") {
		t.Errorf("got long description %s", text)
	}
}

func TestSlackCommentTable(t *testing.T) {
	const comment = "Look:\n\n| Name | **Role** | |\n|---|---|---|\n| Alex | `lead` | [Docs](https://x.test) | extra |\n| | | |\n| Nora |\n\nBye\n| A | B |\n|--|--|\n| 1 | 2 |"
	table := true
	blocks := CommentBlocks(comment, 320, &table)
	var kinds []string
	for _, block := range blocks {
		kinds = append(kinds, block["type"].(string))
	}
	if table || strings.Join(kinds, " ") != "rich_text data_table rich_text" {
		t.Fatalf("got %v", kinds)
	}
	rows := blocks[1]["rows"].([][]support.H)
	if len(rows) != 3 || len(rows[0]) != 3 || rows[0][1]["text"] != "Role" || rows[0][2]["text"] != "—" || rows[2][1]["text"] != "—" || rows[1][1]["type"] != "rich_text" {
		t.Fatalf("got rows %v", rows)
	}
	// A message holds one table, so the next one is a list, and so is everything after Slack refused a table.
	if after, _ := json.Marshal(blocks[2]); !strings.Contains(string(after), "• ") || strings.Contains(string(after), "|") {
		t.Fatalf("got %s", after)
	}
	if again := CommentBlocks(comment, 320, &table); len(again) != 1 {
		t.Fatalf("got %v", again)
	}
	table = true
	cut := CommentBlocks("| A | B |\n|--|--|\n| one | two |\n| three | "+strings.Repeat("x", CommentRead), 320, &table)
	if rows := cut[0]["rows"].([][]support.H); len(rows) != 2 {
		t.Fatalf("a row that was cut should be left out, got %d", len(rows))
	}
}

func FuzzSlackMarkdown(f *testing.F) {
	for _, seed := range []string{"**a _b_**", "- a\n  - b\n c", "`` ` ``", "|a|\n|-|\n||", "a|`b\n-|-\n\\|`|", "---\na: b\n---", "_é_", "[a](https://b)", "\t1) x\n```"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		Preview(text, 50)
		// Slack refuses a whole message for one empty text.
		var check func([]support.H)
		check = func(elements []support.H) {
			for _, element := range elements {
				if inner, ok := element["elements"].([]support.H); ok {
					if len(inner) == 0 {
						t.Fatalf("%q: empty %v", text, element["type"])
					}
					check(inner)
				} else if element["text"] == "" {
					t.Fatalf("%q: empty text", text)
				}
			}
		}
		check(Markdown(text))
		check(Quoted(text, 50))
		table := true
		check(CommentBlocks(text, 50, &table))
		check(Description(text))
	})
}

// An answer keeps the form Pilot wrote: a table as Slack's own while it fits, else a list, a checklist with boxes,
// headings in bold and lists within lists.
func TestAnswerBlocks(t *testing.T) {
	kinds := func(blocks []support.H) string {
		var out []string
		for _, block := range blocks {
			out = append(out, block["type"].(string))
		}
		return strings.Join(out, " ")
	}
	table := func(columns, rows int) string {
		line := func(cell string) string { return "|" + strings.Repeat(" "+cell+" |", columns) + "\n" }
		return line("Name") + line("---") + strings.Repeat(line("x"), rows)
	}
	if got := kinds(AnswerBlocks("Two items:\n\n" + table(3, 2) + "\nThat is all.")); got != "rich_text data_table rich_text" {
		t.Errorf("a table that fits: %s", got)
	}
	for name, text := range map[string]string{"wide": table(slackTableColumns+1, 2), "long": table(2, slackTableRows+1)} {
		blocks := AnswerBlocks(text)
		encoded, _ := json.Marshal(blocks)
		if kinds(blocks) != "rich_text" || !strings.Contains(string(encoded), "rich_text_list") || strings.Contains(string(encoded), "|") {
			t.Errorf("a %s table is not a list: %s", name, encoded)
		}
	}
	encoded, _ := json.Marshal(AnswerBlocks("## Next steps\n\n- [ ] Ship it\n- [x] Test it\n\n- Safari\n  - On iOS"))
	for _, want := range []string{`"style":{"bold":true},"text":"Next steps"`, `"text":"☐ Ship it"`, `"text":"☑ Test it"`, `"indent":1`} {
		if !strings.Contains(string(encoded), want) {
			t.Errorf("misses %s: %s", want, encoded)
		}
	}
}
