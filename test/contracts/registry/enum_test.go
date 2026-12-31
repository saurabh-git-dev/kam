// Package registry checks that the kinds every provider registers reach the enum lists of the API.
package registry

import (
	"slices"
	"testing"

	"kam/internal/core/base"
	"kam/internal/integrations/all"
)

func TestEnumValues(t *testing.T) {
	all.MustRegister()
	for tag, want := range map[string][]string{
		"a,b":                 {"a", "b"},
		"@codehost":           {"gitlab", "gitea", "forgejo", "github"},
		"@codehost-connected": {"gitlab", "gitea", "forgejo"},
		"@ai":                 {"anthropic", "openai", "gemini"},
		"@signin":             {"oidc", "google", "github"},
		"@importer":           {"linear", "jira", "github"},
	} {
		if got := base.EnumValues(tag); !slices.Equal(got, want) {
			t.Errorf("%s gives %v, want %v", tag, got, want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a list without a name passed")
		}
	}()
	base.EnumValues("@nothing")
}
