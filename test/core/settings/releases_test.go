//go:build e2e

package settings

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"kam/internal/platform/config"
	"kam/internal/platform/product"
	"kam/test/harness"
)

// github stands in for GitHub's API: it counts the calls and answers what the test set.
type github struct {
	sync.Mutex
	calls  int
	paths  []string
	answer func(http.ResponseWriter)
}

func (g *github) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.Lock()
	g.calls++
	g.paths = append(g.paths, r.URL.Path)
	answer := g.answer
	g.Unlock()
	answer(w)
}

func (g *github) set(answer func(http.ResponseWriter)) {
	g.Lock()
	g.answer = answer
	g.Unlock()
}

func (g *github) count() int {
	g.Lock()
	defer g.Unlock()
	return g.calls
}

func (g *github) last() string {
	g.Lock()
	defer g.Unlock()
	return g.paths[len(g.paths)-1]
}

type releases struct {
	Running   string `json:"running"`
	IsRelease bool   `json:"isRelease"`
	On        bool   `json:"on"`
	Newer     bool   `json:"newer"`
	Latest    *struct {
		Version     string `json:"version"`
		PublishedAt string `json:"publishedAt"`
		URL         string `json:"url"`
	} `json:"latest"`
	CheckedAt string `json:"checkedAt"`
	Failure   string `json:"failure"`
}

const releaseList = `[
 {"tag_name":"v99.1.0-beta.1","html_url":"https://github.com/owner/name/releases/tag/v99.1.0-beta.1","published_at":"2026-12-21T10:00:00Z","prerelease":true},
 {"tag_name":"v99.0.0","html_url":"https://github.com/owner/name/releases/tag/v99.0.0","published_at":"2026-12-20T10:00:00Z","prerelease":true},
 {"tag_name":"v98.0.0","html_url":"https://github.com/owner/name/releases/tag/v98.0.0","published_at":"2026-12-19T10:00:00Z"}
]`

func standIn(t *testing.T) (*github, func(*config.Config)) {
	fake := &github{answer: func(w http.ResponseWriter) { w.Write([]byte(releaseList)) }}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	return fake, func(c *config.Config) { c.ReleasesAPI = server.URL }
}

func TestReleases(t *testing.T) {
	fake, configure := standIn(t)
	env := harness.Start(t, harness.Options{Configure: configure})
	people := env.Seed(t)

	t.Run("only Root reads the state, also with refetch", func(t *testing.T) {
		for name, c := range map[string]*harness.Client{"admin": people.Admin, "member": people.Member, "viewer": people.Viewer, "outsider": people.Outsider} {
			if answer := c.Get(t, "/api/settings/releases"); answer.Status != 403 {
				t.Errorf("%s reading the releases answered %d", name, answer.Status)
			}
			if answer := c.Get(t, "/api/settings/releases?refetch=true"); answer.Status != 403 {
				t.Errorf("%s asking again answered %d", name, answer.Status)
			}
		}
		anyone := env.NewClient("anyone")
		anyone.Get(t, "/api/settings/releases").Want(401)
		anyone.Get(t, "/api/settings/releases?refetch=true").Want(401)
		if fake.count() != 0 {
			t.Errorf("a refused request asked GitHub %d times", fake.count())
		}
	})

	t.Run("the first read asks GitHub once, and the next one answers from memory", func(t *testing.T) {
		var got releases
		people.Owner.Get(t, "/api/settings/releases").Want(200).JSON(&got)
		if fake.count() != 1 || fake.last() != "/repos/"+product.Repository+"/releases" {
			t.Fatalf("GitHub was asked %d times, last for %s", fake.count(), fake.last())
		}
		// v99.0.0 is flagged by GitHub and v99.1.0-beta.1 is a pre-release, so v98.0.0 is the newest; the harness runs a
		// build that is no release, so it is shown but offered as nothing.
		if !got.On || got.Running != product.Version || got.IsRelease || got.Newer || got.Latest == nil || got.Latest.Version != "98.0.0" || got.Latest.PublishedAt == "" || got.CheckedAt == "" || got.Failure != "" {
			t.Fatalf("got %+v", got)
		}
		people.Owner.Get(t, "/api/settings/releases").Want(200).JSON(&got)
		if fake.count() != 1 || got.Latest == nil || got.Latest.Version != "98.0.0" {
			t.Errorf("the second read asked GitHub again or lost the release: %+v after %d calls", got, fake.count())
		}
	})

	t.Run("refetch always asks GitHub", func(t *testing.T) {
		before := fake.count()
		people.Owner.Get(t, "/api/settings/releases?refetch=true").Want(200)
		people.Owner.Get(t, "/api/settings/releases?refetch=true").Want(200)
		if fake.count() != before+2 {
			t.Errorf("two refetches asked GitHub %d times", fake.count()-before)
		}
	})

	t.Run("a failed check says why and keeps the release found before", func(t *testing.T) {
		fake.set(func(w http.ResponseWriter) {
			w.Header().Set("X-RateLimit-Remaining", "0")
			http.Error(w, `{"message":"API rate limit exceeded"}`, 403)
		})
		var got releases
		people.Owner.Get(t, "/api/settings/releases?refetch=true").Want(200).JSON(&got)
		if got.Failure != "rate-limited" || got.Latest == nil || got.Latest.Version != "98.0.0" {
			t.Errorf("got %+v", got)
		}
		before := fake.count()
		people.Owner.Get(t, "/api/settings/releases").Want(200).JSON(&got)
		if got.Failure != "rate-limited" || fake.count() != before {
			t.Errorf("a read right after a failure asked again or forgot it: %+v", got)
		}
	})
}

func TestReleasesSwitchedOff(t *testing.T) {
	fake, configure := standIn(t)
	env := harness.Start(t, harness.Options{Configure: func(c *config.Config) {
		configure(c)
		c.ReleaseCheckOff = true
	}})
	people := env.Seed(t)
	for _, path := range []string{"/api/settings/releases", "/api/settings/releases?refetch=true"} {
		var got releases
		people.Owner.Get(t, path).Want(200).JSON(&got)
		if got.On || got.Newer || got.Latest != nil || got.CheckedAt != "" || got.Running != product.Version {
			t.Errorf("%s: got %+v", path, got)
		}
		people.Member.Get(t, path).Want(403)
	}
	if fake.count() != 0 {
		t.Errorf("switched off, GitHub was asked %d times", fake.count())
	}
}
