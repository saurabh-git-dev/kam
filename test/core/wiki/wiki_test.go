//go:build e2e

// Package wiki tests the wiki: pages are written, read, edited with their history, nested, moved, searched, deleted and
// restored, and each of these only by those whose role allows it (wiki.read, wiki.write, wiki.manage). A private page
// is seen by its owner alone, in lists and in search too.
package wiki

import (
	"slices"
	"testing"

	"kam/test/harness"
)

type page struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Revision int32  `json:"revision"`
	Private  bool   `json:"private"`
}

type index struct {
	Pages []struct {
		ID       string  `json:"id"`
		ParentID *string `json:"parentId"`
		Title    string  `json:"title"`
		Private  bool    `json:"private"`
	} `json:"pages"`
	Deleted []struct {
		ID string `json:"id"`
	} `json:"deleted"`
	CanEdit   bool `json:"canEdit"`
	CanManage bool `json:"canManage"`
}

func create(t *testing.T, c *harness.Client, body map[string]any) string {
	t.Helper()
	var made struct {
		ID string `json:"id"`
	}
	c.Post(t, "/api/v1/wiki", body).Want(201).JSON(&made)
	return made.ID
}

func read(t *testing.T, c *harness.Client) index {
	t.Helper()
	var i index
	c.Get(t, "/api/v1/wiki").Want(200).JSON(&i)
	return i
}

func ids(i index) []string {
	var out []string
	for _, one := range i.Pages {
		out = append(out, one.ID)
	}
	return out
}

func found(t *testing.T, c *harness.Client, words string) []string {
	t.Helper()
	var answer struct {
		Pages []struct {
			ID string `json:"id"`
		} `json:"pages"`
	}
	c.Get(t, "/api/v1/search?q="+words).Want(200).JSON(&answer)
	var out []string
	for _, one := range answer.Pages {
		out = append(out, one.ID)
	}
	return out
}

