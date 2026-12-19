// Package spec describes the API (ATL-225). Each route is declared where it is registered, with the Go types of
// what it reads and answers, and the problems it can answer. From those declarations it makes the OpenAPI 3.1
// document and the web app's TypeScript types, and it checks real answers against them in the tests.
package spec

import (
	"kam/internal/core/base"
	"net/http"
	"reflect"
	"runtime"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"kam/internal/platform/product"
)

// Registry holds every route in the order it was registered.
type Registry struct {
	Routes []*Route
	// Codes are the problem codes, for the Problem schema.
	Codes ProblemCodes
	once  sync.Once
	built Schema
	// refusing are middleware, by the start of their function's name, and the problem each can answer.
	refusing map[string]int
	// index finds a route by its method and path, for Mark.
	index map[string]*Route
	// fields say more about fields of types that can't be tagged, such as sqlc's rows. Values stay as the
	// database keeps them: a controller that answers fewer values maps the row to its own type with an enum tag.
	fields map[reflect.Type]map[string]FieldRule
	// named are component names given with Named.
	named map[reflect.Type]string
}

// FieldRule says more about a field than its Go type can.
type FieldRule struct {
	// Present: never null, though the Go type could be.
	Present bool
}

// Refusing says that a route with this middleware in front of its handler can answer this problem. The middleware
// is known by the start of its function's name, such as product.Name + "/internal/core/middleware.Need.".
func (reg *Registry) Refusing(prefix string, status int) {
	if reg.refusing == nil {
		reg.refusing = map[string]int{}
	}
	reg.refusing[prefix] = status
}

// Named gives the schema of a type the component name the web app's client knows it by, which its Go name and
// package no longer give it: board's Field is ProjectsField, from when it was in the projects package.
func (reg *Registry) Named(value any, name string) {
	if reg.named == nil {
		reg.named = map[reflect.Type]string{}
	}
	reg.named[reflect.TypeOf(value)] = name
}

// Named is Registry.Named, for an area that declares its routes on a group.
func (g *Group) Named(value any, name string) { g.registry.Named(value, name) }

// Present says that these fields of a struct are never null, though their Go type could be: a NOT NULL timestamptz
// that sqlc reads as pgtype.Timestamptz, say. The answer check holds the real answers to it.
func (reg *Registry) Present(value any, names ...string) {
	for _, name := range names {
		rule := reg.rule(value, name)
		rule.Present = true
		reg.fields[reflect.TypeOf(value)][name] = rule
	}
}

func (reg *Registry) rule(value any, name string) FieldRule {
	t := reflect.TypeOf(value)
	if reg.fields == nil {
		reg.fields = map[reflect.Type]map[string]FieldRule{}
	}
	if reg.fields[t] == nil {
		reg.fields[t] = map[string]FieldRule{}
	}
	for field := range t.Fields() {
		tag, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if tag == name || tag == "" && field.Name == name {
			return reg.fields[t][name]
		}
	}
	panic("spec: " + t.String() + " has no field " + name)
}

// Built is the document of every route, made once on first use, after all routes are registered.
func (reg *Registry) Built() Schema {
	reg.once.Do(func() { reg.built = reg.Document(reg.Codes) })
	return reg.built
}

// Route is one address and what it reads and answers.
type Route struct {
	Method, Path string
	// Tag is the area the route belongs to, from its handler's package.
	Tag      string
	Handler  string
	Summary  string
	BodyType reflect.Type
	// BodyRaw is the content type of a body that is not JSON, such as an uploaded file.
	BodyRaw   string
	QueryType reflect.Type
	// Answers by status. A nil type answers nothing (204) or something that is not JSON (see Raw).
	Answers  map[int]Answer
	Problem  []int
	Declared bool
	// Name is the operation's name, when the handler's own does not tell this route from another of the same handler.
	Name   string
	public bool
	flags  base.Flag
	// schemas are the answer schemas by status, as Document wrote them.
	schemas map[int]Schema
}

