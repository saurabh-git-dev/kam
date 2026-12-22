package githubreleases

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		running, latest   string
		newer, comparable bool
	}{
		{"0.4.0", "0.4.0", false, true},
		{"0.4.0", "0.5.0", true, true},
		{"0.4.0", "0.10.0", true, true},
		{"1.0.0", "0.9.9", false, true},
		{"0.4.0", "v0.4.1", true, true},
		{"v1.2.3", "1.2.3", false, true},
		{"0.4.0", "0.5.0-rc.1", false, true},
		{"0.5.0-rc.1", "0.5.0", true, true},
		{"0.5.0-rc.1", "0.5.0-rc.2", true, true},
		{"0.5.0-rc.2", "0.5.0-rc.10", true, true},
		{"0.5.0-beta", "0.5.0-alpha", false, true},
		{"0.5.0-rc.1", "0.4.0", false, true},
		{"0.5.0-beta.1", "0.5.0", true, true},
		{"0.4.0+build.7", "0.4.0", false, true},
		{"dev", "0.4.0", false, false},
		{"0.4.0", "", false, false},
		{"0.4", "0.5.0", false, false},
		{"0.4.0", "latest", false, false},
		{"0.4.0", "01.0.0", false, false},
		{"0.4.0", "1.0.0-", false, false},
		{"0.4.0", "-1.0.0", false, false},
		{"0.4.0", "1.+2.0", false, false},
	} {
		newer, comparable := Newer(c.running, c.latest)
		if newer != c.newer || comparable != c.comparable {
			t.Errorf("Newer(%q, %q) = %v, %v; want %v, %v", c.running, c.latest, newer, comparable, c.newer, c.comparable)
		}
	}
}

func serve(t *testing.T, handler http.HandlerFunc) Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return Client{Base: server.URL, UserAgent: "test"}
}

const list = `[
 {"tag_name":"v0.6.0-beta.1","html_url":"https://example.test/v0.6.0-beta.1","published_at":"2026-12-23T10:00:00Z"},
 {"tag_name":"v0.7.0","html_url":"https://example.test/v0.7.0","published_at":"2026-12-22T10:00:00Z","prerelease":true},
 {"tag_name":"nightly","html_url":"https://example.test/nightly","published_at":"2026-12-21T10:00:00Z"},
 {"tag_name":"v0.9.0","html_url":"https://example.test/v0.9.0","published_at":"2026-12-21T09:00:00Z","draft":true},
 {"tag_name":"v0.4.0","html_url":"https://example.test/v0.4.0","published_at":"2026-12-20T10:00:00Z"},
 {"tag_name":"v0.5.0","html_url":"https://example.test/v0.5.0","published_at":"2026-12-19T10:00:00Z"},
 {"tag_name":"v0.3.0","html_url":"https://example.test/v0.3.0","published_at":"2026-12-18T10:00:00Z"}
]`

func TestLatest(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/name/releases" || r.URL.Query().Get("per_page") != "30" || r.Header.Get("User-Agent") != "test" || r.Header.Get("Authorization") != "" {
			t.Errorf("asked %s with %v", r.URL, r.Header)
		}
		w.Write([]byte(list))
	})
	// Skipped: an unflagged -beta tag, a stable-looking tag GitHub flags, a draft and a tag that is no version. The
	// highest of the rest wins, not the first.
	got, err := client.Latest(context.Background(), "owner/name")
	want := Release{Version: "0.5.0", URL: "https://example.test/v0.5.0", Published: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}
	if err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	for _, c := range []struct {
		name    string
		handler http.HandlerFunc
		want    error
	}{
		{"an empty list", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[]`)) }, ErrNoRelease},
		{"every release flagged by GitHub", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`[{"tag_name":"v0.4.0","html_url":"https://example.test/x","prerelease":true},{"tag_name":"v0.3.0","html_url":"https://example.test/y","prerelease":true}]`))
		}, ErrNoRelease},
		{"only pre-release versions", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`[{"tag_name":"v1.0.0-rc.1","html_url":"https://example.test/x"}]`))
		}, ErrNoRelease},
		{"no tag that is a version", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`[{"tag_name":"nightly","html_url":"https://example.test/x"}]`))
		}, ErrNoRelease},
		{"no repository", func(w http.ResponseWriter, r *http.Request) { http.Error(w, `{"message":"Not Found"}`, 404) }, ErrNoRelease},
		{"rate limited", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-RateLimit-Remaining", "0")
			http.Error(w, `{"message":"API rate limit exceeded"}`, 403)
		}, ErrRateLimited},
		{"too many requests", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "", 429) }, ErrRateLimited},
		{"server error", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "", 502) }, ErrUnreachable},
		{"bad JSON", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[{"tag_name":`)) }, ErrBadAnswer},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := serve(t, c.handler).Latest(context.Background(), "owner/name")
			if !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}
	t.Run("gives up after the timeout", func(t *testing.T) {
		stop := make(chan struct{})
		client := serve(t, func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-stop:
			case <-r.Context().Done():
			}
		})
		defer close(stop)
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		started := time.Now()
		_, err := client.Latest(ctx, "owner/name")
		if !errors.Is(err, ErrUnreachable) || time.Since(started) > 2*time.Second {
			t.Errorf("got %v after %s", err, time.Since(started))
		}
	})
	t.Run("an address that answers nothing", func(t *testing.T) {
		_, err := Client{Base: "http://127.0.0.1:1", UserAgent: "test"}.Latest(context.Background(), "owner/name")
		if !errors.Is(err, ErrUnreachable) {
			t.Errorf("got %v", err)
		}
	})
}
