package accounts

import "testing"

func TestKnownZone(t *testing.T) {
	known := []string{"America/Argentina/Buenos_Aires", "Asia/Kolkata", "Asia/Shanghai", "Asia/Tokyo", "Europe/Berlin", "Europe/Kyiv"}
	for asked, want := range map[string]string{
		"":                     "",
		"Europe/Berlin":        "Europe/Berlin",
		"Asia/Calcutta":        "Asia/Kolkata",
		"Europe/Kiev":          "Europe/Kyiv",
		"America/Buenos_Aires": "America/Argentina/Buenos_Aires",
		// Not in the list of old names, but keeps the same time as one in its region.
		"Asia/Chongqing": "Asia/Shanghai",
		"Mars/Olympus":   "",
		"America/Lima":   "",
	} {
		if got := knownZone(asked, known); got != want {
			t.Errorf("%s: got %q, want %q", asked, got, want)
		}
	}
}
