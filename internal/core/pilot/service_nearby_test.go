package pilot

import (
	"slices"
	"testing"
)

// The places near a key are the key and then each shorter path of it.
func TestNearPlaces(t *testing.T) {
	for key, want := range map[string][]string{"C1/T1": {"C1/T1", "C1"}, "D1": {"D1"}, "": nil, "a/b/c": {"a/b/c", "a/b", "a"}} {
		if got := nearPlaces(key); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", key, got, want)
		}
	}
}
