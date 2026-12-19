package oauth

import "testing"

func TestDescribed(t *testing.T) {
	for in, want := range map[string]string{
		"The app’s ID or secret is not right.": "The app's ID or secret is not right.",
		"“Quoted” – and so on…":                "'Quoted' - and so on...",
		`a\b` + "\n" + "é":                     "ab",
		"plain":                                "plain",
	} {
		if got := Described(in); got != want {
			t.Errorf("Described(%q) = %q, want %q", in, got, want)
		}
	}
}
