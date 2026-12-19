//go:build e2e

// Package speed finds N+1 queries: each list is read with one entry and then with twenty, and the number of database
// queries for the read must not grow with the list. Routes that do grow are listed in growing below until P1g fixes
// them, one route per commit.
package speed

import (
	"fmt"
	"strconv"
	"testing"

	"kam/test/harness"
)

// growing are the reads known to make more queries for longer lists, with what the count was at 1 and at 20.
var growing = map[string]string{}

const many = 20

func TestGrowth(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	project := "/api/v1/projects/" + harness.Project

	var board struct {
		States []struct {
			ID string `json:"id"`
		} `json:"states"`
	}
	people.Member.Get(t, project+"/board").Want(200).JSON(&board)
	state := board.States[0].ID
	var labels []string
	for i := range 3 {
		var made struct {
			ID string `json:"id"`
		}
		people.Admin.Post(t, project+"/labels", map[string]any{"name": "Label " + strconv.Itoa(i), "color": "#336699"}).Want(201).JSON(&made)
		labels = append(labels, made.ID)
	}
	var me struct {
		ID string `json:"id"`
	}
	people.Member.Get(t, "/api/me").Want(200).JSON(&me)
	addItem := func(t *testing.T, i int) string {
		var made struct {
			ID string `json:"id"`
		}
		people.Member.Post(t, project+"/items", map[string]any{"title": fmt.Sprintf("Item %d", i), "stateId": state,
			"labelIds": labels, "assigneeIds": []string{me.ID}}).Want(201).JSON(&made)
		return made.ID
	}

	// grows reads a list after one entry and after many, and fails if the second read makes more queries.
	grows := func(t *testing.T, name string, read func() *harness.Response, add func(i int)) {
		t.Helper()
		add(0)
		small := read().Want(200).Queries()
		for i := 1; i < many; i++ {
			add(i)
		}
		big := read().Want(200).Queries()
		if big <= small {
			t.Logf("%s: %d queries for 1 and for %d", name, small, many)
			return
		}
		finding := fmt.Sprintf("%s makes %d queries for 1 entry and %d for %d: N+1", name, small, big, many)
		if why, ok := growing[name]; ok {
			t.Logf("known (%s): %s", why, finding)
			return
		}
		t.Error(finding)
	}

	t.Run("the board", func(t *testing.T) {
		grows(t, "GET /api/v1/projects/{key}/board", func() *harness.Response { return people.Member.Get(t, project+"/board") },
			func(i int) { addItem(t, i) })
	})

	t.Run("an item with its comments", func(t *testing.T) {
		item := project + "/items/" + addItem(t, 100)
		grows(t, "GET /api/v1/projects/{key}/items/{item}", func() *harness.Response { return people.Member.Get(t, item) },
			func(i int) {
				people.Member.Post(t, item+"/comments", map[string]any{"body": fmt.Sprintf("Comment %d", i)}).Want(201)
			})
	})

	t.Run("the projects", func(t *testing.T) {
		grows(t, "GET /api/v1/projects", func() *harness.Response { return people.Admin.Get(t, "/api/v1/projects") },
			func(i int) {
				key := "SP" + string(rune('A'+i/26)) + string(rune('A'+i%26))
				people.Admin.Post(t, "/api/v1/projects", map[string]any{"key": key, "name": "Speed " + key}).Want(201)
			})
	})

	t.Run("search", func(t *testing.T) {
		grows(t, "GET /api/v1/search", func() *harness.Response { return people.Member.Get(t, "/api/v1/search?q=Findme") },
			func(i int) {
				people.Member.Post(t, project+"/items", map[string]any{"title": fmt.Sprintf("Findme %d", i), "stateId": state}).Want(201)
			})
	})

	t.Run("the wiki", func(t *testing.T) {
		grows(t, "GET /api/v1/wiki", func() *harness.Response { return people.Member.Get(t, "/api/v1/wiki") },
			func(i int) {
				people.Member.Post(t, "/api/v1/wiki", map[string]any{"title": fmt.Sprintf("Page %d", i), "body": "Text"}).Want(201)
			})
	})
}
