package mcp

import (
	"slices"
	"testing"

	"kam/internal/core/accounts/oauth"
	"kam/internal/core/pilot/assistant"
)

// A tool whose permission nobody can tick would never show, and a permission without a tool would promise too much.
func TestEveryToolHasAPermission(t *testing.T) {
	used := map[string]bool{}
	for _, one := range assistant.Lookups {
		used[assistant.LookupRight(one)] = true
	}
	for _, one := range assistant.AgentChanges {
		used[one.Right] = true
	}
	for right := range used {
		if !slices.Contains(oauth.MCPRights, right) {
			t.Errorf("%s cannot be allowed", right)
		}
	}
	if len(used) != len(oauth.MCPRights) {
		t.Errorf("tools use %v, people can allow %v", used, oauth.MCPRights)
	}
}
