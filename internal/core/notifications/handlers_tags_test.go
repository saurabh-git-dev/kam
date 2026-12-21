package notifications

import (
	"reflect"
	"strings"
	"testing"
)

func TestEventTags(t *testing.T) {
	want := strings.Join(Events, ",")
	for _, one := range []struct {
		of    reflect.Type
		field string
	}{{reflect.TypeFor[Rule](), "Events"}, {reflect.TypeFor[NotificationPreferencesAnswer](), "Events"}} {
		if field, _ := one.of.FieldByName(one.field); field.Tag.Get("enum") != want {
			t.Errorf("%s.%s: enum tag %q", one.of.Name(), one.field, field.Tag.Get("enum"))
		}
	}
}

func TestSnoozeTag(t *testing.T) {
	field, _ := reflect.TypeFor[SnoozeNotificationsInput]().FieldByName("Until")
	if got, want := field.Tag.Get("enum"), strings.Join(Snoozes, ","); got != want {
		t.Fatalf("enum tag %q, want %q", got, want)
	}
}
