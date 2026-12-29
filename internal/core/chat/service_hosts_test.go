package chat

import (
	"testing"

	"kam/internal/contracts/host"
)

func TestHostsHandOnlyTheirService(t *testing.T) {
	is := map[string]func(any) bool{
		host.UsesPeople:    func(v any) bool { _, ok := v.(host.People); return ok },
		host.UsesItems:     func(v any) bool { _, ok := v.(host.Items); return ok },
		host.UsesEdits:     func(v any) bool { _, ok := v.(host.Edits); return ok },
		host.UsesFiles:     func(v any) bool { _, ok := v.(host.Files); return ok },
		host.UsesReminders: func(v any) bool { _, ok := v.(host.Reminders); return ok },
		host.UsesBrand:     func(v any) bool { _, ok := v.(host.Brand); return ok },
	}
	hosts := (Service{}).Hosts()
	if len(hosts) != len(is) {
		t.Fatalf("%d host services, not %d", len(hosts), len(is))
	}
	for name, service := range hosts {
		handed := service("kind")
		for other, check := range is {
			if check(handed) != (other == name) {
				t.Errorf("%s answers %s: %v", name, other, check(handed))
			}
		}
	}
}
