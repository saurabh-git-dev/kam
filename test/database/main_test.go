package database

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"testing"

	"kam/internal/core"
	"kam/internal/core/spec"
)

// TestMain checks every answer these tests get against what its route declares: a field that is not
// described, one that is missing, a wrong type or format, or a status the route does not declare fails the run.
func TestMain(m *testing.M) {
	flag.Parse()
	if names := testsToSplit(); names != nil {
		os.Exit(runSplit(names))
	}
	if os.Getenv(oneTestVariable) != "" {
		go endWithParent()
	}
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
		if folder := os.Getenv(oneTestVariable); folder == "" {
			listUnanswered(spec.Answered())
		} else if err := writeAnswered(folder, spec.Answered()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			code = 1
		}
	}
	os.Exit(code)
}

func runSplit(names []string) int {
	folder, err := os.MkdirTemp("", "kam-database-tests-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(folder)
	code := 0
	if !runEach(names, folder, os.Stdout) {
		code = 1
	}
	if os.Getenv("KAM_UNANSWERED") != "" {
		answered, err := readAnswered(folder)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		listUnanswered(answered)
	}
	if code == 0 {
		fmt.Println("PASS")
	}
	return code
}

// listUnanswered shows the declared routes that no test calls.
func listUnanswered(answered map[string]bool) {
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
