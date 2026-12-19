package core

import (
	"net/http/httptest"
	"testing"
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
