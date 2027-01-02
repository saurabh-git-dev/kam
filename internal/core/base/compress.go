package base

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"mime"
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"

	"kam/internal/platform/web"
)

// Below this, zipping an answer costs more than it saves.
const zipFrom = 1024

var zippers = sync.Pool{New: func() any { w, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression); return w }}

// Compress zips the JSON answers of the API, as web.Serve does for the web app's files, for a client that accepts it.
// Small answers, streams, upgraded connections and anything already encoded pass as they are.
func Compress() gin.HandlerFunc {
	return func(c *gin.Context) {
		r := c.Request
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.Header.Get("Upgrade") != "" || !web.AcceptsGzip(r) {
			c.Next()
			return
		}
		w := &zipWriter{ResponseWriter: c.Writer}
		c.Writer = w
		defer func() {
			w.finish()
			c.Writer = w.ResponseWriter
		}()
		c.Next()
	}
}

// zipWriter holds the start of an answer until it knows whether zipping it is worth it.
type zipWriter struct {
	gin.ResponseWriter
	decided bool
	zipping bool
	held    bytes.Buffer
	zip     *gzip.Writer
}

// zippable is an answer of JSON, as a handler set it up, that nothing else encodes and no stream sends in parts.
func (w *zipWriter) zippable() bool {
	h := w.Header()
	if h.Get("Content-Encoding") != "" || strings.Contains(h.Get("Cache-Control"), "no-transform") {
		return false
	}
	kind, _, err := mime.ParseMediaType(h.Get("Content-Type"))
	return err == nil && (kind == "application/json" || strings.HasSuffix(kind, "+json"))
}

func (w *zipWriter) Write(data []byte) (int, error) {
	if !w.decided {
		if !w.zippable() {
			w.decided = true
			return w.ResponseWriter.Write(data)
		}
		w.Header().Add("Vary", "Accept-Encoding")
		w.held.Write(data)
		if w.held.Len() >= zipFrom {
			w.startZip()
		}
		return len(data), nil
	}
	if w.zipping {
		return w.zip.Write(data)
	}
	return w.ResponseWriter.Write(data)
}

func (w *zipWriter) WriteString(data string) (int, error) { return w.Write([]byte(data)) }

// WriteHeaderNow sends the headers before any of the body, so the answer goes as it is.
func (w *zipWriter) WriteHeaderNow() {
	if !w.decided {
		w.sendHeld()
	}
	w.ResponseWriter.WriteHeaderNow()
}

func (w *zipWriter) startZip() {
	w.decided, w.zipping = true, true
	h := w.Header()
	h.Set("Content-Encoding", "gzip")
	h.Del("Content-Length")
	w.zip = zippers.Get().(*gzip.Writer)
	w.zip.Reset(w.ResponseWriter)
	_, _ = w.zip.Write(w.held.Bytes())
	w.held.Reset()
}

// sendHeld writes what was held back as it is.
func (w *zipWriter) sendHeld() {
	w.decided = true
	if w.held.Len() > 0 {
		_, _ = w.ResponseWriter.Write(w.held.Bytes())
		w.held.Reset()
	}
}

func (w *zipWriter) finish() {
	if w.zipping {
		_ = w.zip.Close()
		zippers.Put(w.zip)
		w.zip, w.zipping = nil, false
		return
	}
	w.sendHeld()
}

// Flush sends what there is: an answer that is flushed is read as it comes.
func (w *zipWriter) Flush() {
	if w.zipping {
		_ = w.zip.Flush()
	} else {
		w.sendHeld()
	}
	w.ResponseWriter.Flush()
}

func (w *zipWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	w.decided = true
	return w.ResponseWriter.Hijack()
}

// Unwrap lets http.NewResponseController reach the real writer, for deadlines.
func (w *zipWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
