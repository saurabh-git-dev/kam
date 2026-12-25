package core

import (
	"kam/internal/contracts/auth"
	"kam/internal/contracts/provider"
	"kam/internal/core/base"
	"slices"
	"testing"

	"kam/internal/core/accounts"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/codehosts"
	"kam/internal/core/mcp"

	"github.com/gin-gonic/gin"
)

func TestFlags(t *testing.T) {
	want := map[base.Flag][]string{
		base.OpenWhenArchived: {"/api/v1/projects/:key/archived", "/api/v1/projects/:key/delete", "/api/v1/projects/:key/items/:item/viewed", "/api/v1/projects/:key/items/:item/watch"},
		base.Personal:         {"/api/v1/projects/:key/views", "/api/v1/projects/:key/views/:id", "/api/v1/projects/:key/views/:id/remove", "/api/v1/projects/:key/views/chosen", "/api/v1/projects/:key/items/:item/viewed"},
		base.BeforeLinking:    {"/api/me", "/api/sign-in-providers", "/api/sign-in-providers/:provider/link"},
		base.AnyOrigin:        {oauth.OAuthPath + "/token", oauth.OAuthPath + "/revoke", oauth.MCPPath, mcp.UploadPath + ":token", mcp.DownloadPath + ":token"},
		base.Signed:           {codehosts.CodeHostWebhookPath, codehosts.CodeHostRepositoryWebhookPath},
	}
	all := Describe().Routes
	// The providers' webhooks, and their routes about an item that only post a comment, as each declares them.
	for _, p := range addressed() {
		hooks := &declared{"/api/webhooks", &[]*declaredRoute{}}
		p.Hooks(&provider.Plug{Kind: p.Kind()}, hooks, helpers{})
		want[base.Signed] = append(want[base.Signed], hooks.paths(false)...)
		item := &declared{"/api/v1/projects/:key/items/:item", &[]*declaredRoute{}}
		p.ItemRoutes(&provider.Plug{Kind: p.Kind()}, item, helpers{})
		want[base.Commenting] = append(want[base.Commenting], item.paths(true)...)
	}
	// The families of sign-in are known once Describe registered the providers.
	for _, kind := range auth.Kinds() {
		if family, _ := auth.Lookup(kind); family.OpenID {
			want[base.Signed] = append(want[base.Signed], accounts.BackChannelPath(kind))
		}
	}
	for flag, paths := range want {
		var got []string
		for _, route := range all {
			if route.Has(flag) && !slices.Contains(got, route.Path) {
				got = append(got, route.Path)
			}
		}
		// Every route at a listed path has the flag, whatever its method, as the lists matched paths alone.
		for _, route := range all {
			if slices.Contains(paths, route.Path) && !route.Has(flag) {
				t.Errorf("flag %d: %s %s is not marked", flag, route.Method, route.Path)
			}
		}
		slices.Sort(got)
		slices.Sort(paths)
		if !slices.Equal(got, paths) {
			t.Errorf("flag %d marks %v, want %v", flag, got, paths)
		}
	}
}

// declared records the routes that a provider declares, below at.
type declared struct {
	at     string
	routes *[]*declaredRoute
}

type declaredRoute struct {
	path     string
	comments bool
}

func (d *declared) paths(comments bool) []string {
	var paths []string
	for _, one := range *d.routes {
		if !comments || one.comments {
			paths = append(paths, one.path)
		}
	}
	return paths
}

func (d *declared) Group(path string) provider.Routes {
	return &declared{d.at + path, d.routes}
}

func (d *declared) GET(path string, _ gin.HandlerFunc) provider.Route { return d.add(path) }

func (d *declared) POST(path string, _ gin.HandlerFunc) provider.Route { return d.add(path) }

func (d *declared) add(path string) provider.Route {
	one := &declaredRoute{path: d.at + path}
	*d.routes = append(*d.routes, one)
	return one
}

func (r *declaredRoute) Says(string) provider.Route      { return r }
func (r *declaredRoute) Reads(any) provider.Route        { return r }
func (r *declaredRoute) ReadsRaw(string) provider.Route  { return r }
func (r *declaredRoute) Query(any) provider.Route        { return r }
func (r *declaredRoute) Returns(int, any) provider.Route { return r }
func (r *declaredRoute) Raw(int, string) provider.Route  { return r }
func (r *declaredRoute) Redirects(int) provider.Route    { return r }
func (r *declaredRoute) Problems(...int) provider.Route  { return r }
func (r *declaredRoute) Named(string) provider.Route     { return r }
func (r *declaredRoute) Comments() provider.Route        { r.comments = true; return r }
