package settings

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/auth"
	"kam/internal/core/access"
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/settings/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The settings pages. What someone can open there depends on the permissions in their role.

// RenameKam changes the name that people see at the top.
func (s Handlers) RenameKam(c *gin.Context) {
	var input RenameKamInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if !support.ValidName(input.Name) {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Enter a name."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if s.SettingsChange(c, "Changed the name of this "+product.Name, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return input.Name, q.RenameInstance(ctx, input.Name)
	}) {
		c.Status(204)
	}
}

func (s Handlers) ListProviders(c *gin.Context) {
	rows, err := s.Queries.SignInProviders(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	providers := make([]SignInProvider, len(rows))
	for i, p := range rows {
		providers[i] = SignInProvider{ID: p.ID, Kind: p.Kind, OnlyFrom: p.OnlyFrom, Name: p.Name, Issuer: p.Issuer, ClientID: p.ClientID, HasSecret: p.HasSecret, Scopes: p.Scopes, RolesPath: p.RolesPath, Enabled: p.Enabled, SyncRoles: p.SyncRoles, SyncName: p.SyncName, SignOutThere: p.SignOutThere, FollowSession: p.FollowSession, RequiredRoles: p.RequiredRoles, CreatePeople: p.CreatePeople, People: p.People, Roles: base.Raw[[]ProviderRole](p.Roles)}
		if family, _ := auth.Lookup(p.Kind); family.OpenID {
			providers[i].BackChannelURL = s.Accounts.BackChannelURL(p.ID)
		}
	}
	back := map[string]string{}
	for _, kind := range auth.Kinds() {
		back[kind] = s.Origin + accounts.SignInPath(kind) + "/callback"
	}
	c.JSON(200, ListProvidersAnswer{Providers: providers, RedirectURLs: back})
}

func (s Handlers) SaveProvider(c *gin.Context) {
	var input SaveProviderInput
	action, id := "Added a sign-in method", uuid.Nil
	if c.Param("provider") != "" {
		var ok bool
		if id, ok = base.SettingsID(c, "provider"); !ok {
			return
		}
	}
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	for _, text := range []*string{&input.Name, &input.Issuer, &input.ClientID, &input.Secret, &input.RolesPath} {
		*text = strings.TrimSpace(*text)
	}
	if input.Name == "" || len(input.Name) > 60 {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Enter a name of up to 60 characters."})
	}
	if input.ClientID == "" {
		problems = append(problems, base.FieldError{Pointer: "#/clientId", Detail: "Enter a client ID."})
	}
	// An account without a role could do nothing, so creating accounts needs a role for them.
	if input.CreatePeople && len(input.Roles) == 0 {
		problems = append(problems, base.FieldError{Pointer: "#/roles", Detail: "Create accounts needs a role: add a row to the role table, or choose a default role."})
	}
	if id != uuid.Nil {
		row, err := accounts.ProviderByID(c.Request.Context(), s.DB, id)
		if err != nil {
			base.SettingsError(c, err)
			return
		}
		// People are connected to what it is, so that stays.
		action, input.Kind = "Changed a sign-in method", row.Kind
		if input.SyncRoles == nil {
			input.SyncRoles = &row.SyncRoles
		}
	}
	if input.Kind == "" {
		input.Kind = auth.Kinds()[0]
	}
	family, known := auth.Lookup(input.Kind)
	if known {
		settings := auth.Settings{OnlyFrom: input.OnlyFrom, Issuer: input.Issuer, Scopes: input.Scopes, RolesPath: input.RolesPath, Roles: len(input.Roles)}
		if problem := family.Settle(&settings); problem != "" {
			problems = append(problems, base.FieldError{Pointer: "#/onlyFrom", Detail: problem})
		}
		input.OnlyFrom, input.Issuer, input.Scopes, input.RolesPath = settings.OnlyFrom, settings.Issuer, settings.Scopes, settings.RolesPath
		// Where people are at the provider is read in lower case, unless an admin set up the provider.
		for i := range input.Roles {
			if !family.OpenID {
				input.Roles[i].Value = strings.ToLower(input.Roles[i].Value)
			}
		}
	} else {
		problems = append(problems, base.FieldError{Pointer: "#/kind", Detail: "Use one of: " + strings.Join(auth.Kinds(), ", ") + "."})
	}
	if input.SyncRoles == nil {
		input.SyncRoles = &family.OpenID
	}
	if err := auth.Issuer(input.Issuer); err != nil && known {
		problems = append(problems, base.FieldError{Pointer: "#/issuer", Detail: "Check the address: " + err.Error() + "."})
	}
	if err := auth.CheckRolesPath(input.RolesPath); err != nil {
		problems = append(problems, base.FieldError{Pointer: "#/rolesPath", Detail: "Check where the roles are: " + err.Error() + "."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if s.SettingsChange(c, action, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if id == uuid.Nil {
			var err error
			if id, err = accounts.CreateProvider(ctx, tx, accounts.CreateProviderParams{Kind: input.Kind, Name: input.Name, Issuer: input.Issuer, ClientID: input.ClientID, SyncRoles: *input.SyncRoles}); err != nil {
				return "", err
			}
		}
		change := accounts.ChangeProviderParams{ID: id, OnlyFrom: input.OnlyFrom, Name: input.Name, Issuer: input.Issuer, ClientID: input.ClientID, Scopes: input.Scopes, RolesPath: input.RolesPath,
			Enabled: input.Enabled, CreatePeople: input.CreatePeople, SyncRoles: *input.SyncRoles,
			SyncName: input.SyncName, SignOutThere: input.SignOutThere && family.OpenID,
			FollowSession: input.FollowSession && family.OpenID, RequiredRoles: []string{}}
		for _, role := range input.RequiredRoles {
			if role == access.RootRole || slices.Contains(change.RequiredRoles, role) {
				continue
			}
			if _, err := s.Shared().WithTx(tx).RolePermissions(ctx, shared.RolePermissionsParams{Kind: "instance", ID: role}); errors.Is(err, pgx.ErrNoRows) {
				return "", support.Kept("Choose roles that exist.")
			} else if err != nil {
				return "", err
			}
			change.RequiredRoles = append(change.RequiredRoles, role)
		}
		if input.Secret != "" {
			change.SealedSecret = s.IntegrationCipher.Seal(nil, nil, []byte(input.Secret), accounts.SecretScope(id))
		}
		changed, err := accounts.ChangeProvider(ctx, tx, change)
		if err == nil && changed == 0 {
			err = pgx.ErrNoRows
		}
		if err != nil {
			return "", err
		}
		if err := q.ClearProviderRoles(ctx, id); err != nil {
			return "", err
		}
		for i, row := range input.Roles {
			if err := accounts.AddProviderRole(ctx, tx, accounts.AddProviderRoleParams{ProviderID: id, Value: strings.TrimSpace(row.Value), Role: row.Role, Position: int32(i)}); err != nil {
				return "", err
			}
		}
		return input.Name, accounts.KeepsSignIn(ctx, tx)
	}) {
		if c.Param("provider") == "" {
			base.Created(c, "/api/settings/providers", SaveProviderAnswer{ID: id})
		} else {
			c.JSON(200, SaveProviderAnswer{ID: id})
		}
	}
}

// TestProvider reads the provider's public description, without signing anyone in.
func (s Handlers) TestProvider(c *gin.Context) {
	id, ok := base.SettingsID(c, "provider")
	if !ok {
		return
	}
	row, err := accounts.ProviderByID(c.Request.Context(), s.DB, id)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	config, err := s.Accounts.ProviderConfig(row)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	method, err := auth.Open(c.Request.Context(), config)
	if checks, ok := method.(interface{ Check(context.Context) error }); ok && err == nil {
		err = checks.Check(c.Request.Context())
	}
	if errors.Is(err, auth.ErrClient) {
		base.Problem(c, base.Upstream, "The provider does not accept this client ID and secret. Copy both again.")
		return
	}
	if err != nil {
		log.Printf("Test of sign-in provider %s failed: %v", id, err)
		s.NoteError(c.Request.Context(), "sign-in:"+id.String(), "Testing the provider", err)
		base.Problem(c, base.Upstream, product.Name+" could not read the provider’s settings. Check the address, and that this server can reach it.")
		return
	}
	c.Status(204)
}

func (s Handlers) RemoveProvider(c *gin.Context) {
	id, ok := base.SettingsID(c, "provider")
	if !ok {
		return
	}
	if s.SettingsChange(c, "Removed a sign-in method", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		name, err := q.RemoveProvider(ctx, id)
		if err == nil {
			err = accounts.KeepsSignIn(ctx, tx)
		}
		return name, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) ShowRules(c *gin.Context) {
	settings, err := s.Shared().InstanceSettings(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, ShowRulesAnswer{PasswordLogin: settings.PasswordLogin, TwoStepRequired: settings.TwoStepRequired, RootTwoStep: settings.RootTwoStep, Mcp: settings.Mcp, OwnApps: settings.OwnApps, CalendarLinks: settings.CalendarLinks, StepApp: settings.StepApp, StepPasskey: settings.StepPasskey, StepEmail: settings.StepEmail, PasskeysWork: s.Accounts.PasskeysWork(), EmailWorks: s.Email != nil})
}

func (s Handlers) SaveRules(c *gin.Context) {
	var input SaveRulesInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Changed the rules", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		// What was on already may stay, so that other rules can change after email or the address went away.
		before, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		if err != nil {
			return "", err
		}
		if err := q.SetRules(ctx, queries.SetRulesParams{PasswordLogin: input.PasswordLogin, TwoStepRequired: input.TwoStepRequired, RootTwoStep: input.RootTwoStep,
			StepApp: input.StepApp, StepPasskey: input.StepPasskey, StepEmail: input.StepEmail, Mcp: input.Mcp, OwnApps: input.OwnApps, CalendarLinks: input.CalendarLinks}); err != nil {
			return "", err
		}
		settings, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		if err != nil {
			return "", err
		}
		switch {
		case !settings.StepApp && !settings.StepPasskey && !settings.StepEmail:
			return "", support.Kept("At least one second step has to stay on.")
		case settings.StepPasskey && !before.StepPasskey && !s.Accounts.PasskeysWork():
			return "", support.Kept("Passkeys need a name with HTTPS as the address of " + product.Name + ", or localhost. They do not work with a number such as 127.0.0.1.")
		case settings.StepEmail && !before.StepEmail && s.Email == nil:
			return "", support.Kept("Email is not set up on this server.")
		}
		var ways []string
		for _, way := range []struct {
			on   bool
			name string
		}{{settings.StepApp, "app"}, {settings.StepPasskey, "passkey"}, {settings.StepEmail, "email"}} {
			if way.on {
				ways = append(ways, way.name)
			}
		}
		password, twoStep := "off", "optional"
		if input.PasswordLogin {
			password = "on"
		}
		if input.TwoStepRequired {
			twoStep = "required"
		}
		if settings.RootTwoStep {
			twoStep += ", required for Root"
		} else {
			twoStep += ", optional for Root"
		}
		onOff := map[bool]string{true: "on", false: "off"}
		return "Passwords " + password + " · Two-step sign-in " + twoStep + " (" + strings.Join(ways, ", ") + ")" + " · MCP " + onOff[settings.Mcp] + " · OAuth apps " + onOff[settings.OwnApps] + " · Calendar links " + onOff[settings.CalendarLinks], accounts.KeepsSignIn(ctx, tx)
	}) {
		c.Status(204)
	}
}

func (s Handlers) ShowHistory(c *gin.Context) {
	before, ok := base.NumberCursor(c)
	if !ok {
		return
	}
	rows, err := s.Queries.InstanceHistory(c.Request.Context(), before)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	next := ""
	if len(rows) == 200 {
		next = base.NextNumber(true, rows[len(rows)-1].ID)
	}
	base.List(c, rows, next)
}

// RenameKamInput is what RenameKam reads.
type RenameKamInput struct {
	Name string `json:"name,omitempty" check:"required,max=120"`
}

// SaveProviderInput is what SaveProvider reads.
type SaveProviderInput struct {
	Kind      string `json:"kind,omitempty" check:"max=65536" doc:"oidc (when empty), google or github. A change keeps the kind."`
	OnlyFrom  string `json:"onlyFrom,omitempty" check:"max=65536" doc:"Up to 50 domains (Google) or organizations (GitHub), separated by spaces."`
	Name      string `json:"name,omitempty" check:"required,max=60" doc:"Up to 60 bytes once trimmed."`
	Issuer    string `json:"issuer,omitempty" check:"max=65536"`
	ClientID  string `json:"clientId,omitempty" check:"required,max=65536"`
	Secret    string `json:"secret,omitempty" check:"max=65536"`
	Scopes    string `json:"scopes,omitempty" check:"max=65536"`
	RolesPath string `json:"rolesPath,omitempty" check:"max=65536"`
	// Without a choice, OpenID Connect syncs roles and Google and GitHub do not.
	SyncRoles     *bool `json:"syncRoles,omitempty"`
	Enabled       bool  `json:"enabled,omitempty"`
	CreatePeople  bool  `json:"createPeople,omitempty"`
	SyncName      bool  `json:"syncName,omitempty"`
	SignOutThere  bool  `json:"signOutThere,omitempty"`
	FollowSession bool  `json:"followSession,omitempty"`
	// The roles that have to link this provider before they can use kam. Root never has to.
	RequiredRoles []string       `json:"requiredRoles,omitempty" check:"max=1000"`
	Roles         []ProviderRole `json:"roles,omitempty" check:"max=200"`
}

// SignInProvider is a sign-in provider as root sees it. The secret is never shown, only whether there is one.
type SignInProvider struct {
	// BackChannelURL is where the provider tells that someone signed out there. Only OpenID Connect.
	BackChannelURL string `json:"backChannelUrl,omitempty"`
	ClientID       string `json:"clientId"`
	CreatePeople   bool   `json:"createPeople"`
	Enabled        bool   `json:"enabled"`
	// FollowSession: the session follows the provider's, renewed with it and ended when it ends. Only OpenID Connect.
	FollowSession bool      `json:"followSession"`
	HasSecret     bool      `json:"hasSecret"`
	ID            uuid.UUID `json:"id"`
	Issuer        string    `json:"issuer"`
	Kind          string    `json:"kind" enum:"@signin"`
	Name          string    `json:"name"`
	// OnlyFrom is the domains at Google or organizations at GitHub, separated by spaces.
	OnlyFrom string `json:"onlyFrom"`
	People   int32  `json:"people"`
	// RequiredRoles link it before they can use kam. Root never has to.
	RequiredRoles []string                 `json:"requiredRoles"`
	Roles         base.Raw[[]ProviderRole] `json:"roles"`
	RolesPath     string                   `json:"rolesPath"`
	Scopes        string                   `json:"scopes"`
	// SignOutThere: signing out of kam signs out at the provider as well. Only OpenID Connect.
	SignOutThere bool `json:"signOutThere"`
	// SyncName: the name from the provider replaces the one in kam at every sign-in.
	SyncName bool `json:"syncName"`
	// SyncRoles: the role table decides at every sign-in, not only for people without a role.
	SyncRoles bool `json:"syncRoles"`
}

// ListProvidersAnswer is the sign-in providers, and the address each kind of provider sends people back to.
type ListProvidersAnswer struct {
	Providers    []SignInProvider  `json:"providers"`
	RedirectURLs map[string]string `json:"redirectUrls"`
}

// ProviderRole gives a role to people whose provider sends this value.
type ProviderRole struct {
	Value string `json:"value" check:"max=65536"`
	Role  string `json:"role" check:"max=65536"`
}

// SaveProviderAnswer is what SaveProvider answers.
type SaveProviderAnswer struct {
	ID uuid.UUID `json:"id"`
}

// SaveRulesInput is what SaveRules reads.
type SaveRulesInput struct {
	PasswordLogin   bool `json:"passwordLogin,omitempty"`
	TwoStepRequired bool `json:"twoStepRequired,omitempty"`
	// Stays as it is when a request leaves it out.
	RootTwoStep   *bool `json:"rootTwoStep,omitempty"`
	StepApp       *bool `json:"stepApp,omitempty"`
	StepPasskey   *bool `json:"stepPasskey,omitempty"`
	StepEmail     *bool `json:"stepEmail,omitempty"`
	Mcp           *bool `json:"mcp,omitempty"`
	OwnApps       *bool `json:"ownApps,omitempty"`
	CalendarLinks *bool `json:"calendarLinks,omitempty"`
}

// ShowRulesAnswer is how people may sign in, and whether passkeys and email work here.
type ShowRulesAnswer struct {
	CalendarLinks   bool `json:"calendarLinks"`
	EmailWorks      bool `json:"emailWorks"`
	Mcp             bool `json:"mcp"`
	OwnApps         bool `json:"ownApps"`
	PasskeysWork    bool `json:"passkeysWork"`
	PasswordLogin   bool `json:"passwordLogin"`
	RootTwoStep     bool `json:"rootTwoStep"`
	StepApp         bool `json:"stepApp"`
	StepEmail       bool `json:"stepEmail"`
	StepPasskey     bool `json:"stepPasskey"`
	TwoStepRequired bool `json:"twoStepRequired"`
}
