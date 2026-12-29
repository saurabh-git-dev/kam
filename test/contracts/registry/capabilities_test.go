package registry

import (
	"testing"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/notifications/channels"
	"kam/internal/integrations/all"
)

// Every notification channel declares capabilities that fit what it does, so core never asks one for what it can't.
func TestChannelCapabilities(t *testing.T) {
	all.MustRegister()
	channels.Register()
	for _, one := range notification.Channels.All() {
		if problem := one.Impl.Problem(); problem != "" {
			t.Errorf("%s: %s", one.Kind, problem)
		}
	}
	broken := notification.Channel{Can: []notification.Capability{notification.OnlyMe}}
	if broken.Problem() == "" {
		t.Error("only_me without a place passed")
	}
}
