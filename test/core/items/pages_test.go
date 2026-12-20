package items

import (
	"strconv"
	"testing"

	"kam/test/harness"
)

// The Comments and Activities tabs read their own addresses a page at a time, newest first, and the item no longer
// carries either.
func TestHistoryPages(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	var b board
	people.Member.Get(t, project+"/board").Want(200).JSON(&b)
	var made struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, project+"/items", map[string]any{"title": "Pages", "stateId": b.States[0].ID}).Want(201).JSON(&made)
	item := project + "/items/" + made.ID
	for i := range 52 {
		people.Member.Post(t, item+"/comments", map[string]any{"body": "Thread " + strconv.Itoa(i)}).Want(201)
	}

	var page struct {
		Comments []comment `json:"comments"`
		Next     *int64    `json:"next"`
	}
	people.Viewer.Get(t, item+"/comments").Want(200).JSON(&page)
	if len(page.Comments) != 50 || page.Next == nil || *page.Comments[0].Body != "Thread 2" || *page.Comments[49].Body != "Thread 51" {
		t.Fatalf("the newest 50 threads, oldest first, and where the next page starts: %d, next %v", len(page.Comments), page.Next)
	}
	next := *page.Next
	page.Next = nil
	people.Viewer.Get(t, item+"/comments?before="+strconv.FormatInt(next, 10)).Want(200).JSON(&page)
	if len(page.Comments) != 2 || page.Next != nil || *page.Comments[1].Body != "Thread 1" {
		t.Fatalf("the last page: %+v, next %v", page.Comments, page.Next)
	}

	var log struct {
		Entries []logEntry `json:"activities"`
		Next    *int64     `json:"next"`
	}
	people.Viewer.Get(t, item+"/activities").Want(200).JSON(&log)
	if len(log.Entries) != 53 || log.Next != nil || log.Entries[0].Kind != "comment" || log.Entries[0].Comment == nil || log.Entries[0].To != nil || log.Entries[52].Kind != "created" {
		t.Fatalf("the log, newest first, naming comments without their text: %+v", log.Entries)
	}
	newest := log.Entries[0].ID
	people.Viewer.Get(t, item+"/activities?before="+strconv.FormatInt(newest, 10)).Want(200).JSON(&log)
	if len(log.Entries) != 52 || log.Entries[0].ID == newest {
		t.Fatalf("before an entry: %d entries", len(log.Entries))
	}
	people.Viewer.Get(t, item+"/comments?before=x").Want(400)
	people.Outsider.Get(t, item+"/activities").Want(404)

	var counts struct {
		Counts struct {
			Comments int `json:"comments"`
			Activity int `json:"activities"`
		} `json:"counts"`
		History any `json:"history"`
	}
	people.Viewer.Get(t, item).Want(200).JSON(&counts)
	if counts.Counts.Comments != 52 || counts.Counts.Activity != 53 || counts.History != nil {
		t.Fatalf("the item counts what its tabs read, and has no history: %+v", counts)
	}
}
