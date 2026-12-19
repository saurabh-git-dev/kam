package accounts

import (
	"testing"

	"kam/internal/core/access"
	shared "kam/internal/core/app/queries"
)

// Root has its own rule; the rule for everyone covers the other roles only (ATL-267).
func TestNeedsTwoStep(t *testing.T) {
	for _, c := range []struct {
		everyone, root bool
		wantRoot, want bool
	}{
		{false, false, false, false},
		{true, false, false, true},
		{false, true, true, false},
		{true, true, true, true},
	} {
		settings := shared.InstanceSettingsRow{TwoStepRequired: c.everyone, RootTwoStep: c.root}
		if got := needsTwoStep(settings, access.RootRole); got != c.wantRoot {
			t.Errorf("everyone=%v root=%v: Root needs it %v, want %v", c.everyone, c.root, got, c.wantRoot)
		}
		if got := needsTwoStep(settings, "member"); got != c.want {
			t.Errorf("everyone=%v root=%v: a member needs it %v, want %v", c.everyone, c.root, got, c.want)
		}
	}
}
