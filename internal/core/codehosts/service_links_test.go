package codehosts

import (
	"testing"
	"time"
)

// TestSourceTime checks that a time far ahead cannot freeze a subject, because older news never replaces newer.
func TestSourceTime(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for at, want := range map[time.Time]time.Time{
		now.Add(-time.Hour):                         now.Add(-time.Hour),
		now.Add(4 * time.Minute):                    now.Add(4 * time.Minute),
		now.Add(6 * time.Minute):                    now,
		time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC): now,
	} {
		if got := sourceTime(at, now); !got.Equal(want) {
			t.Errorf("%s: got %s, want %s", at, got, want)
		}
	}
}

// TestRepositorySecret checks that each repository of a host has its own webhook secret.
func TestRepositorySecret(t *testing.T) {
	host := []byte("host secret")
	one, two := RepositorySecret(host, 70), RepositorySecret(host, 71)
	if one == two || one == string(host) || len(one) != 64 || one != RepositorySecret(host, 70) || one == RepositorySecret([]byte("other"), 70) {
		t.Fatalf("secrets %q %q", one, two)
	}
}
