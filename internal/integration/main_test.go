package integration

import (
	"fmt"
	"os"
	"sort"
	"testing"

	"kam/internal/core"
	"kam/internal/core/spec"
)

// TestMain checks every answer these tests get against what its route declares (ATL-225): a field that is not
// described, one that is missing, a wrong type or format, or a status the route does not declare fails the run.
func TestMain(m *testing.M) {
	spec.Checking = true
	code := m.Run()
	if mismatches := spec.Mismatches(); len(mismatches) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d answers do not fit their declaration (internal/core):\n", len(mismatches))
		for _, one := range mismatches {
			fmt.Fprintln(os.Stderr, "  "+one)
		}
		code = 1
	}
	if os.Getenv("KAM_UNANSWERED") != "" {
		answered := spec.Answered()
		var never []string
		for _, route := range core.Describe().Routes {
			if route.Declared && !answered[route.Method+" "+route.Path] {
				never = append(never, route.Method+" "+route.Path)
			}
		}
		sort.Strings(never)
		fmt.Fprintf(os.Stderr, "\n%d declared routes no test calls:\n", len(never))
		for _, one := range never {
			fmt.Fprintln(os.Stderr, "  "+one)
		}
	}
	os.Exit(code)
}
