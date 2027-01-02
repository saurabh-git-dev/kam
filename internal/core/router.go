//go:build !kamslim

// Package core says which controller answers which address. Nothing else belongs here.
package core

import (
	"kam/internal/integrations/all"
	"path"
	"reflect"
	"runtime"
	"slices"

	"kam/internal/core/spec"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"kam/internal/contracts/points/auth"
	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/services"
	"kam/internal/platform/linkpreview"
	"kam/internal/platform/web"
)

// Handler answers every request. It works with a copy of the app, so later changes to a do not reach it.
func Handler(a app.App) http.Handler {
	router, _ := build(a)
	return router
}

func Describe() *spec.Registry {
	_, registry := build(app.App{})
	return registry
}

func build(a app.App) (*gin.Engine, *spec.Registry) {
	all.MustRegister()
	if a.Events == nil {
		a.Events = app.NewProjectEvents()
	}
	if a.Keys == nil {
		a.Keys = app.NewKeyCache()
	}
	a.Methods = &auth.Methods{}
	if a.Documents == nil {
		a.Documents = linkpreview.New().Document
	}
	router := gin.New()
	if err := router.SetTrustedProxies(a.TrustedProxies); err != nil {
		log.Printf("KAM_TRUSTED_PROXIES is not valid, so no proxy is trusted: %v", err)
		a.TrustedProxies = nil
		_ = router.SetTrustedProxies(nil)
	}
	s := newControllers(services.New(&a))
	// Every answer carries a request id, which is also in its problem and the server log.
	registry := &spec.Registry{Codes: problemCodes()}
	// A route that needs a right answers 403 to someone without it.
	registry.Refusing(runtime.FuncForPC(reflect.ValueOf(middleware.Need).Pointer()).Name()+".", 403)
	// Mark puts the route's flags on each request first, for the middleware after it. Answers are zipped outside the
	// others, so a problem written on a panic is zipped too and Check reads the answer as it was written.
	router.Use(registry.Mark(), base.RequestIDs(a.Origin), base.Compress(), gin.CustomRecovery(base.Recover), registry.Check())
	// Requests from providers are proven by their signature in each handler: their routes are base.Signed.
	router.Use(s.Middleware.Protect)
	root := spec.New(router, registry)
	root.GET("/api/health", s.Settings.Health).Returns(204, nil).Problems(503)
	root.GET("/api/ready", s.Settings.Ready).Returns(204, nil).Problems(503)
	s.providerHooks(root)
	s.CodeHosts.WebhookRoutes(root)
	s.publicRoutes(root)
	s.mcpRoutes(root)

	private := root.Group("/api", s.Middleware.RequireSession).Private()
	s.Accounts.Routes(private)
	s.Calendar.Routes(private)
	s.Apps.Routes(private)
	settings := private.Group("/settings")
	s.People.Routes(settings)
	s.Settings.Routes(settings)
	s.Bots.Routes(settings)
	s.Backups.Routes(settings)
	scoped := private.Group("/v1", s.Middleware.RequireRole)
	s.providerRoutes(scoped)
	s.CodeHosts.Routes(scoped)
	s.Settings.IntegrationRoutes(scoped)
	s.workspaceRoutes(scoped)
	// Last, because what they add to the group counts for everything after them.
	s.projectRoutes(scoped)
	scoped.GET("/openapi.json", registry.Serve).Raw(200, "application/json")

	router.NoRoute(func(c *gin.Context) {
		if target := loopbackRedirect(a.Origin, c.Request); target != "" {
			c.Redirect(http.StatusTemporaryRedirect, target)
			return
		}
		web.Serve(c.Writer, c.Request)
	})
	registry.Retag(areaOf)
	present(registry)
	return router, registry
}

func (s controllers) workspaceRoutes(scoped *spec.Group) {
	s.Notifications.Routes(scoped)
	s.Inbox.Routes(scoped)
	s.Wiki.Routes(scoped)
	s.Items.SearchRoutes(scoped)
	s.People.MarkedRoutes(scoped)
	s.People.PreferenceRoutes(scoped)
	s.Pilot.Routes(scoped)
	s.Reminders.Routes(scoped)
	s.AI.Routes(scoped)
	s.Webhooks.Routes(scoped)
	s.Projects.ChangeRoutes(scoped)
	s.Discussions.Routes(scoped)
}

// projectRoutes are under both addresses of a project. Their changes show on open boards.
func (s controllers) projectRoutes(g *spec.Group) {
	g.Use(s.Middleware.RefuseArchivedChanges, s.Middleware.NotifyWrites)
	s.providerItemRoutes(g)
	s.CodeHosts.ProjectRoutes(g)
	s.Discussions.ItemRoutes(g)
	s.Projects.Routes(g)
	s.Imports.Routes(g)
	s.Board.Routes(g)
	s.Items.Routes(g)
}

// areaOf is the controller package that has a method or function of this name, for handlers made by a call.
func areaOf(function string) string {
	for field := range reflect.TypeFor[controllers]().Fields() {
		controller := field.Type
		if _, ok := controller.MethodByName(function); ok {
			return path.Base(controller.PkgPath())
		}
	}
	return ""
}

func problemCodes() spec.ProblemCodes {
	var codes spec.ProblemCodes
	for _, k := range base.Kinds {
		if !slices.Contains(codes, k.Code) {
			codes = append(codes, k.Code)
		}
	}
	return codes
}

// loopbackRedirect sends localhost and 127.0.0.1 to whichever one is the configured origin.
// Sign-in and every other write are refused from any other origin.
func loopbackRedirect(origin string, r *http.Request) string {
	configured, err := url.Parse(origin)
	if err != nil || r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, "/api/") || r.Host == configured.Host {
		return ""
	}
	requested, err := url.Parse("//" + r.Host)
	loopback := []string{"localhost", "127.0.0.1", "::1"}
	if err != nil || requested.Port() != configured.Port() || !slices.Contains(loopback, requested.Hostname()) || !slices.Contains(loopback, configured.Hostname()) {
		return ""
	}
	return configured.Scheme + "://" + configured.Host + "/" + strings.TrimLeft(r.URL.RequestURI(), "/")
}
