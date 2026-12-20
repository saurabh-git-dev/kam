package apps

import (
	"errors"
	"log"
	"net/url"

	"kam/internal/core/access"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/apps/queries"
	"kam/internal/core/base"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// authorizationError answers with a problem to show, or with the way back to the app.
func (s Handlers) authorizationError(c *gin.Context, a oauth.Authorization, err error) {
	var page oauth.Shown
	var app oauth.SentBack
	switch {
	case errors.As(err, &page):
		base.Problem(c, base.BadRequest, string(page))
	case errors.As(err, &app):
		c.JSON(200, RedirectAnswer{Redirect: s.OAuth.AnswerTo(a, url.Values{"error": {app.Code}, "error_description": {app.About}})})
	default:
		log.Printf("An app could not be shown for approval: %v", err)
		base.Problem(c, base.Internal, product.Name+" could not open this. Try again.")
	}
}

func (s Handlers) ShowAuthorization(c *gin.Context) {
	a, err := s.OAuth.ReadAuthorization(c.Request.Context(), c.Request.URL.Query(), base.Me(c))
	if err != nil {
		s.authorizationError(c, a, err)
		return
	}
	to, _ := url.Parse(a.Redirect)
	c.JSON(200, ShowAuthorizationAnswer{Name: a.App.Name, From: oauth.AppHost(a.App.Kind, a.App.ID), To: to.Host, Local: oauth.LoopbackHost(to.Hostname()), Own: a.App.Owner.Valid, Agent: a.Agent, Can: a.Can})
}

func (s Handlers) ApproveApp(c *gin.Context) {
	var input ApproveAppInput
	problems, ok := base.Read(c, &input, 16<<10)
	if !ok {
		return
	}
	query, err := url.ParseQuery(input.Query)
	if err != nil {
		problems = append(problems, base.FieldError{Pointer: "#/query", Detail: "Use the query of the address that asked for approval."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	// Everything is checked again. What the page showed is no proof of what was asked.
	a, err := s.OAuth.ReadAuthorization(ctx, query, base.Me(c))
	if err == nil && !input.Allow {
		err = oauth.SentBack{Code: "access_denied", About: "The person did not approve."}
	}
	if err == nil && !oauth.ValidRights(input.Rights, a.Can) {
		err = oauth.Shown("Choose at least one thing that the app may do.")
	}
	if err != nil {
		s.authorizationError(c, a, err)
		return
	}
	code := support.Token()
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if a.App.Kind == "address" {
			if err := q.SaveAddressApp(ctx, queries.SaveAddressAppParams{ID: a.App.ID, Name: a.App.Name, Redirects: a.App.Redirects}); err != nil {
				return err
			}
		}
		person := base.Me(c)
		return q.AddOAuthCode(ctx, queries.AddOAuthCodeParams{CodeHash: support.Digest(code), AppID: a.App.ID, PersonID: person.ID, Rights: input.Rights, OnlyMcp: a.Agent, Redirect: a.Redirect, Challenge: a.Challenge})
	})
	if err != nil {
		s.authorizationError(c, a, err)
		return
	}
	c.JSON(200, RedirectAnswer{Redirect: s.OAuth.AnswerTo(a, url.Values{"code": {code}})})
}

// choices are what a person can allow an app that they connected, of what they have anywhere.
func choices(onlyMCP bool, kind string, appRights, has []string) []string {
	can := access.OAuthGrantable
	if onlyMCP {
		can = oauth.MCPRights
	}
	if kind != "address" {
		can = oauth.Both(can, appRights)
	}
	return oauth.Offered(can, has)
}

func (s Handlers) ConnectedApps(c *gin.Context) {
	ctx, me := c.Request.Context(), base.Me(c)
	rows, err := s.Queries.ConnectedApps(ctx, me.ID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	has, err := s.OAuth.Has(ctx, me)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	apps := make([]ConnectedApp, len(rows))
	for i, one := range rows {
		stopped := ""
		if one.OnlyMcp {
			stopped = oauth.MCPProblem(settings.Mcp, me.Permissions)
		}
		if stopped == "" && one.Stopped {
			stopped = oauth.StoppedApp
		}
		can := choices(one.OnlyMcp, one.Kind, one.AppRights, has)
		apps[i] = ConnectedApp{ID: one.ID, Name: one.Name, From: oauth.AppHost(one.Kind, one.AppID), Mcp: one.OnlyMcp, Rights: oauth.Both(one.Rights, can), Can: can, Stopped: stopped, CreatedAt: one.CreatedAt, UsedAt: one.UsedAt}
	}
	base.List(c, apps, "")
}

// ChangeConnectedApp counts from the next request of the app.
func (s Handlers) ChangeConnectedApp(c *gin.Context) {
	var input ChangeConnectedAppInput
	id, ok := base.SettingsID(c, "app")
	if !ok || !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	has, err := s.OAuth.Has(ctx, base.Me(c))
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	wrongRights := false
	if err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		app, err := q.ConnectedApp(ctx, queries.ConnectedAppParams{ID: id, PersonID: base.Me(c).ID})
		if err != nil {
			return err
		}
		if !oauth.ValidRights(input.Rights, choices(app.OnlyMcp, app.Kind, app.AppRights, has)) {
			wrongRights = true
			return support.Kept("Choose at least one thing that the app may do, or disconnect it.")
		}
		return q.SetGrantRights(ctx, queries.SetGrantRightsParams{ID: id, Rights: input.Rights})
	}); err != nil {
		if wrongRights {
			base.Refuse(c, base.FieldError{Pointer: "#/rights", Detail: "Choose only things that the app can do, each once."})
			return
		}
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) DisconnectApp(c *gin.Context) {
	id, ok := base.SettingsID(c, "app")
	if !ok {
		return
	}
	if _, err := s.Queries.DisconnectApp(c.Request.Context(), queries.DisconnectAppParams{ID: id, PersonID: base.Me(c).ID}); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

// ApproveAppInput is what ApproveApp reads.
type ApproveAppInput struct {
	Query  string   `json:"query,omitempty" check:"max=16000" doc:"The query of the address that asked for approval."`
	Allow  bool     `json:"allow,omitempty"`
	Rights []string `json:"rights,omitempty" check:"max=6" enum:"project.read,items.write,comments.write,wiki.read,wiki.write,mcp.use" doc:"At least one when allowing, each once, of what the app can ask for."`
}

// ChangeConnectedAppInput is what ChangeConnectedApp reads.
type ChangeConnectedAppInput struct {
	Rights []string `json:"rights,omitempty" check:"required,max=6" enum:"project.read,items.write,comments.write,wiki.read,wiki.write,mcp.use" doc:"Each once, of what the app can do."`
}

// RedirectAnswer is where the browser goes next: back to the app, with its code or an error.
type RedirectAnswer struct {
	Redirect string `json:"redirect"`
}

// ShowAuthorizationAnswer is what an app asks for, to show before someone approves it.
type ShowAuthorizationAnswer struct {
	Agent bool `json:"agent"`
	// Can are what the app asks for that the person has and an app may be given.
	Can   []string `json:"can"`
	From  string   `json:"from"`
	Local bool     `json:"local"`
	Name  string   `json:"name"`
	Own   bool     `json:"own"`
	To    string   `json:"to"`
}

// ConnectedApp is an app someone allowed to use kam for them, and what it may still do.
type ConnectedApp struct {
	Can       []string           `json:"can"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	From      string             `json:"from"`
	ID        uuid.UUID          `json:"id"`
	Mcp       bool               `json:"mcp"`
	Name      string             `json:"name"`
	Rights    []string           `json:"rights"`
	Stopped   string             `json:"stopped"`
	UsedAt    pgtype.Timestamptz `json:"usedAt"`
}
