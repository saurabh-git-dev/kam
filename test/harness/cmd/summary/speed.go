//go:build e2e

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"kam/test/harness"
)

type route struct {
	Requests      int     `json:"requests"`
	QueriesMedian int64   `json:"queriesMedian"`
	QueriesMost   int64   `json:"queriesMost"`
	MedianMs      float64 `json:"medianMs"`
	SlowestMs     float64 `json:"slowestMs"`
}

type costs struct{ all map[string][]harness.Cost }

func (c *costs) read(line string) {
	_, data, ok := strings.Cut(line, harness.SpeedPrefix)
	if !ok {
		return
	}
	var list []harness.Cost
	if json.Unmarshal([]byte(strings.TrimSpace(data)), &list) != nil {
		return
	}
	for _, one := range list {
		c.all[one.Route] = append(c.all[one.Route], one)
	}
}

func median[T int64 | time.Duration](values []T) T {
	slices.Sort(values)
	return values[len(values)/2]
}

func (c *costs) routes() map[string]route {
	out := map[string]route{}
	for name, list := range c.all {
		var queries []int64
		var times []time.Duration
		for _, one := range list {
			// Refusals stop early and say little about the route's cost.
			if one.Status >= 400 {
				continue
			}
			queries = append(queries, one.Queries)
			times = append(times, one.Total)
		}
		if len(queries) == 0 {
			continue
		}
		ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
		out[name] = route{Requests: len(queries), QueriesMedian: median(queries), QueriesMost: slices.Max(queries), MedianMs: ms(median(times)), SlowestMs: ms(slices.Max(times))}
	}
	return out
}

func baselinePath() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "baseline.json")
}

// speed prints the costliest routes, then compares with test/baseline.json, or writes it with E2E_BASELINE=write.
// It gives the routes that now make more queries than the baseline allows, or why the baseline could not be read or
// written.
func (c *costs) speed() []string {
	routes := c.routes()
	if len(routes) == 0 {
		return nil
	}
	names := make([]string, 0, len(routes))
	for name := range routes {
		names = append(names, name)
	}
	top := func(title string, less func(a, b route) bool) {
		sort.SliceStable(names, func(i, j int) bool { return less(routes[names[i]], routes[names[j]]) })
		fmt.Printf("\n%s\n", title)
		for _, name := range names[:min(10, len(names))] {
			r := routes[name]
			fmt.Printf("  %3d queries (median %3d)  %7.1f ms (median %6.1f)  %4d×  %s\n", r.QueriesMost, r.QueriesMedian, r.SlowestMs, r.MedianMs, r.Requests, name)
		}
	}
	top("Most queries per request:", func(a, b route) bool { return a.QueriesMost > b.QueriesMost })
	top("Slowest requests:", func(a, b route) bool { return a.SlowestMs > b.SlowestMs })

	path := baselinePath()
	if os.Getenv("E2E_BASELINE") == "write" {
		data, _ := json.MarshalIndent(routes, "", "  ")
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			return []string{fmt.Sprintf("test/baseline.json could not be written: %v", err)}
		}
		fmt.Printf("\nWrote the baseline of %d routes to test/baseline.json\n", len(routes))
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{fmt.Sprintf("test/baseline.json could not be read: %v", err)}
	}
	var before map[string]route
	if err := json.Unmarshal(data, &before); err != nil {
		return []string{fmt.Sprintf("test/baseline.json is not readable: %v", err)}
	}
	// Query counts don't vary between runs, so a rise is real. Times do, so they are only shown.
	var worse, slower []string
	sort.Strings(names)
	for _, name := range names {
		now, was := routes[name], before[name]
		if was.Requests == 0 {
			continue
		}
		if limit := max(was.QueriesMost+1, was.QueriesMost*6/5); now.QueriesMost > limit {
			worse = append(worse, fmt.Sprintf("%s makes up to %d queries, over 20%% more than the baseline %d", name, now.QueriesMost, was.QueriesMost))
		}
		if now.MedianMs > was.MedianMs*1.2 && now.MedianMs-was.MedianMs > 5 {
			slower = append(slower, fmt.Sprintf("  %s: median %.1f ms, the baseline %.1f ms", name, now.MedianMs, was.MedianMs))
		}
	}
	if len(slower) > 0 {
		fmt.Printf("\nSlower than the baseline by over 20%% (times vary between machines; look before trusting them):\n%s\n", strings.Join(slower, "\n"))
	}
	return worse
}
