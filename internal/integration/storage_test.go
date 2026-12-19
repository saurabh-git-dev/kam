package integration

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"path"
	"sync"
	"testing"

	"kam/internal/platform/config"
	"kam/internal/platform/objectstore"
)

// testStorage is an in-memory file store.
type testStorage struct {
	sync.Mutex
	files map[string]string
	// failing makes deletes fail, as when the storage is down.
	failing bool
}

func (s *testStorage) failDeletes(on bool) {
	s.Lock()
	defer s.Unlock()
	s.failing = on
}

func (s *testStorage) all() map[string]string {
	s.Lock()
	defer s.Unlock()
	return maps.Clone(s.files)
}

func newTestStorage(t *testing.T) (*objectstore.S3, *testStorage) {
	t.Helper()
	stored := &testStorage{files: map[string]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		stored.Lock()
		defer stored.Unlock()
		key := path.Base(req.URL.Path)
		switch req.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(req.Body)
			stored.files[key] = string(body)
		case http.MethodDelete:
			if stored.failing {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			delete(stored.files, key)
			w.WriteHeader(http.StatusNoContent)
		default:
			body, ok := stored.files[key]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			_, _ = io.WriteString(w, body)
		}
	}))
	t.Cleanup(server.Close)
	for name, value := range map[string]string{"ENDPOINT": server.URL, "BUCKET": "kam-test", "ACCESS_KEY": "test", "SECRET_KEY": "test"} {
		t.Setenv("KAM_S3_"+name, value)
	}
	store, err := objectstore.New(config.FromEnv().Storage)
	if err != nil {
		t.Fatal(err)
	}
	return store, stored
}
