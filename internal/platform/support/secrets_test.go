package support

import (
	"testing"
)

func TestScrubSecrets(t *testing.T) {
	for value, want := range map[string]string{
		"Rotate ghp_abcdefghijklmnopqrstuvwxyz0123": "Rotate [secret removed]",
		"Use postgres://kam:hunter2@db/kam":   "Use postgres://[secret removed]@db/kam",
		"Set password=correcthorse now":             "Set password=[secret removed] now",
		"Fix token refresh for ATL-4":               "Fix token refresh for ATL-4",
		// Markdown around it stays whole.
		"Had `password=hunter2hunter2` in it": "Had `password=[secret removed]` in it",
	} {
		if got := ScrubSecrets(value); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
