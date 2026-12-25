package middleware

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"kam/internal/core/app"
	shared "kam/internal/core/app/queries"
	"kam/internal/core/base"
	"kam/internal/platform/product"

	"kam/internal/core/accounts/keys"
	"kam/internal/core/accounts/oauth"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// RequireSession lets in the web app by its cookie, and any other app by its token in the Authorization header.
func (s Middleware) RequireSession(c *gin.Context) {
	header := c.GetHeader("Authorization")
	token, web := "", header == ""
	if web && c.FullPath() == oauth.MCPPath {
		// Only for apps. A cookie must never be enough here, because other sites may call it.
	} else if web {
		token, _ = c.Cookie(product.Name + "_access")
	} else if kind, value, _ := strings.Cut(header, " "); strings.EqualFold(kind, "Bearer") {
		token = strings.TrimSpace(value)
	}
	if !web && keys.IsKey(token) {
		s.keySession(c, token)
		return
	}
	person, err := s.Shared().SessionPerson(c.Request.Context(), shared.SessionPersonParams{TokenHash: support.Digest(token), Web: web})
	if errors.Is(err, pgx.ErrNoRows) {
		if web && c.Request.Method == http.MethodGet && hasWebCookie(c) {
			// Pictures, downloads, live updates and links from other sites cannot renew by themselves.
			c.Redirect(http.StatusFound, oauth.OAuthPath+"/continue?to="+url.QueryEscape(c.Request.URL.RequestURI()))
			c.Abort()
			return
		}
		challenge := `Bearer resource_metadata="` + s.Origin + oauth.ResourcePath + `"`
		if c.FullPath() == oauth.MCPPath {
			challenge = `Bearer resource_metadata="` + s.Origin + oauth.ResourcePath + oauth.MCPPath + `", scope="read write"`
		}
		if !web {
			challenge += `, error="invalid_token"`
		}
		c.Header("WWW-Authenticate", challenge)
		base.Problem(c, base.Unauthorized, "")
		return
	}
	if err != nil {
		log.Printf("A session could not be checked: %v", err)
		base.Problem(c, base.Internal, "")
		return
	}
	if !web {
		refuse := func(about string) { base.Problem(c, base.Forbidden, about) }
		// The role counts as it is now, so an app loses what its person loses.
		person.Rights = oauth.Counts(person.Rights, person.Permissions)
		if person.Stopped {
			refuse(oauth.StoppedApp)
			return
		}
		if c.FullPath() == oauth.MCPPath {
			settings, err := s.Shared().InstanceSettings(c.Request.Context())
			if err != nil {
				log.Printf("The rules could not be read: %v", err)
				base.Problem(c, base.Internal, "")
				return
			}
			if problem := oauth.MCPProblem(settings.Mcp, person.Permissions); problem != "" {
				refuse(problem)
				return
			}
		} else if person.OnlyMcp {
			refuse("This access is only for MCP.")
			return
		} else if rights, open := oauth.Needed(c.Request.Method, c.FullPath(), base.Flagged(c, base.Commenting)); !open {
			refuse("Apps cannot use this part of " + product.Name + ".")
			return
		} else if missing := slices.IndexFunc(rights, func(one string) bool { return !slices.Contains(person.Rights, one) }); missing >= 0 {
			c.Header("WWW-Authenticate", `Bearer error="insufficient_scope"`)
			refuse("This app may not do this. It needs the permission " + rights[missing] + ", and the role of the person has to allow it.")
			return
		}
	}
	if person.MustLink && !base.Flagged(c, base.BeforeLinking) {
		base.Problem(c, base.Forbidden, "Link the required sign-in providers first, under Sign-in and security.", base.Extra{"mustLink": true})
		return
	}
	base.SetPerson(c, app.Person(person))
	c.Next()
}

func hasWebCookie(c *gin.Context) bool {
	for _, name := range []string{product.Name + "_access", product.Name + "_session"} {
		if value, err := c.Cookie(name); err == nil && value != "" {
			return true
		}
	}
	return false
}

// keySession lets in a machine account by its API key. What it may do is what its role allows, in the parts of kam that
// apps may use.
func (s Middleware) keySession(c *gin.Context, key string) {
	person, err := s.KeyPerson(c.Request.Context(), key)
	if errors.Is(err, app.ErrInvalidKey) {
		c.Header("WWW-Authenticate", `Bearer error="invalid_token"`)
		base.Problem(c, base.Unauthorized, "Invalid key.")
		return
	}
	if err != nil {
		log.Printf("A key could not be checked: %v", err)
		base.Problem(c, base.Internal, "")
		return
	}
	if c.FullPath() == oauth.MCPPath {
		settings, err := s.Shared().InstanceSettings(c.Request.Context())
		if err != nil {
			log.Printf("The rules could not be read: %v", err)
			base.Problem(c, base.Internal, "")
			return
		}
		if problem := oauth.MCPProblem(settings.Mcp, person.Permissions); problem != "" {
			base.Problem(c, base.Forbidden, problem)
			return
		}
	} else if _, open := oauth.Needed(c.Request.Method, c.FullPath(), base.Flagged(c, base.Commenting)); !open {
		base.Problem(c, base.Forbidden, "Apps cannot use this part of "+product.Name+".")
		return
	}
	base.SetPerson(c, person)
	c.Next()
}
