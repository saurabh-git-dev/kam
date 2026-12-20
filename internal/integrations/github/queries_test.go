package github

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	// tableUse finds a name after a word that takes a table. A name followed by ( is a function, such as unnest.
	tableUse = regexp.MustCompile(`(?i)\b(?:from|join|into|update|using)\s+([a-z_][a-z0-9_]*)\b\s*(\()?`)
	// cteName finds the names that a query gives its own parts: WITH name AS ( or , name AS (.
	cteName = regexp.MustCompile(`(?i)(?:\bwith|,)\s*([a-z_][a-z0-9_]*)\s+as\s*\(`)
	// locking is FOR UPDATE [OF a] and DO UPDATE SET, which name no table.
	locking = regexp.MustCompile(`(?i)\bfor\s+update(\s+of\s+[a-z_]+)?|\bdo\s+update`)
)

// The provider's store reads and writes only GitHub's own tables. What it links to items is core's, and it asks core
// for that through Plug.
func TestQueriesUseOwnTables(t *testing.T) {
	files, err := filepath.Glob("queries/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatal("no queries", err)
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for query := range strings.SplitSeq(string(text), "-- name: ") {
			var lines []string
			for line := range strings.SplitSeq(query, "\n") {
				if !strings.HasPrefix(strings.TrimSpace(line), "--") {
					lines = append(lines, line)
				}
			}
			body := locking.ReplaceAllString(strings.Join(lines, "\n"), "")
			own := map[string]bool{}
			for _, match := range cteName.FindAllStringSubmatch(body, -1) {
				own[strings.ToLower(match[1])] = true
			}
			for _, match := range tableUse.FindAllStringSubmatch(body, -1) {
				name := strings.ToLower(match[1])
				if match[2] != "" || own[name] {
					continue
				}
				// code_host_objects holds the issues and pull requests of every host, and is core's.
				if !strings.HasPrefix(name, "github_") || name == "code_host_objects" {
					t.Errorf("%s: %q uses the table %s", file, strings.SplitN(query, "\n", 2)[0], name)
				}
			}
		}
	}
}
