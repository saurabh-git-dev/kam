package apps

import (
	"context"
	"strings"

	"kam/internal/core/access"
	"kam/internal/core/accounts"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/apps/queries"
	"kam/internal/core/base"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Apps that people add for themselves. Only the owner signs in with one, changes it, or gets a secret for it.

func (s Handlers) OwnApps(c *gin.Context) {
	ctx, me := c.Request.Context(), base.Me(c)
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	rows, err := s.Queries.OwnApps(ctx, me.ID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	may := access.Can(me.Permissions, oauth.CreateApps)
	problem := ""
	if !settings.OwnApps {
		problem = "OAuth apps are switched off in this " + product.Name + "."
	} else if !may {
		problem = "Your role does not allow OAuth apps."
	}
	apps := make([]OwnApp, len(rows))
	for i, a := range rows {
		apps[i] = OwnApp{ID: a.ID, Name: a.Name, Redirects: a.Redirects, Rights: a.Rights, Secrets: a.Secrets, CreatedAt: a.CreatedAt, UsedAt: a.UsedAt}
	}
	has, err := s.OAuth.Has(c.Request.Context(), me)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, OwnAppsAnswer{Apps: apps, Can: oauth.Offered(access.OAuthGrantable, has), McpProblem: oauth.MCPProblem(settings.Mcp, me.Permissions), Problem: problem})
}

func (s Handlers) SaveOwnApp(c *gin.Context) {
	var input SaveOwnAppInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if !support.ValidName(input.Name) {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Enter a name."})
	}
	if !oauth.ValidRedirects(input.Redirects) {
		problems = append(problems, base.FieldError{Pointer: "#/redirects", Detail: "Enter at least one full address that people return to, such as https://app.example.org/callback. Only an app on the person’s own computer can use http."})
	}
	me := base.Me(c)
	has, err := s.OAuth.Has(c.Request.Context(), me)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if !oauth.ValidRights(input.Rights, oauth.Offered(access.OAuthGrantable, has)) {
		problems = append(problems, base.FieldError{Pointer: "#/rights", Detail: "Choose at least one thing that the app may do, of what you may do yourself."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if input.ID != "" {
		if s.SettingsChange(c, "Changed an app", func(ctx context.Context, tx pgx.Tx) (string, error) {
			q := s.Queries.WithTx(tx)
			if _, err := q.OwnApp(ctx, queries.OwnAppParams{ID: input.ID, Owner: me.ID}); err != nil {
				return "", err
			}
			_, err := accounts.ChangeApp(ctx, tx, accounts.ChangeAppParams{ID: input.ID, Kind: "registered", Name: input.Name, Redirects: input.Redirects, Rights: input.Rights})
			return input.Name + " · " + input.ID, err
		}) {
			c.Status(204)
		}
		return
	}
	id, secret := oauth.NewAppID(input.Name), ""
	if s.SettingsChange(c, "Added an app", func(ctx context.Context, tx pgx.Tx) (string, error) {
		settings, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		if err != nil {
			return "", err
		}
		if !settings.OwnApps {
			return "", support.Kept("OAuth apps are switched off in this " + product.Name + ".")
		}
		if err := accounts.CreateApp(ctx, tx, accounts.CreateAppParams{ID: id, Kind: "registered", Name: input.Name, Redirects: input.Redirects, Rights: input.Rights, CreatedBy: me.Name, Owner: support.Maybe(me.ID)}); err != nil {
			return "", err
		}
		if input.Secret {
			if secret, err = oauth.NewSecret(ctx, tx, id, true); err != nil {
				return "", err
			}
		}
		return input.Name + " · " + id, nil
	}) {
		base.Created(c, "/api/own-apps", AppSecret{ID: id, Secret: secret})
	}
}

func (s Handlers) NewOwnSecret(c *gin.Context) {
	var input NewOwnSecretInput
	if !base.Bind(c, &input) {
		return
	}
	action := "Made a new app secret"
	if input.Now {
		action = "Made a new app secret and stopped the old one"
	}
	var secret string
	if s.SettingsChange(c, action, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if _, err := q.OwnApp(ctx, queries.OwnAppParams{ID: input.ID, Owner: base.Me(c).ID}); err != nil {
			return "", err
		}
		name, err := q.AppWithSecret(ctx, input.ID)
		if err == nil {
			secret, err = oauth.NewSecret(ctx, tx, input.ID, input.Now)
		}
		return name + " · " + input.ID, err
	}) {
		c.JSON(200, AppSecret{ID: input.ID, Secret: secret})
	}
}

// RemoveOwnApp works without the permission to add apps, so someone can always clean up.
func (s Handlers) RemoveOwnApp(c *gin.Context) {
	var input RemoveOwnAppInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Removed an app", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if _, err := q.OwnApp(ctx, queries.OwnAppParams{ID: input.ID, Owner: base.Me(c).ID}); err != nil {
			return "", err
		}
		name, err := accounts.RemoveApp(ctx, tx, accounts.RemoveAppParams{ID: input.ID, Kind: "registered"})
		return name + " · " + input.ID, err
	}) {
		c.Status(204)
	}
}

// SaveOwnAppInput is what SaveOwnApp reads.
type SaveOwnAppInput struct {
	ID        string   `json:"id,omitempty" check:"max=4000" doc:"Only when changing one."`
	Name      string   `json:"name,omitempty" check:"required,max=120"`
	Redirects []string `json:"redirects,omitempty" check:"required,max=20" doc:"Full addresses; http only for an app on the person’s own computer."`
	Rights    []string `json:"rights,omitempty" check:"required,max=6" enum:"project.read,items.write,comments.write,wiki.read,wiki.write,mcp.use" doc:"Each at most once."`
	Secret    bool     `json:"secret,omitempty"`
}

// NewOwnSecretInput is what NewOwnSecret reads.
type NewOwnSecretInput struct {
	ID  string `json:"id,omitempty" check:"max=4000"`
	Now bool   `json:"now,omitempty"`
}

// RemoveOwnAppInput is what RemoveOwnApp reads.
type RemoveOwnAppInput struct {
	ID string `json:"id,omitempty" check:"max=4000"`
}

// OwnApp is an OAuth app someone made for themselves.
type OwnApp struct {
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Redirects []string           `json:"redirects"`
	Rights    []string           `json:"rights"`
	Secrets   int32              `json:"secrets"`
	UsedAt    pgtype.Timestamptz `json:"usedAt"`
}

// OwnAppsAnswer is someone's own apps, and why they may not make more or connect AI tools, when they may not.
type OwnAppsAnswer struct {
	Apps []OwnApp `json:"apps"`
	// Can are what the person may put on an app of their own: what they have of the allow-list.
	Can        []string `json:"can"`
	McpProblem string   `json:"mcpProblem"`
	Problem    string   `json:"problem"`
}

// AppSecret is an app's new secret, shown once.
type AppSecret struct {
	ID     string `json:"id"`
	Secret string `json:"secret"`
}
