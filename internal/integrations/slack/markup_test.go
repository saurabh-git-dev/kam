package slack

import "testing"

func TestPlainText(t *testing.T) {
	for input, want := range map[string]string{
		"<@UPILOT> mark ATL-42 as done":                     "mark ATL-42 as done",
		"ATL-42 is ready <@UPILOT>":                         "ATL-42 is ready",
		"<@UPILOT|pilot>: ask <@U123> &amp; <@U456|sam>":    "ask @U123 & @U456",
		"see <https://example.test/a|the log> in <#C1|ops>": "see https://example.test/a in #ops",
		"*Two* *bold* words, _one_ snake_case_name":         "Two bold words, one snake_case_name",
		"<!here> <mailto:a@example.test|a@example.test>":    "@here a@example.test",
	} {
		if got := plainText(input, "UPILOT"); got != want {
			t.Errorf("plainText(%q) = %q, want %q", input, got, want)
		}
	}
}
