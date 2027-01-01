package slack

import (
	"encoding/json"
	"testing"
)

// Slack's markup becomes Markdown mark by mark, and what Slack shows as typed stays as typed.
func TestMarkdownOfMarkup(t *testing.T) {
	mention := func(member string) string { return "@" + map[string]string{"U111": "Meera Nair"}[member] }
	for name, test := range map[string][2]string{
		"bold":                 {"*first* run", "**first** run"},
		"italic":               {"an _important_ step", "an _important_ step"},
		"strike":               {"~old~ new", "~~old~~ new"},
		"two in a row":         {"*Two* *bold* words", "**Two** **bold** words"},
		"one in another":       {"*bold _both_*", "**bold _both_**"},
		"a labelled link":      {"see <https://example.test/a_b|the log>", "see [the log](https://example.test/a_b)"},
		"a bare link":          {"see <https://example.test/a_b>", "see https://example.test/a_b"},
		"a link in bold":       {"*<https://example.test|docs>*", "**[docs](https://example.test)**"},
		"a mail address":       {"<mailto:a@example.test|a@example.test>", "[a@example.test](mailto:a@example.test)"},
		"a quote":              {"before\n&gt; check the *log*\n&gt; twice\nafter", "before\n> check the **log**\n> twice\n\nafter"},
		"a quote to the end":   {"&gt;&gt;&gt; one\ntwo", "> one\n> two"},
		"a code span":          {"run `migrate *up* &lt;now&gt;` then", "run `migrate *up* <now>` then"},
		"a code block":         {"Steps:```a *b*\n&lt;c&gt;```done", "Steps:\n```\na *b*\n<c>\n```\ndone"},
		"a mention":            {"<@U111> and <@U111|meera>: hi", "@Meera Nair and @Meera Nair: hi"},
		"a channel":            {"in <#C1|ops_room> or <#C2>", "in #ops\\_room or a channel"},
		"special mentions":     {"<!here> <!channel> <!subteam^S1|@devs>", "@here @channel @devs"},
		"emoji":                {"done :+1::skin-tone-3: :partyparrot: at 10:30:00", "done 👍 :partyparrot: at 10:30:00"},
		"entities":             {"a &amp; b &lt; c", "a & b < c"},
		"paragraphs":           {"one\n\ntwo", "one\n\ntwo"},
		"typed stars":          {"5 * 3 and a*b*c", "5 * 3 and a\\*b\\*c"},
		"typed underscores":    {"snake_case_name and x_y_", "snake_case_name and x_y\\_"},
		"typed Markdown bold":  {"**not bold** here", "*\\*not bold\\*\\* here"},
		"typed Markdown link":  {"[x](https://x.test) and [WIP]", "\\[x](https://x.test) and [WIP]"},
		"a typed backtick":     {"it`s", "it\\`s"},
		"typed list and title": {"- one\n1. two\n# three\n---", "\\- one\n1\\. two\n\\# three\n\\---"},
		"a spaced star":        {"* not bold *", "\\* not bold *"},
		"typed dollars":        {"$5 or $6, ~5 minutes, C:\\dir", "\\$5 or \\$6, ~5 minutes, C:\\dir"},
		"empty":                {" \n", ""},
	} {
		if got := markdownOfMarkup(test[0], mention); got != test[1] {
			t.Errorf("%s: markdownOfMarkup(%q)\n got %q\nwant %q", name, test[0], got, test[1])
		}
	}
}

// A message somebody typed is read from its rich text; one with any other block, and one without blocks, from its
// markup. A mention is a name, never a person of kam.
func TestMessageMarkdown(t *testing.T) {
	answerSlack(t, users)
	reader := workspaceReader{team: "T1", bot: "BKAM", token: "xoxb-test"}
	rich := func(runs string) string {
		return `{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[` + runs + `]}]}`
	}
	for name, test := range map[string][2]string{
		"rich text": {`{"text":"*Deploy*: ask <@U111> in <#C1|ops>","blocks":[` + rich(`{"type":"text","text":"Deploy","style":{"bold":true}},{"type":"text","text":": ask "},{"type":"user","user_id":"U111"},{"type":"text","text":" in "},{"type":"channel","channel_id":"C1"},{"type":"text","text":" *as typed*"}`) + `]}`,
			"**Deploy**: ask @Meera Nair in #ops \\*as typed\\*"},
		"rich text in parts": {`{"text":"x","blocks":[` + rich(`{"type":"text","text":"one"}`) + "," + rich(`{"type":"link","url":"https://example.test","text":"two"}`) + `]}`,
			"one\n\n[two](https://example.test)"},
		"another block": {`{"text":"*Build* passed","blocks":[` + rich(`{"type":"text","text":"ignored"}`) + `,{"type":"section","text":{"type":"mrkdwn","text":"*Build* passed"}}]}`,
			"**Build** passed"},
		"no blocks":       {`{"text":"_old_ message"}`, "_old_ message"},
		"empty rich text": {`{"text":"*kept*","blocks":[` + rich(``) + `]}`, "**kept**"},
	} {
		var m slackMessage
		if err := json.Unmarshal([]byte(test[0]), &m); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := reader.markdown(t.Context(), m); got != test[1] {
			t.Errorf("%s:\n got %q\nwant %q", name, got, test[1])
		}
	}
}
