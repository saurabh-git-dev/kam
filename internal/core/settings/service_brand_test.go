package settings

import "testing"

func TestBrandColorProblem(t *testing.T) {
	for color, usable := range map[string]bool{"": true, "#2563eb": true, "#16a34a": false, "#fde047": false, "#000000": false, "#7c3aed": true, "blue": false, "#12345": false} {
		if got := BrandColorProblem(color) == ""; got != usable {
			t.Errorf("%q usable = %v, want %v (%s)", color, got, usable, BrandColorProblem(color))
		}
	}
}
