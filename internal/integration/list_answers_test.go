package integration

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

// listItems gives the items of a list answer, {"items": [...], "next": "..."} (ATL-225), for json.Unmarshal.
func listItems(body string) []byte {
	var page struct {
		Items json.RawMessage `json:"items"`
	}
	if json.Unmarshal([]byte(body), &page) != nil || page.Items == nil {
		return []byte(body)
	}
	return page.Items
}

// emptyList is a list answer with nothing in it.
const emptyList = `{"items":[],"next":""}`

// testListPages reads a list longer than one page by following next, and checks that a made-up cursor is refused
// as a problem (ATL-225).
func testListPages(t *testing.T, owner *browser, exec func(string, ...any)) {
	exec(`INSERT INTO instance_history(actor,action) SELECT 'test','page entry '||n FROM generate_series(1,450) n`)
	defer exec(`DELETE FROM instance_history WHERE action LIKE 'page entry %'`)
	seen := map[int64]bool{}
	pages, path := 0, "/api/settings/history"
	for {
		var page struct {
			Items []struct{ ID int64 }
			Next  string
		}
		if err := json.Unmarshal([]byte(owner.call(200, "GET", path, nil)), &page); err != nil {
			t.Fatal(err)
		}
		pages++
		for _, row := range page.Items {
			if seen[row.ID] {
				t.Fatalf("entry %d came twice", row.ID)
			}
			seen[row.ID] = true
		}
		if page.Next == "" {
			break
		}
		if len(page.Items) != 200 || pages > 10 {
			t.Fatalf("page %d has %d entries and a next page", pages, len(page.Items))
		}
		path = "/api/settings/history?cursor=" + url.QueryEscape(page.Next)
	}
	if pages < 3 || len(seen) < 450 {
		t.Fatalf("read %d entries in %d pages", len(seen), pages)
	}
	got := owner.call(400, "GET", "/api/settings/history?cursor=nonsense", nil)
	if !strings.Contains(got, `"code":"bad_request"`) {
		t.Fatal(got)
	}
}