// Answer is what a route answers with one status.
type Answer struct {
	Type reflect.Type
	// Raw is the content type of an answer that is not JSON, such as a file or a page.
	Raw string
	// Redirect is set for an answer that only says where to go.
	Redirect bool
	// Others are the other forms the answer can take, such as when a query asks for another format.
	Others []reflect.Type
	// Stream is set for an answer of type Raw whose lines or events are each one of Type and Others.
	Stream bool
}

// Group registers routes on a gin group and declares them at the same time.
type Group struct {
	gin      *gin.RouterGroup
	registry *Registry
	problems []int
	public   bool
	// tag is the area of the group's routes, when it isn't their handler's package.
	tag string
}

// New wraps the root of a router.
func New(engine *gin.Engine, registry *Registry) *Group {
	return &Group{gin: &engine.RouterGroup, registry: registry, public: true}
}

// Group is a group below this one, with its own middleware.
func (g *Group) Group(path string, handlers ...gin.HandlerFunc) *Group {
	return &Group{gin: g.gin.Group(path, handlers...), registry: g.registry, problems: g.problems, public: g.public, tag: g.tag}
}

// In is the same group with its routes in an area, for handlers whose package does not name the area the web app's
// client knows them by.
func (g *Group) In(area string) *Group {
	in := *g
	in.tag = area
	return &in
}

// Private marks the group's routes as needing a session or token, which can answer 401.
func (g *Group) Private() *Group {
	g.public = false
	g.problems = append(append([]int{}, g.problems...), http.StatusUnauthorized)
	return g
}

// Problems adds statuses that every route of the group can answer, such as 403 from a right it needs.
func (g *Group) Problems(statuses ...int) *Group {
	g.problems = append(append([]int{}, g.problems...), statuses...)
	return g
}

// Use adds middleware to the group.
func (g *Group) Use(handlers ...gin.HandlerFunc) { g.gin.Use(handlers...) }

func (g *Group) GET(path string, handlers ...gin.HandlerFunc) *Route {
	return g.handle(http.MethodGet, path, handlers)
}
func (g *Group) POST(path string, handlers ...gin.HandlerFunc) *Route {
	return g.handle(http.MethodPost, path, handlers)
}
func (g *Group) PUT(path string, handlers ...gin.HandlerFunc) *Route {
	return g.handle(http.MethodPut, path, handlers)
}
func (g *Group) PATCH(path string, handlers ...gin.HandlerFunc) *Route {
	return g.handle(http.MethodPatch, path, handlers)
}
func (g *Group) DELETE(path string, handlers ...gin.HandlerFunc) *Route {
	return g.handle(http.MethodDelete, path, handlers)
}
func (g *Group) HEAD(path string, handlers ...gin.HandlerFunc) *Route {
	return g.handle(http.MethodHead, path, handlers)
}

func (g *Group) handle(method, path string, handlers []gin.HandlerFunc) *Route {
	g.gin.Handle(method, path, handlers...)
	full := joinPath(g.gin.BasePath(), path)
	name := ""
	if len(handlers) > 0 {
		name = nameOf(handlers[len(handlers)-1])
	}
	tag := g.tag
	if tag == "" {
		tag = tagOf(name)
	}
	route := &Route{Method: method, Path: full, Tag: tag, Handler: name, Answers: map[int]Answer{},
		Problem: append([]int{}, g.problems...), public: g.public}
	for _, middleware := range handlers[:max(len(handlers)-1, 0)] {
		for prefix, status := range g.registry.refusing {
			if strings.HasPrefix(nameOf(middleware), prefix) {
				route.Problems(status)
			}
		}
	}
	g.registry.Routes = append(g.registry.Routes, route)
	if g.registry.index == nil {
		g.registry.index = map[string]*Route{}
	}
	g.registry.index[method+" "+full] = route
	return route
}

// Returns declares the answer for a status: a value of its Go type, or nil for no body.
func (r *Route) Returns(status int, value any) *Route {
	r.Declared = true
	answer := Answer{}
	if value != nil {
		answer.Type = reflect.TypeOf(value)
	}
	r.Answers[status] = answer
	return r
}

