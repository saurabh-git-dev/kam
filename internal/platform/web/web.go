package web

import (
	"bytes"
	"compress/gzip"
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed all:dist
var assets embed.FS

var files = func() fs.FS {
	root, err := fs.Sub(assets, "dist")
	if err != nil {
		panic(err)
	}
	return root
}()

// Go does not know the web manifest's extension, and a browser installing the app wants its own type for it.
func init() {
	if err := mime.AddExtensionType(".webmanifest", "application/manifest+json"); err != nil {
		panic(err)
	}
}

// Files under assets/ carry a hash of their content in their name, so a browser may keep them for good.
const forever = "public, max-age=31536000, immutable"

// Text files shrink a lot when zipped; pictures and fonts are packed already.
var zippable = map[string]bool{
	".js": true, ".mjs": true, ".css": true, ".html": true, ".svg": true, ".json": true,
	".webmanifest": true, ".txt": true, ".map": true,
}

// The files never change while kam runs, so each is zipped once.
var zipped sync.Map

// File is one file of the web app, such as icon-512.png.
func File(name string) ([]byte, error) { return fs.ReadFile(files, name) }

func Serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead || strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}
	root := files
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" || !strings.Contains(path.Base(name), ".") {
		name = "index.html"
	}
	if _, err := fs.Stat(root, name); err != nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case name == "index.html":
		w.Header().Set("Cache-Control", "no-cache")
	case strings.HasPrefix(name, "assets/"):
		w.Header().Set("Cache-Control", forever)
	}
	if zippable[path.Ext(name)] {
		w.Header().Add("Vary", "Accept-Encoding")
		if AcceptsGzip(r) {
			if packed, ok := gzipped(root, name); ok {
				if kind := mime.TypeByExtension(path.Ext(name)); kind != "" {
					w.Header().Set("Content-Type", kind)
				}
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Content-Length", strconv.Itoa(len(packed)))
				http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(packed))
				return
			}
		}
	}
	http.ServeFileFS(w, r, root, name)
}

// AcceptsGzip says whether the client takes gzip: listed, and not with q=0.
func AcceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		coding, quality, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(coding), "gzip") && strings.ReplaceAll(quality, " ", "") != "q=0" {
			return true
		}
	}
	return false
}

func gzipped(root fs.FS, name string) ([]byte, bool) {
	if packed, ok := zipped.Load(name); ok {
		return packed.([]byte), true
	}
	plain, err := fs.ReadFile(root, name)
	if err != nil {
		return nil, false
	}
	var out bytes.Buffer
	zip, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, false
	}
	if _, err := zip.Write(plain); err != nil {
		return nil, false
	}
	if err := zip.Close(); err != nil {
		return nil, false
	}
	packed, _ := zipped.LoadOrStore(name, out.Bytes())
	return packed.([]byte), true
}
