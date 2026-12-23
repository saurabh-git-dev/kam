//go:build e2e

package wiki

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"sync"
	"testing"

	"kam/internal/platform/config"
	"kam/test/harness"
)

// TestSVGIsOnlyDownloaded keeps an SVG file from ever being a page of kam's own address, where its scripts would act
// as the person who opens it. The web app shows a cleaned copy instead.
func TestSVGIsOnlyDownloaded(t *testing.T) {
	var stored sync.Map
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		key := path.Base(req.URL.Path)
		if req.Method == http.MethodPut {
			body, _ := io.ReadAll(req.Body)
			stored.Store(key, body)
			return
		}
		if body, ok := stored.Load(key); ok {
			_, _ = w.Write(body.([]byte))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(s3.Close)
	env := harness.Start(t, harness.Options{Configure: func(c *config.Config) {
		c.Storage = config.Storage{Endpoint: s3.URL, Bucket: "kam-test", AccessKey: "test", SecretKey: "test"}
	}})
	people := env.Seed(t)

	const bare = `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`
	for _, one := range []struct{ name, declared, body string }{
		{"logo.svg", "application/octet-stream", bare},
		{"logo.svg", "image/svg+xml", bare},
		{"LOGO.SVG", "image/svg+xml", `<?xml version="1.0"?>` + bare},
		{"logo.html", "text/html", "<!-- x -->" + bare},
		{"logo", "image/svg+xml", bare},
	} {
		t.Run(one.name+" as "+one.declared, func(t *testing.T) {
			var file struct{ ID string }
			people.Member.Send(t, "POST", "/api/v1/files?name="+url.QueryEscape(one.name), one.declared, []byte(one.body), nil).Want(201).JSON(&file)
			for query, status := range map[string]int{"": 200, "?thumbnail=video": 206} {
				got := people.Member.Get(t, "/api/v1/files/"+file.ID+query).Want(status)
				for header, want := range map[string]string{
					"Content-Type":           "application/octet-stream",
					"X-Content-Type-Options": "nosniff",
				} {
					if value := got.Header.Get(header); value != want {
						t.Errorf("%s%s: got %q, want %q", header, query, value, want)
					}
				}
				if value := got.Header.Get("Content-Disposition"); !strings.HasPrefix(value, "attachment") {
					t.Errorf("Content-Disposition%s: got %q, want an attachment", query, value)
				}
			}
		})
	}
}