func TestWiki(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	readers := []*harness.Client{people.Member, people.Viewer, people.Outsider, people.Admin}

	t.Run("without a session the wiki answers 401", func(t *testing.T) {
		anyone := env.NewClient("anyone")
		anyone.Get(t, "/api/v1/wiki").Want(401)
		anyone.Post(t, "/api/v1/wiki", map[string]any{"title": "Nope"}).Want(401)
	})

	guide := create(t, people.Member, map[string]any{"title": "Onboarding guide", "body": "Read the zebracorn handbook first."})
	path := "/api/v1/wiki/" + guide

	t.Run("a shared page is open to everyone who can read the wiki, in a project or not", func(t *testing.T) {
		// The wiki belongs to the workspace, not to a project: the outsider reads it too.
		for _, c := range readers {
			var got page
			c.Get(t, path).Want(200).JSON(&got)
			if got.Title != "Onboarding guide" || got.Revision != 1 || got.Private {
				t.Errorf("%s reads %+v", c.Name, got)
			}
			if !slices.Contains(ids(read(t, c)), guide) {
				t.Errorf("%s doesn't see the page in the list", c.Name)
			}
		}
	})

	t.Run("a page needs a title", func(t *testing.T) {
		problem := people.Member.Post(t, "/api/v1/wiki", map[string]any{"title": "  "}).Want(422).Map()
		if errors, _ := problem["errors"].([]any); len(errors) == 0 {
			t.Errorf("no field errors: %v", problem)
		}
	})

	t.Run("a viewer reads the wiki but may not write it", func(t *testing.T) {
		// The Viewer role has wiki.read only.
		if i := read(t, people.Viewer); i.CanEdit || i.CanManage {
			t.Errorf("the viewer is told they can edit (%v) or manage (%v)", i.CanEdit, i.CanManage)
		}
		people.Viewer.Post(t, "/api/v1/wiki", map[string]any{"title": "Viewer's page"}).Want(403)
		people.Viewer.Post(t, path, map[string]any{"title": "Changed by a viewer", "revision": 1}).Want(403)
		people.Viewer.Post(t, path+"/delete", nil).Want(404)
		people.Viewer.Post(t, path+"/move", map[string]any{"private": true}).Want(403, 404)
		var got page
		people.Viewer.Get(t, path).Want(200).JSON(&got)
		if got.Title != "Onboarding guide" {
			t.Errorf("the viewer changed the page: %+v", got)
		}
	})

	t.Run("an edit saves a new revision, and one based on an old revision is refused", func(t *testing.T) {
		people.Member.Post(t, path, map[string]any{"title": "Onboarding", "body": "Read the zebracorn handbook, then ask.", "revision": 1}).Want(200)
		// Someone who still has revision 1 open would overwrite that edit.
		people.Outsider.Post(t, path, map[string]any{"title": "Stale", "revision": 1}).Want(409)
		var got page
		people.Viewer.Get(t, path).Want(200).JSON(&got)
		if got.Title != "Onboarding" || got.Revision != 2 {
			t.Errorf("after the edit the page is %+v", got)
		}
	})

	t.Run("readers see the history and each earlier text", func(t *testing.T) {
		var versions struct {
			Items []struct {
				Revision int32  `json:"revision"`
				Title    string `json:"title"`
			} `json:"items"`
		}
		people.Viewer.Get(t, path+"/versions").Want(200).JSON(&versions)
		var revisions []int32
		for _, one := range versions.Items {
			revisions = append(revisions, one.Revision)
		}
		if !slices.Equal(revisions, []int32{2, 1}) {
			t.Errorf("revisions %v, want [2 1]", revisions)
		}
		var first page
		people.Viewer.Get(t, path+"/versions/1").Want(200).JSON(&first)
		if first.Title != "Onboarding guide" || first.Body != "Read the zebracorn handbook first." {
			t.Errorf("revision 1 is %+v", first)
		}
		people.Viewer.Get(t, path+"/versions/9").Want(404)
	})

	child := create(t, people.Member, map[string]any{"title": "Laptop setup", "parentId": guide})

	t.Run("a page nests under another, and the parent can't be deleted while it has pages under it", func(t *testing.T) {
		i := read(t, people.Viewer)
		for _, one := range i.Pages {
			if one.ID == child && (one.ParentID == nil || *one.ParentID != guide) {
				t.Errorf("the child's parent is %v, want %s", one.ParentID, guide)
			}
		}
		people.Member.Post(t, path+"/delete", nil).Want(409)
	})

	t.Run("a page can't be moved under itself", func(t *testing.T) {
		people.Member.Post(t, path+"/move", map[string]any{"parentId": child}).Want(409)
	})

	t.Run("a writer moves a page to the top", func(t *testing.T) {
		people.Member.Post(t, "/api/v1/wiki/"+child+"/move", map[string]any{}).Want(204)
		for _, one := range read(t, people.Viewer).Pages {
			if one.ID == child && one.ParentID != nil {
				t.Errorf("the moved page is still under %s", *one.ParentID)
			}
		}
	})

	t.Run("search finds shared pages for every reader", func(t *testing.T) {
		for _, c := range readers {
			if got := found(t, c, "zebracorn"); !slices.Contains(got, guide) {
				t.Errorf("%s doesn't find the shared page: %v", c.Name, got)
			}
		}
	})

	secret := create(t, people.Member, map[string]any{"title": "Salary notes", "body": "Quokkaberry raise plan.", "private": true})
	secretPath := "/api/v1/wiki/" + secret

	t.Run("a private page is seen by its owner alone: not opened, listed, searched or in history", func(t *testing.T) {
		var got page
		people.Member.Get(t, secretPath).Want(200).JSON(&got)
		if !got.Private {
			t.Errorf("the page isn't private: %+v", got)
		}
		if !slices.Contains(found(t, people.Member, "quokkaberry"), secret) {
			t.Errorf("the owner doesn't find their private page")
		}
		if !slices.Contains(found(t, people.Member, "slary"), secret) {
			t.Errorf("the owner doesn't find their private page by a misspelled title")
		}
		if slices.Contains(found(t, people.Member, "slary+-quokkaberry"), secret) {
			t.Errorf("a word left out with a minus still finds the page")
		}
		// Admin manages the wiki and still may not read someone's private page.
		for _, c := range []*harness.Client{people.Viewer, people.Outsider, people.Admin} {
			c.Get(t, secretPath).Want(404)
			c.Get(t, secretPath+"/versions").Want(404)
			c.Get(t, secretPath+"/versions/1").Want(404)
			if slices.Contains(ids(read(t, c)), secret) {
				t.Errorf("%s sees the private page in the list", c.Name)
			}
			if got := found(t, c, "quokkaberry"); slices.Contains(got, secret) {
				t.Errorf("%s finds the private page in search", c.Name)
			}
			if got := found(t, c, "Salary"); slices.Contains(got, secret) {
				t.Errorf("%s finds the private page by its title", c.Name)
			}
			if got := found(t, c, "slary"); slices.Contains(got, secret) {
				t.Errorf("%s finds the private page by a misspelled title", c.Name)
			}
		}
	})

	t.Run("others can't change, move or delete a private page", func(t *testing.T) {
		people.Outsider.Post(t, secretPath, map[string]any{"title": "Mine now", "revision": 1}).Want(404)
		people.Outsider.Post(t, secretPath+"/move", map[string]any{}).Want(404)
		people.Admin.Post(t, secretPath+"/delete", nil).Want(404)
	})

	t.Run("a page under a private page is private too", func(t *testing.T) {
		under := create(t, people.Member, map[string]any{"title": "Raise letter", "parentId": secret})
		people.Outsider.Get(t, "/api/v1/wiki/"+under).Want(404)
		// Nobody else can put pages under it either.
		people.Outsider.Post(t, "/api/v1/wiki", map[string]any{"title": "Sneaky", "parentId": secret}).Want(404, 400)
	})

	t.Run("only someone who manages the wiki may make another's page private", func(t *testing.T) {
		// The outsider can write the wiki (Member role) but not manage it; taking the page away from everyone is
		// for wiki.manage.
		shared := create(t, people.Member, map[string]any{"title": "Team lunch"})
		people.Outsider.Post(t, "/api/v1/wiki/"+shared+"/move", map[string]any{"private": true}).Want(403)
		people.Viewer.Get(t, "/api/v1/wiki/"+shared).Want(200)
		people.Admin.Post(t, "/api/v1/wiki/"+shared+"/move", map[string]any{"private": true}).Want(204)
		people.Viewer.Get(t, "/api/v1/wiki/"+shared).Want(404)
		people.Member.Get(t, "/api/v1/wiki/"+shared).Want(404)
	})

	t.Run("a writer deletes a page, which disappears for everyone, and restores it", func(t *testing.T) {
		people.Member.Post(t, "/api/v1/wiki/"+child+"/delete", nil).Want(204)
		people.Viewer.Get(t, "/api/v1/wiki/"+child).Want(404)
		if slices.Contains(ids(read(t, people.Viewer)), child) {
			t.Error("the deleted page is still listed")
		}
		if got := found(t, people.Viewer, "Laptop"); slices.Contains(got, child) {
			t.Error("the deleted page is still found")
		}
		// Deleted pages are listed only for those who can restore them.
		if d := read(t, people.Viewer).Deleted; len(d) != 0 {
			t.Errorf("the viewer sees deleted pages: %v", d)
		}
		if !slices.ContainsFunc(read(t, people.Outsider).Deleted, func(one struct {
			ID string `json:"id"`
		}) bool {
			return one.ID == child
		}) {
			t.Error("a writer doesn't see the deleted page to restore it")
		}
		people.Viewer.Post(t, "/api/v1/wiki/"+child+"/restore", nil).Want(404)
		people.Outsider.Post(t, "/api/v1/wiki/"+child+"/restore", nil).Want(204)
		people.Viewer.Get(t, "/api/v1/wiki/"+child).Want(200)
	})

	t.Run("a page that doesn't exist answers 404", func(t *testing.T) {
		people.Member.Get(t, "/api/v1/wiki/00000000-0000-4000-8000-000000000099").Want(404)
		people.Member.Get(t, "/api/v1/wiki/not-a-page").Want(404)
	})
}
