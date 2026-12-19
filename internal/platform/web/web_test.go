package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func serveFrom(t *testing.T, fake fstest.MapFS) {
	t.Helper()
	before := files
	files = fake
	t.Cleanup(func() { files = before })
	zipped.Clear()
}

func get(path, encoding string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	if encoding != "" {
		r.Header.Set("Accept-Encoding", encoding)
	}
	w := httptest.NewRecorder()
	Serve(w, r)
	return w
}

func TestHashedAssetsAreKeptAndZipped(t *testing.T) {
	script := strings.Repeat("console.log('kam')\n", 200)
	serveFrom(t, fstest.MapFS{
		"index.html":         {Data: []byte("<html></html>")},
		"assets/index-a1.js": {Data: []byte(script)},
		"assets/logo-b2.png": {Data: []byte("not text")},
	})

	w := get("/assets/index-a1.js", "br, gzip;q=0.9")
	if got := w.Header().Get("Cache-Control"); got != forever {
		t.Fatalf("Cache-Control = %q", got)
	}
	if w.Header().Get("Content-Encoding") != "gzip" || !strings.Contains(w.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("headers = %v", w.Header())
	}
	if w.Body.Len() >= len(script) {
		t.Fatalf("zipped %d bytes, plain %d", w.Body.Len(), len(script))
	}
	unzip, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := io.ReadAll(unzip)
	if string(plain) != script {
		t.Fatal("the zipped script does not unzip to the file")
	}

	if w := get("/assets/index-a1.js", ""); w.Header().Get("Content-Encoding") != "" || w.Body.String() != script {
		t.Fatal("a browser that does not ask for gzip gets the plain file")
	}
	if w := get("/assets/index-a1.js", "gzip;q=0"); w.Header().Get("Content-Encoding") != "" {
		t.Fatal("gzip;q=0 refuses gzip")
	}
	if w := get("/assets/logo-b2.png", "gzip"); w.Header().Get("Content-Encoding") != "" {
		t.Fatal("pictures are sent as they are")
	}
}

func TestThePageItselfIsAlwaysAskedAgain(t *testing.T) {
	serveFrom(t, fstest.MapFS{"index.html": {Data: []byte("<html></html>")}})
	for _, path := range []string{"/", "/projects/ATL"} {
		if got := get(path, "gzip").Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("%s: Cache-Control = %q", path, got)
		}
	}
}
