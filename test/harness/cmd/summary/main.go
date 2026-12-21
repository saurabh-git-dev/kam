//go:build e2e

// Command summary reads go test -json and says what failed, suite by suite, with the output of each failed test.
// Passing tests stay quiet. It exits 1 when anything failed.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"kam/test/harness"
)

type event struct {
	Action  string
	Package string
	Test    string
	Output  string
	Elapsed float64
}

func main() {
	started := time.Now()
	output := map[string][]string{} // package/test → lines
	var failed []string
	passed, skipped := 0, 0
	suites := map[string]string{} // package → pass, fail or skip
	pending := map[string]string{}
	spent := &costs{all: map[string][]harness.Cost{}}
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	for scanner.Scan() {
		var e event
		if json.Unmarshal(scanner.Bytes(), &e) != nil {
			fmt.Println(scanner.Text())
			continue
		}
		key := strings.TrimPrefix(e.Package, "kam/test/") + " " + e.Test
		switch e.Action {
		case "output":
			// go test -json cuts long lines into pieces; put them together first.
			pending[key] += e.Output
			if !strings.HasSuffix(e.Output, "\n") {
				continue
			}
			line := pending[key]
			delete(pending, key)
			if strings.Contains(line, harness.SpeedPrefix) {
				spent.read(line)
				continue
			}
			output[key] = append(output[key], line)
		case "pass", "fail", "skip":
			if e.Test == "" {
				suites[e.Package] = e.Action
				if e.Action == "fail" {
					failed = append(failed, key)
				}
				continue
			}
			switch e.Action {
			case "pass":
				passed++
			case "skip":
				skipped++
			case "fail":
				// A parent fails with its subtests; the deepest failure says the most, so keep every one.
				failed = append(failed, key)
			}
		}
	}
	sort.Strings(failed)
	for _, key := range failed {
		lines := output[key]
		if len(lines) == 0 {
			continue
		}
		fmt.Printf("\n─── FAIL %s\n", strings.TrimSpace(key))
		for _, line := range lines {
			if strings.HasPrefix(strings.TrimSpace(line), "=== ") || strings.HasPrefix(strings.TrimSpace(line), "--- ") {
				continue
			}
			fmt.Print(line)
		}
	}
	var names []string
	for name := range suites {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Println()
	bad := 0
	for _, name := range names {
		mark := map[string]string{"pass": "ok  ", "fail": "FAIL", "skip": "skip"}[suites[name]]
		if suites[name] == "fail" {
			bad++
		}
		fmt.Printf("%s %s\n", mark, strings.TrimPrefix(name, "kam/"))
	}
	worse := spent.speed()
	for _, one := range worse {
		fmt.Printf("\n─── MORE QUERIES THAN THE BASELINE (by over 20%%): %s", one)
	}
	if len(worse) > 0 {
		fmt.Println("\nSay why in the change, or fix it. E2E_BASELINE=write saves a new baseline.")
	}
	fmt.Printf("\n%d suites, %d failed; %d tests passed, %d skipped, %d failed; %s\n", len(names), bad, passed, skipped,
		len(failed)-bad, time.Since(started).Round(time.Second))
	if bad > 0 || len(failed) > 0 || len(worse) > 0 {
		os.Exit(1)
	}
}
