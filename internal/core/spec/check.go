package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// Checking makes every router check its real answers against their declarations. The integration tests turn it
// on, and read what did not fit from Mismatches. It costs nothing when off.
var Checking bool

var (
	mismatchMu sync.Mutex
	mismatches = map[string]bool{}
	answered   = map[string]bool{}
)

// Mismatches gives each answer that did not fit its declaration, once, sorted.
func Mismatches() []string {
	mismatchMu.Lock()
	defer mismatchMu.Unlock()
	return sortedKeys(mismatches)
}

// Answered gives the declared routes that answered at least once, as "METHOD path".
func Answered() map[string]bool {
	mismatchMu.Lock()
	defer mismatchMu.Unlock()
	out := map[string]bool{}
	for k := range answered {
		out[k] = true
	}
	return out
}

type recorder struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (r *recorder) Write(data []byte) (int, error) {
	if r.body.Len() < 8<<20 {
		r.body.Write(data)
	}
	return r.ResponseWriter.Write(data)
}

// Unwrap lets http.NewResponseController reach the real writer, for deadlines and flushing.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *recorder) WriteString(data string) (int, error) {
	if r.body.Len() < 8<<20 {
		r.body.WriteString(data)
	}
	return r.ResponseWriter.WriteString(data)
}

// Check is the middleware that compares answers with declarations while Checking is on.
func (reg *Registry) Check() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !Checking {
			c.Next()
			return
		}
		writer := &recorder{ResponseWriter: c.Writer}
		c.Writer = writer
		c.Next()
		route := reg.Find(c.Request.Method, c.FullPath())
		if route == nil || !route.Declared {
			return
		}
		components := reg.Built()["components"].(Schema)["schemas"].(Schema)
		key := route.Method + " " + route.Path
		status := c.Writer.Status()
		problems := reg.compare(route, status, c.Writer.Header().Get("Content-Type"), writer.body.Bytes(), components)
		if status == http.StatusCreated && c.Writer.Header().Get("Location") == "" {
			// The document promises where to read what was made; base.Created gives it.
			problems = append(problems, "has no Location")
		}
		mismatchMu.Lock()
		answered[key] = true
		for _, problem := range problems {
			mismatches[fmt.Sprintf("%s → %d %s", key, status, problem)] = true
		}
		mismatchMu.Unlock()
	}
}

func (reg *Registry) compare(route *Route, status int, contentType string, body []byte, components Schema) []string {
	mediaType := strings.TrimSpace(strings.Split(contentType, ";")[0])
	if status >= 400 {
		if mediaType != "application/problem+json" {
			// Protocol answers (OAuth, JSON-RPC, ranges) keep their own form; TestErrorsAreProblems guards the rest.
			return nil
		}
		return validateBody(body, Schema{"$ref": "#/components/schemas/Problem"}, components)
	}
	answer, ok := route.Answers[status]
	if !ok {
		statuses := make([]int, 0, len(route.Answers))
		for s := range route.Answers {
			statuses = append(statuses, s)
		}
		sort.Ints(statuses)
		return []string{fmt.Sprintf("is not declared (declared %v)", statuses)}
	}
	switch {
	case answer.Redirect || status == http.StatusNotModified:
		return nil
	case answer.Raw != "":
		if mediaType != "" && !strings.HasPrefix(answer.Raw, "*/") && mediaType != answer.Raw && !strings.HasSuffix(answer.Raw, "/*") {
			return []string{fmt.Sprintf("is %s, declared %s", mediaType, answer.Raw)}
		}
		if answer.Stream {
			return validateStream(body, answer.Raw, route.schemas[status], components)
		}
		return nil
	case answer.Type == nil:
		if len(bytes.TrimSpace(body)) > 0 && string(bytes.TrimSpace(body)) != "null" {
			return []string{"has a body, declared none"}
		}
		return nil
	}
	return validateBody(body, route.schemas[status], components)
}

// validateStream checks each value of a stream: each line of x-ndjson, or the data of each event of text/event-stream.
func validateStream(body []byte, contentType string, schema, components Schema) []string {
	var problems []string
	for line := range bytes.SplitSeq(body, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if contentType == "text/event-stream" {
			data, ok := bytes.CutPrefix(line, []byte("data:"))
			if !ok {
				continue
			}
			line = bytes.TrimSpace(data)
		}
		if len(line) > 0 {
			problems = append(problems, validateBody(line, schema, components)...)
		}
	}
	return problems
}

func validateBody(body []byte, schema, components Schema) []string {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return []string{"is not JSON: " + err.Error()}
	}
	return Validate(value, schema, components)
}

// Serve answers the document.
func (reg *Registry) Serve(c *gin.Context) {
	c.Header("Cache-Control", "no-cache")
	c.JSON(http.StatusOK, reg.Built())
}