// ReturnsOneOf declares an answer that takes one of several forms.
func (r *Route) ReturnsOneOf(status int, values ...any) *Route {
	r.Declared = true
	answer := Answer{Type: reflect.TypeOf(values[0])}
	for _, value := range values[1:] {
		answer.Others = append(answer.Others, reflect.TypeOf(value))
	}
	r.Answers[status] = answer
	return r
}

// Raw declares an answer that is not JSON, such as a file, a page or an event stream.
func (r *Route) Raw(status int, contentType string) *Route {
	r.Declared = true
	r.Answers[status] = Answer{Raw: contentType}
	return r
}

// Streams declares an answer that is a stream of JSON values, such as application/x-ndjson with one value a line, or
// text/event-stream with one value an event. Each value is one of the given types; the tests check every one.
func (r *Route) Streams(status int, contentType string, events ...any) *Route {
	r.Declared = true
	answer := Answer{Raw: contentType, Type: reflect.TypeOf(events[0]), Stream: true}
	for _, event := range events[1:] {
		answer.Others = append(answer.Others, reflect.TypeOf(event))
	}
	r.Answers[status] = answer
	return r
}

// Redirects declares that the route answers by sending the browser on.
func (r *Route) Redirects(status int) *Route {
	r.Declared = true
	r.Answers[status] = Answer{Redirect: true}
	return r
}

// Reads declares the JSON body the route reads.
func (r *Route) Reads(value any) *Route {
	r.BodyType = reflect.TypeOf(value)
	return r
}

// ReadsRaw declares a body that is not JSON: the bytes of a file, say.
func (r *Route) ReadsRaw(contentType string) *Route {
	r.BodyRaw = contentType
	return r
}

// Query declares the query parameters the route reads, as the json names of a struct's fields.
func (r *Route) Query(value any) *Route {
	r.QueryType = reflect.TypeOf(value)
	return r
}

// Refuses declares a route that never succeeds: it only answers these problems, such as 405 for a method that is
// registered to say that it is not allowed.
func (r *Route) Refuses(statuses ...int) *Route {
	r.Declared = true
	return r.Problems(statuses...)
}

// Problems declares the problem statuses the route can answer, besides those of its group.
func (r *Route) Problems(statuses ...int) *Route {
	r.Problem = append(r.Problem, statuses...)
	return r
}

// Named gives the operation its own name, such as updateCycle, for a handler that serves more than one route. The
// web app's client calls it by this name.
func (r *Route) Named(name string) *Route {
	r.Name = name
	return r
}

// In puts the route in an area, for a handler whose name does not tell.
func (r *Route) In(area string) *Route {
	r.Tag = area
	return r
}

// Says gives the route a short summary.
func (r *Route) Says(summary string) *Route {
	r.Summary = summary
	return r
}

// Retag puts routes whose handler was made by a function call, and so carries the name of the code that
// registered it, in the area that the function belongs to.
func (reg *Registry) Retag(area func(function string) string) {
	for _, route := range reg.Routes {
		if match := methodName.FindStringSubmatch(route.Handler); match != nil && route.Tag == "core" {
			if tag := area(match[1]); tag != "" {
				route.Tag = tag
			}
		}
	}
}

// Find gives the route a request was matched to.
func (reg *Registry) Find(method, path string) *Route {
	for _, route := range reg.Routes {
		if route.Method == method && route.Path == path {
			return route
		}
	}
	return nil
}

func joinPath(base, path string) string {
	if path == "" {
		return base
	}
	return strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(path, "/")
}

// nameOf is the handler's function name, such as kam/internal/core/board.Handlers.Board-fm.
func nameOf(handler gin.HandlerFunc) string {
	if fn := runtime.FuncForPC(reflect.ValueOf(handler).Pointer()); fn != nil {
		return fn.Name()
	}
	return ""
}

// tagOf is the area of a handler: its package below internal/core, such as board.
func tagOf(name string) string {
	name = strings.TrimPrefix(name, product.Module+"/internal/")
	name = strings.TrimPrefix(name, "core/")
	if i := strings.IndexAny(name, "./"); i > 0 {
		return name[:i]
	}
	return product.Name
}
