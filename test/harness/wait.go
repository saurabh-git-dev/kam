//go:build e2e

package harness

import (
	"testing"
	"time"
)

// Eventually asks again until check holds, for what kam does in the background within seconds, such as telling people
// of a change in their inbox. It gives up after 20 seconds; the test then goes on, and its own checks fail.
func Eventually(t *testing.T, check func() bool) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); !check() && time.Now().Before(deadline); {
		time.Sleep(250 * time.Millisecond)
	}
}
