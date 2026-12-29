package core

import (
	"path"
	"reflect"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/core/base"
	"kam/internal/core/codehosts"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"

	"github.com/gin-gonic/gin"
)

// The addresses that providers add with provider.Addressed, each provider's once whatever the number of its points, in
// the order of integrations/all. Each is in the area of the first of its points with controllers in core, such as
// codehosts, or of the provider itself where none has, such as a chat service on the chat point. Each is declared like every
// other route.

// areas are the areas of the routes of a point's providers, for the points that have controllers in core.
var areas = map[string]string{
	codehost.Families.Name: path.Base(reflect.TypeFor[codehosts.Handlers]().PkgPath()),
}

func area(p provider.Provider) string {
	for _, point := range p.About().Points {
		if one, ok := areas[point]; ok {
			return one
		}
	}
	return p.Kind()
}

func (s controllers) providerHooks(root *spec.Group) {
	hooks := root.Group("/api/webhooks")
	for _, p := range addressed() {
		p.Hooks(s.plug(p), group{hooks, area(p), true}, helpers{})
	}
}

// providerRoutes adds the settings of the providers, for who may manage integrations, and a person's own account there,
// for anyone signed in.
func (s controllers) providerRoutes(scoped *spec.Group) {
	for _, p := range addressed() {
		at := provider.Addresses{
			Personal: group{scoped.Group("/integrations/" + p.Kind() + "/account"), area(p), false},
			Settings: group{scoped.Group("/integrations", middleware.Need("integrations.manage")).Group("/" + p.Kind()), area(p), false},
			Web:      helpers{},
		}
		p.Routes(s.plug(p), at)
	}
}

// providerItemRoutes adds what the providers show of one work item, below its address. They are among the project
// routes, with their middleware.
func (s controllers) providerItemRoutes(projects *spec.Group) {
	for _, p := range addressed() {
		p.ItemRoutes(s.plug(p), group{projects.Group("/projects/:key/items/:item"), area(p), false}, helpers{})
	}
}

type addressedProvider interface {
	provider.Provider
	provider.Addressed
}

func addressed() []addressedProvider {
	var found []addressedProvider
	for _, p := range provider.Registered() {
		if one, ok := p.(addressedProvider); ok {
			found = append(found, one)
		}
	}
	return found
}

type group struct {
	g      *spec.Group
	area   string
	signed bool
}

func (g group) Group(path string) provider.Routes {
	return group{g.g.Group(path), g.area, g.signed}
}

func (g group) GET(path string, handler gin.HandlerFunc) provider.Route {
	return g.declare(g.g.GET(path, handler))
}

func (g group) POST(path string, handler gin.HandlerFunc) provider.Route {
	return g.declare(g.g.POST(path, handler))
}

func (g group) declare(r *spec.Route) provider.Route {
	r.In(g.area)
	if g.signed {
		r.Is(base.Signed)
	}
	return route{r}
}

type route struct{ r *spec.Route }

func (r route) Says(summary string) provider.Route         { r.r.Says(summary); return r }
func (r route) Reads(body any) provider.Route              { r.r.Reads(body); return r }
func (r route) ReadsRaw(contentType string) provider.Route { r.r.ReadsRaw(contentType); return r }
func (r route) Query(query any) provider.Route             { r.r.Query(query); return r }
func (r route) Returns(status int, answer any) provider.Route {
	r.r.Returns(status, answer)
	return r
}
func (r route) Raw(status int, contentType string) provider.Route {
	r.r.Raw(status, contentType)
	return r
}
func (r route) Redirects(status int) provider.Route     { r.r.Redirects(status); return r }
func (r route) Problems(statuses ...int) provider.Route { r.r.Problems(statuses...); return r }
func (r route) Named(name string) provider.Route        { r.r.Named(name); return r }
func (r route) Comments() provider.Route                { r.r.Is(base.Commenting); return r }

type helpers struct{}

func (helpers) Me(c *gin.Context) provider.Person { return provider.Person{ID: base.Me(c).ID} }

func (helpers) Problem(c *gin.Context, status int, detail string, extras ...map[string]any) {
	more := make([]base.Extra, len(extras))
	for i, extra := range extras {
		more[i] = extra
	}
	base.Status(c, status, detail, more...)
}

func (helpers) Read(c *gin.Context, v any, limit int64) ([]provider.FieldError, bool) {
	problems, ok := base.Read(c, v, limit)
	found := make([]provider.FieldError, len(problems))
	for i, one := range problems {
		found[i] = provider.FieldError{Pointer: one.Pointer, Detail: one.Detail}
	}
	return found, ok
}

func (helpers) Refuse(c *gin.Context, problems ...provider.FieldError) bool {
	found := make([]base.FieldError, len(problems))
	for i, one := range problems {
		found[i] = base.FieldError{Pointer: one.Pointer, Detail: one.Detail}
	}
	return base.Refuse(c, found...)
}

func (helpers) Checked(c *gin.Context, v any) bool { return base.Checked(c, v) }

func (helpers) LinkState(state, from string) string { return base.LinkState(state, from) }

func (helpers) LinkReturn(state, page string) string { return base.LinkReturn(state, page) }
