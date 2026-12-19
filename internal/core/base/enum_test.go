package base

import (
	"slices"
	"testing"

	"kam/internal/integrations/all"
)

func TestEnumValues(t *testing.T) {
	all.MustRegister()
	for tag, want := range map[string][]string{
		"a,b":              {"a", "b"},
		"@codehost":        {"gitlab", "gitea", "forgejo"},
		"github,@codehost": {"github", "gitlab", "gitea", "forgejo"},
		"@codehost-family": {"gitlab", "gitea", "forgejo"},
		"@inference":       {"claude", "openai", "openrouter"},
		"@signin":          {"oidc", "google", "github"},
	} {
		if got := EnumValues(tag); !slices.Equal(got, want) {
			t.Errorf("%s gives %v, want %v", tag, got, want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a list without a name passed")
		}
	}()
	EnumValues("@nothing")
}
