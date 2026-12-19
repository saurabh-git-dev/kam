//go:build e2e

// Package openapi holds every answer to its operation in docs/openapi.json, the contract that clients are built from.
// It reads the document, not the routes in memory, so it checks what was published.
//
// It knows the part of OpenAPI 3.1 and JSON Schema 2020-12 that internal/core/spec writes: type (one or a list),
// properties, required, additionalProperties, items, enum, format (uuid, date, date-time, uri), the length, size and
// range limits, anyOf and $ref. Anything else in the document fails loudly, so the checker never passes by ignoring it.
package openapi

import (
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"kam/test/harness/check"
)

// Checker checks answers against one document.
type Checker struct {
	doc        map[string]any
	operations []operation
}

type operation struct {
	method   string
	template string
	parts    []string
	params   int
	spec     map[string]any
}

// Load reads docs/openapi.json from the repository.
func Load() (*Checker, error) {
	_, here, _, _ := runtime.Caller(0)
	return LoadFile(filepath.Join(filepath.Dir(here), "..", "..", "..", "..", "docs", "openapi.json"))
}

// LoadFile reads a document from a file.
func LoadFile(name string) (*Checker, error) {
	text, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return New(text)
}

// New reads a document.
func New(text []byte) (*Checker, error) {
	var doc map[string]any
	if err := json.Unmarshal(text, &doc); err != nil {
		return nil, fmt.Errorf("the document is not JSON: %w", err)
	}
	c := &Checker{doc: doc}
	paths, _ := doc["paths"].(map[string]any)
	for template, item := range paths {
		methods, _ := item.(map[string]any)
		for method, op := range methods {
			spec, ok := op.(map[string]any)
			if !ok {
				continue
			}
			parts := strings.Split(strings.Trim(template, "/"), "/")
			params := 0
			for _, part := range parts {
				if strings.HasPrefix(part, "{") {
					params++
				}
			}
			c.operations = append(c.operations, operation{strings.ToUpper(method), template, parts, params, spec})
		}
	}
	// With two templates that fit, the one with fewer parameters is meant: /items/new before /items/{item}.
	sort.SliceStable(c.operations, func(i, j int) bool { return c.operations[i].params < c.operations[j].params })
	return c, nil
}

// find is the operation for a request.
// Route is the documented route of a request, such as "GET /api/v1/projects/{key}/board", or "" when none fits.
func (c *Checker) Route(method, path string) string {
	if !documented(path) {
		return ""
	}
	if op, ok := c.find(method, path); ok {
		return method + " " + op.template
	}
	return ""
}

func (c *Checker) find(method, path string) (operation, bool) {
	path, _, _ = strings.Cut(path, "?")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for _, op := range c.operations {
		if op.method != method || len(op.parts) != len(parts) {
			continue
		}
		fits := true
		for i, part := range op.parts {
			if !strings.HasPrefix(part, "{") && part != parts[i] {
				fits = false
				break
			}
		}
		if fits {
			return op, true
		}
	}
	return operation{}, false
}

// documented says whether kam promises anything about this address. The web app's pages and files are not in the
// document.
func documented(path string) bool {
	return strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/.well-known/") || path == "/mcp" || strings.HasPrefix(path, "/mcp?")
}

func (c *Checker) Check(e check.Exchange) []string {
	if !documented(e.Path) {
		return nil
	}
	op, ok := c.find(e.Method, e.Path)
	if !ok {
		return []string{"no operation in docs/openapi.json for " + e.Method + " " + e.Path}
	}
	responses, _ := op.spec["responses"].(map[string]any)
	response, declared := responses[strconv.Itoa(e.Status)]
	if !declared {
		if e.Status < 400 {
			return []string{fmt.Sprintf("status %d is not declared for %s %s", e.Status, op.method, op.template)}
		}
		response = responses["default"]
		if response == nil {
			return []string{fmt.Sprintf("status %d is not declared for %s %s, and it has no default answer", e.Status, op.method, op.template)}
		}
	}
	r := c.resolve(response)
	content, _ := r["content"].(map[string]any)
	if len(content) == 0 {
		if len(e.Body) > 0 && e.Status != 302 && e.Status != 303 && e.Status != 307 {
			return []string{fmt.Sprintf("%s %s declares no body for %d, but the answer has %d bytes", op.method, op.template, e.Status, len(e.Body))}
		}
		return nil
	}
	kind, _, _ := mime.ParseMediaType(e.Header.Get("Content-Type"))
	media, ok := content[kind].(map[string]any)
	if !ok {
		var allowed []string
		for one := range content {
			allowed = append(allowed, one)
		}
		sort.Strings(allowed)
		return []string{fmt.Sprintf("content type %q is not declared for %d (declared: %s)", kind, e.Status, strings.Join(allowed, ", "))}
	}
	schema, _ := media["schema"].(map[string]any)
	if schema == nil || !strings.HasSuffix(kind, "json") {
		return nil
	}
	var body any
	if err := json.Unmarshal(e.Body, &body); err != nil {
		return []string{"the body is not JSON: " + err.Error()}
	}
	return c.validate(schema, body, "#")
}

func (c *Checker) resolve(node any) map[string]any {
	m, _ := node.(map[string]any)
	for {
		ref, ok := m["$ref"].(string)
		if !ok {
			return m
		}
		m = c.pointer(ref)
	}
}

// pointer follows a reference inside the document, such as #/components/schemas/Problem.
func (c *Checker) pointer(ref string) map[string]any {
	var node any = c.doc
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		part = strings.NewReplacer("~1", "/", "~0", "~").Replace(part)
		m, _ := node.(map[string]any)
		node = m[part]
	}
	m, _ := node.(map[string]any)
	return m
}
