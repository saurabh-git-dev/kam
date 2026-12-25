package assistant

import (
	"strings"
	"testing"
)

func TestWebContextNamesTheModelsTools(t *testing.T) {
	both := "You may search the web with web_search and read pages with web_fetch, on any website."
	for name, test := range map[string]struct {
		web  Web
		want string
	}{
		"off says nothing":           {Web{}, ""},
		"both tools":                 {Web{On: true, Tools: []string{"web_search", "web_fetch"}}, both},
		"tools not known means both": {Web{On: true}, both},
		"search only":                {Web{On: true, Tools: []string{"web_search"}}, "You may search the web with web_search, on any website."},
		"some sites":                 {Web{On: true, Sites: []string{"a.org", "b.org"}, Tools: []string{"web_search"}}, "You may search the web with web_search, on these websites only: a.org, b.org."},
	} {
		got := test.web.Context()
		if test.want == "" && got != "" || !strings.HasPrefix(got, test.want) {
			t.Errorf("%s: got %q", name, got)
		}
	}
}
