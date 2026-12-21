package objectstore

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"kam/internal/platform/config"
)

func TestPartsReadsOnlyWhatIsAskedFor(t *testing.T) {
	file := make([]byte, 10*partSize+7)
	for i := range file {
		file[i] = byte(i / 5)
	}
	asked, ranges := 0, true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		asked++
		if !ranges {
			req.Header.Del("Range")
		}
		http.ServeContent(w, req, "", time.Time{}, bytes.NewReader(file))
	}))
	defer server.Close()
	store, err := Open(config.Storage{Endpoint: server.URL, Bucket: "bucket", AccessKey: "k", SecretKey: "s"})
	if err != nil {
		t.Fatal(err)
	}
	parts, err := store.Parts(context.Background(), "file")
	if err != nil || parts.Size != int64(len(file)) {
		t.Fatal(parts, err)
	}
	for _, at := range []int{0, 100, partSize - 3, len(file) - 20} {
		got := make([]byte, 10)
		if n, err := parts.ReadAt(got, int64(at)); err != nil || n != 10 || !bytes.Equal(got, file[at:at+10]) {
			t.Errorf("at %d: %d %v", at, n, err)
		}
	}
	if asked != 3 {
		t.Errorf("asked %d times for three parts", asked)
	}
	if got, err := io.ReadAll(io.NewSectionReader(parts, 0, parts.Size)); err != nil || !bytes.Equal(got, file) {
		t.Error("the whole file came back differently:", err)
	}
	if n, err := parts.ReadAt(make([]byte, 10), parts.Size-4); n != 4 || err != io.EOF {
		t.Error("past the end:", n, err)
	}
	ranges = false
	if _, err := store.Parts(context.Background(), "file"); err == nil {
		t.Error("a storage that sends the whole file was taken for one that sends parts")
	}
}
