package registry

import (
	"testing"

	"kam/internal/contracts/notify"
	"kam/internal/core/notifications/channels"
	"kam/internal/integrations/all"
)

// Every notification channel declares capabilities that fit what it does, so core never asks one for what it can't.
func TestChannelCapabilities(t *testing.T) {
	all.MustRegister()
	channels.Register()
	for _, one := range notify.Channels.All() {
		if problem := one.Impl.Problem(); problem != "" {
			t.Errorf("%s: %s", one.Kind, problem)
		}
	}
	broken := notify.Channel{Can: []notify.Capability{notify.OnlyMe}}
	if broken.Problem() == "" {
		t.Error("only_me without a place passed")
	}
}
