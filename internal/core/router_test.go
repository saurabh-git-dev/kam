package core

import (
	"net/http/httptest"
	"testing"

	"kam/internal/core/app"
	"kam/internal/platform/config"
	"kam/internal/platform/objectstore"
)

func TestLoopbackRedirect(t *testing.T) {
	for _, test := range []struct{ origin, url, want string }{
		{"http://127.0.0.1:5181", "http://localhost:5181/projects/ATL?item=1", "http://127.0.0.1:5181/projects/ATL?item=1"},
		{"http://127.0.0.1:5181", "http://localhost:5181//evil.test/", "http://127.0.0.1:5181/evil.test/"},
		{"http://127.0.0.1:5181", "http://127.0.0.1:5181/", ""},
		{"http://127.0.0.1:5181", "http://localhost:5173/", ""},
		{"http://127.0.0.1:5181", "http://evil.test:5181/", ""},
		{"https://kam.example.test", "http://localhost/", ""},
	} {
		if got := loopbackRedirect(test.origin, httptest.NewRequest("GET", test.url, nil)); got != test.want {
			t.Errorf("%s: got %q, want %q", test.url, got, test.want)
		}
	}
}

func TestContentPolicy(t *testing.T) {
	const enforced, reported = "Content-Security-Policy", "Content-Security-Policy-Report-Only"
	storage := config.Storage{Endpoint: "https://s3.example.test:9000", Bucket: "files", AccessKey: "k", SecretKey: "s"}
	virtual := storage
	virtual.Addressing = "virtual"
	for _, test := range []struct {
		name          string
		storage       config.Storage
		reportOnly    bool
		header, other string
		origin        string
	}{
		{"without storage", config.Storage{}, false, enforced, reported, ""},
		{"with storage", storage, false, enforced, reported, " https://s3.example.test:9000"},
		{"with the bucket in the host name", virtual, false, enforced, reported, " https://files.s3.example.test:9000"},
		{"report only", storage, true, reported, enforced, " https://s3.example.test:9000"},
	} {
		t.Run(test.name, func(t *testing.T) {
			files, err := objectstore.New(test.storage)
			if err != nil {
				t.Fatal(err)
			}
			handler := Handler(app.App{Attachments: files, PolicyReportOnly: test.reportOnly})
			want := "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:" + test.origin +
				"; media-src 'self' blob:" + test.origin + "; frame-src 'self' blob:" + test.origin + "; connect-src 'self'" + test.origin +
				"; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"
			for _, address := range []string{"/", "/projects/ATL", "/kam-push.js", "/docs/problems", "/api/nothing"} {
				answer := httptest.NewRecorder()
				handler.ServeHTTP(answer, httptest.NewRequest("GET", address, nil))
				if got := answer.Header().Get(test.header); got != want {
					t.Errorf("%s has the policy %q, want %q", address, got, want)
				}
				if other := answer.Header().Get(test.other); other != "" {
					t.Errorf("%s also has %s: %s", address, test.other, other)
				}
			}
		})
	}
}
