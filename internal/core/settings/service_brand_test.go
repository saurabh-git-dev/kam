package settings

import "testing"

func TestBrandColorProblem(t *testing.T) {
	for color, usable := range map[string]bool{"": true, "#2563eb": true, "#16a34a": true, "#fde047": true, "#000000": true, "#FFFFFF": true, "blue": false, "#12345": false, "#1234567": false, "2563eb": false} {
		if got := BrandColorProblem(color) == ""; got != usable {
			t.Errorf("%q usable = %v, want %v (%s)", color, got, usable, BrandColorProblem(color))
		}
	}
}
