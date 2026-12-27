package accounts

import (
	"strings"
	"testing"
	"time"
)

func TestNotices(t *testing.T) {
	at := time.Date(2026, 12, 27, 15, 4, 0, 0, time.FixedZone("Berlin", 3600))
	for name, one := range map[string]struct {
		text func() (string, string)
		want []string
	}{
		"password": {func() (string, string) {
			l := passwordChangedLetter("Acme", "https://acme.test", "Sam", "Chrome on Windows", at)
			_, text, _ := l.Render()
			return l.Subject, text
		}, []string{"Your Acme password was changed", "Changed\nPassword\nChrome on Windows · 27 Dec 2026, 14:04 UTC", "https://acme.test/settings/security"}},
		"passkey added": {func() (string, string) {
			l := stepAddedLetter("Acme", "https://acme.test", "Sam", StepPasskey, "Laptop", "", at)
			_, text, _ := l.Render()
			return l.Subject, text
		}, []string{"A second step was added to your Acme account", "Added\nPasskey\nLaptop · 27 Dec 2026, 14:04 UTC"}},
		"last one removed": {func() (string, string) {
			l := stepRemovedLetter("Acme", "https://acme.test", "Sam", StepApp, "", "Firefox on Linux", true, at)
			_, text, _ := l.Render()
			return l.Subject, text
		}, []string{"A second step was removed from your Acme account", "two-step sign-in is now off", "Removed\nAuthenticator app\nFirefox on Linux"}},
		"reset": {func() (string, string) {
			l := TwoStepResetLetter("Acme", "https://acme.test", "Sam", at)
			_, text, _ := l.Render()
			return l.Subject, text
		}, []string{"Your second step on Acme was turned off", "Removed\nAll second steps and recovery codes\n27 Dec 2026, 14:04 UTC", "Sign in: https://acme.test\n"}},
	} {
		subject, text := one.text()
		if !strings.HasPrefix(text, "Security notice\n") || !strings.Contains(text, "If this was not you") && name != "reset" {
			t.Errorf("%s is not marked as a security notice: %s", name, text)
		}
		for _, want := range one.want {
			if !strings.Contains(subject+"\n"+text, want) {
				t.Errorf("%s misses %q: %s", name, want, text)
			}
		}
	}
}
