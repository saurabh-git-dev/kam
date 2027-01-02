package base

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func answer(t *testing.T, path, encoding string, handle gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(Compress())
	router.GET(path, handle)
	r := httptest.NewRequest(http.MethodGet, path, nil)
	if encoding != "" {
		r.Header.Set("Accept-Encoding", encoding)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w
}

func unzipped(t *testing.T, body io.Reader) string {
	t.Helper()
	zip, err := gzip.NewReader(body)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := io.ReadAll(zip)
	if err != nil {
		t.Fatal(err)
	}
	return string(plain)
}

var long = gin.H{"text": strings.Repeat("a work item ", 200)}

func TestLargeJSONAnswersAreZipped(t *testing.T) {
	w := answer(t, "/api/v1/items", "gzip, deflate", func(c *gin.Context) { c.JSON(200, long) })
	if w.Header().Get("Content-Encoding") != "gzip" || w.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("headers %v", w.Header())
	}
	if w.Body.Len() >= 2400 {
		t.Fatalf("a zipped answer of %d bytes", w.Body.Len())
	}
	if got := unzipped(t, w.Body); !strings.Contains(got, `"text":"a work item a work item`) {
		t.Fatalf("unzipped %q", got[:40])
	}
}

func TestSmallAnswersAndOtherClientsGetPlainJSON(t *testing.T) {
	small := answer(t, "/api/v1/items", "gzip", func(c *gin.Context) { c.JSON(200, gin.H{"id": 1}) })
	if small.Header().Get("Content-Encoding") != "" || small.Body.String() != `{"id":1}` {
		t.Fatalf("small answer %v %q", small.Header(), small.Body.String())
	}
	plain := answer(t, "/api/v1/items", "gzip;q=0", func(c *gin.Context) { c.JSON(200, long) })
	if plain.Header().Get("Content-Encoding") != "" || !strings.HasPrefix(plain.Body.String(), `{"text"`) {
		t.Fatalf("a client without gzip got %v", plain.Header())
	}
}

func TestStreamsAndOtherAnswersPassAsTheyAre(t *testing.T) {
	events := answer(t, "/api/v1/events", "gzip", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Status(200)
		for range 100 {
			_, _ = c.Writer.WriteString("data: " + strings.Repeat("x", 40) + "\n\n")
			c.Writer.Flush()
		}
	})
	if events.Header().Get("Content-Encoding") != "" || !strings.HasPrefix(events.Body.String(), "data: x") {
		t.Fatalf("event stream %v", events.Header())
	}
	file := answer(t, "/api/v1/files/1", "gzip", func(c *gin.Context) {
		c.Data(200, "image/png", []byte(strings.Repeat("p", 4000)))
	})
	if file.Header().Get("Content-Encoding") != "" || file.Body.Len() != 4000 {
		t.Fatalf("file %v", file.Header())
	}
}

func TestAFlushedJSONAnswerIsSentAsItComes(t *testing.T) {
	w := answer(t, "/api/v1/items", "gzip", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.Status(200)
		_, _ = c.Writer.WriteString(`{"a":`)
		c.Writer.Flush()
		_, _ = c.Writer.WriteString(`1}`)
	})
	if w.Header().Get("Content-Encoding") != "" || w.Body.String() != `{"a":1}` {
		t.Fatalf("flushed answer %v %q", w.Header(), w.Body.String())
	}
}
