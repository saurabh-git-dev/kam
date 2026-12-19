package pilot

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"kam/internal/core/access"
	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/outside"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) DescribeKam(c *gin.Context) {
	c.JSON(200, outside.Document(s.Origin+ConnectionDocument, s.Service.ConnectionCallback()))
}

func (s Handlers) Connections(c *gin.Context) {
	ctx := c.Request.Context()
	rows, err := s.Queries.PilotConnections(ctx, base.Me(c).ID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	choices, err := s.Queries.PilotConnectionChoices(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	who := map[string][]ConnectionChoice{"role": {}, "person": {}}
	for _, one := range choices {
		who[one.Kind] = append(who[one.Kind], ConnectionChoice{ID: one.ID, Name: one.Name})
	}
	list := make([]Connection, len(rows))
	for i, one := range rows {
		var tools []outside.Tool
		if err := json.Unmarshal(one.Tools, &tools); err != nil {
			base.SettingsError(c, err)
			return
		}
		kept, err := toolRoles(one.ToolRoles)
		if err != nil {
			base.SettingsError(c, err)
			return
		}
		shown := make([]ConnectionTool, len(tools))
		for j, t := range tools {
			shown[j] = ConnectionTool{Name: t.Name, Title: t.Title, About: t.About, Effect: t.Effect, Problem: t.Problem, On: t.On, Roles: kept[t.Name]}
			if shown[j].Roles == nil {
				shown[j].Roles = []string{}
			}
		}
		// Only the names. What a header holds is never shown again.
		names := []string{}
		headers, err := s.Service.ConnectionHeaders(ConnectionOf(one))
		if err != nil {
			log.Printf("The headers of another service could not be read (%s): %v", one.ID, err)
		}
		for _, header := range headers {
			names = append(names, header.Name)
		}
		list[i] = Connection{AllProjects: one.AllProjects, Enabled: one.Enabled, ForEveryone: one.ForEveryone, Headers: names, ID: one.ID, LoadedAt: one.LoadedAt,
			Name: one.Name, OwnApp: len(one.SealedApp) > 0, OwnForm: ReadOwnForm(one.OwnForm), People: one.AccessPeople, Projects: one.ProjectKeys,
			Roles: one.AccessRoles, Scopes: one.Scopes, SignIn: one.SignIn, SignedIn: len(one.SealedToken) > 0, Tools: shown, URL: one.Url}
	}
	c.JSON(200, ConnectionsAnswer{Callback: s.Service.ConnectionCallback(), Connections: list, People: who["person"], Roles: who["role"]})
}

func (s Handlers) OwnConnections(c *gin.Context) {
	rows, err := s.Queries.PilotConnections(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := []OwnConnection{}
	for _, one := range rows {
		usable, signedIn := one.Enabled && one.Allowed, len(one.SealedToken) > 0
		// Whoever signed in can always sign out again, also after losing access.
		if !PerPerson(one.SignIn) || !usable && !signedIn {
			continue
		}
		// An address can hold a key, so only the machine is named.
		host := ""
		if u, err := url.Parse(one.Url); err == nil {
			host = u.Host
		}
		list = append(list, OwnConnection{ID: one.ID, Name: one.Name, Host: host, SignIn: one.SignIn, OwnForm: ReadOwnForm(one.OwnForm), SignedIn: signedIn, Allowed: usable})
	}
	base.List(c, list, "")
}

// readConnection reads a new service or new settings for one, and gives what is wrong with its fields without
// answering, so that the rules of the service itself join them.
func readConnection(c *gin.Context) (in ConnectionInput, problems []base.FieldError, ok bool) {
	if problems, ok = base.Read(c, &in, 128<<10); !ok {
		return in, nil, false
	}
	in.Name, in.Scopes = strings.Join(strings.Fields(in.Name), " "), strings.Join(strings.Fields(in.Scopes), " ")
	in.ClientID, in.ClientSecret = strings.TrimSpace(in.ClientID), strings.TrimSpace(in.ClientSecret)
	if in.Name == "" || len([]rune(in.Name)) > 40 {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give it a name of up to 40 characters."})
	}
	if len(in.ClientID) > 500 {
		problems = append(problems, base.FieldError{Pointer: "#/clientId", Detail: "The client ID is too long."})
	} else if in.ClientID == "" && in.ClientSecret != "" {
		problems = append(problems, base.FieldError{Pointer: "#/clientId", Detail: "Enter the client ID that belongs to the secret."})
	}
	if len(in.ClientSecret) > 1000 {
		problems = append(problems, base.FieldError{Pointer: "#/clientSecret", Detail: "The secret is too long."})
	}
	if len(in.Scopes) > 1000 {
		problems = append(problems, base.FieldError{Pointer: "#/scopes", Detail: "These are too many scopes."})
	}
	return in, problems, true
}

// connectionProblem points to the field that the service's own rules found wrong.
func connectionProblem(err error) base.FieldError {
	if wrong, ok := errors.AsType[WrongField](err); ok {
		return base.FieldError{Pointer: "#/" + wrong.Field, Detail: err.Error()}
	}
	return base.FieldError{Pointer: "#", Detail: err.Error()}
}

func (s Handlers) AddConnection(c *gin.Context) {
	in, problems, ok := readConnection(c)
	if !ok {
		return
	}
	row, err := s.Service.NewConnection(in)
	if err != nil {
		problems = append(problems, connectionProblem(err))
	}
	if base.Refuse(c, problems...) {
		return
	}
	if s.SettingsChange(c, "Connected Pilot to another service", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if _, err := q.AddPilotConnection(ctx, row); err != nil {
			return in.Name, err
		}
		// Only admins at first.
		return in.Name, q.AddPilotConnectionAccess(ctx, queries.AddPilotConnectionAccessParams{ConnectionID: row.ID, Roles: []string{"admin"}, People: []uuid.UUID{}})
	}) {
		base.Created(c, "/api/v1/integrations/ai/connections", AddConnectionAnswer{ID: row.ID})
	}
}

func (s Handlers) ChangeConnection(c *gin.Context) {
	old, ok := s.findConnection(c)
	if !ok {
		return
	}
	in, problems, ok := readConnection(c)
	if !ok {
		return
	}
	id := old.ID
	row := queries.ChangePilotConnectionParams{ID: id, Name: in.Name, Enabled: in.Enabled, ForEveryone: in.ForEveryone, AllProjects: in.AllProjects}
	var err error
	if row.SealedHeaders, err = s.Service.SealHeaders(in, old.SignIn, id); err != nil {
		problems = append(problems, connectionProblem(err))
	}
	if base.Refuse(c, problems...) {
		return
	}
	if old.SignIn == "personal" || old.SignIn == "app" {
		row.SealedApp, row.Scopes = s.Service.SealApp(in, id), in.Scopes
	}
	if s.SettingsChange(c, "Changed a service of Pilot", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if count, err := q.ChangePilotConnection(ctx, row); err != nil || count == 0 {
			return "", cmp.Or(err, pgx.ErrNoRows)
		}
		if in.Roles != nil && in.People != nil {
			if err := q.ClearPilotConnectionAccess(ctx, id); err != nil {
				return "", err
			}
			if err := q.AddPilotConnectionAccess(ctx, queries.AddPilotConnectionAccessParams{ConnectionID: id, Roles: in.Roles, People: in.People}); err != nil {
				return "", err
			}
		}
		if err := q.ClearPilotConnectionProjects(ctx, id); err != nil || in.AllProjects {
			return in.Name, err
		}
		_, err := q.AddPilotConnectionProjects(ctx, queries.AddPilotConnectionProjectsParams{ConnectionID: id, Keys: in.Projects})
		return in.Name, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) findConnection(c *gin.Context) (queries.PilotConnection, bool) {
	id, ok := base.SettingsID(c, "connection")
	if !ok {
		return queries.PilotConnection{}, false
	}
	row, err := s.Queries.PilotConnection(c.Request.Context(), id)
	if err != nil {
		base.SettingsError(c, err)
	}
	return row, err == nil
}

// outsideLimit gives a request to another service more time than usual, but not forever.
func outsideLimit(c *gin.Context) (context.Context, context.CancelFunc) {
	writer := http.NewResponseController(c.Writer)
	_ = writer.SetReadDeadline(time.Now().Add(time.Minute))
	_ = writer.SetWriteDeadline(time.Now().Add(time.Minute))
	return context.WithTimeout(c.Request.Context(), 40*time.Second)
}

// LoadConnection asks the service for its tools. A tool that is new, or different from what was allowed, is off.
func (s Handlers) LoadConnection(c *gin.Context) {
	row, ok := s.findConnection(c)
	if !ok {
		return
	}
	ctx, cancel := outsideLimit(c)
	defer cancel()
	tools, err := s.Service.AskForTools(ctx, row, base.Me(c).ID)
	if err != nil {
		s.NoteError(c.Request.Context(), "service:"+row.ID.String(), "Loading the tools", err)
		message := "This service could not be reached, or it does not speak MCP. Check the address."
		if errors.Is(err, outside.ErrSignIn) {
			message = map[string]string{"none": "This service needs a sign-in.", "key": "This service did not accept the key.", "personal": "Sign in to this service first.",
				"own_key": "Enter your own key first. If you did, this service does not accept it.", "app": "This service did not accept the client ID and secret."}[row.SignIn]
		} else if problem, ok := errors.AsType[outside.Problem](err); ok {
			message = string(problem)
		} else {
			log.Printf("The tools of another service could not be loaded (%s): %v", row.ID, err)
		}
		base.Problem(c, base.Conflict, message)
		return
	}
	var before []outside.Tool
	if err := json.Unmarshal(row.Tools, &before); err != nil {
		base.SettingsError(c, err)
		return
	}
	for i := range tools {
		tools[i].On = tools[i].Allowable() && slices.ContainsFunc(before, func(old outside.Tool) bool { return old.On && old.Same(tools[i]) })
	}
	count, err := s.Queries.SavePilotConnectionTools(ctx, queries.SavePilotConnectionToolsParams{ID: row.ID, Before: row.Tools, Tools: outside.Pack(tools), Loaded: true})
	if err == nil && count == 0 {
		err = ErrTogether
	}
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) AllowConnectionTool(c *gin.Context) {
	id, ok := base.SettingsID(c, "connection")
	var in AllowConnectionToolInput
	if !ok || !base.Bind(c, &in) {
		return
	}
	action := "Turned off a tool for Pilot"
	if in.On {
		action = "Allowed a tool for Pilot"
	}
	if s.SettingsChange(c, action, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		row, err := q.PilotConnection(ctx, id)
		if err != nil {
			return "", err
		}
		var tools []outside.Tool
		if err := json.Unmarshal(row.Tools, &tools); err != nil {
			return "", err
		}
		i := slices.IndexFunc(tools, func(t outside.Tool) bool { return t.Name == in.Name })
		if i < 0 {
			return "", pgx.ErrNoRows
		}
		if in.On && !tools[i].Allowable() {
			return "", support.Kept("Pilot cannot use this tool.")
		}
		tools[i].On = in.On
		count, err := q.SavePilotConnectionTools(ctx, queries.SavePilotConnectionToolsParams{ID: id, Before: row.Tools, Tools: outside.Pack(tools)})
		if err == nil && count == 0 {
			err = ErrTogether
		}
		return row.Name + ": " + tools[i].Title, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) RemoveConnection(c *gin.Context) {
	row, ok := s.findConnection(c)
	if ok && s.SettingsChange(c, "Removed a service of Pilot", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		_, err := q.RemovePilotConnection(ctx, row.ID)
		return row.Name, err
	}) {
		c.Status(204)
	}
}

// startedSignIn is kept while the person is at the other service.
type startedSignIn struct {
	Pending outside.Pending
	// Back is the page where it started.
	Back string
}

const (
	personalPage = "/settings/accounts"
	pilotPage    = "/settings/pilot"
)

func (s Handlers) StartConnection(c *gin.Context) {
	var in StartConnectionInput
	if !base.Bind(c, &in) {
		return
	}
	row, ok := s.findConnection(c)
	if !ok {
		return
	}
	if !PerPerson(row.SignIn) || !row.Enabled {
		base.Problem(c, base.Conflict, "This service has no personal sign-in.")
		return
	}
	// Whoever sets a service up needs to sign in to load its tools.
	allowed, err := s.Queries.PilotConnectionAllowed(c.Request.Context(), queries.PilotConnectionAllowedParams{ID: row.ID, Actor: base.Me(c).ID})
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if !allowed && !access.Can(base.Me(c).Permissions, "ai.manage") {
		base.Problem(c, base.Forbidden, "You may not use this service.")
		return
	}
	if row.SignIn == "own_key" {
		form := ReadOwnForm(row.OwnForm)
		headers, err := outside.Headers(form.Way, form.Headers, in.Values)
		if err != nil {
			// What is needed depends on the saved service, so this is checked after the database.
			base.Fields(c, err.Error(), base.FieldError{Pointer: "#/values", Detail: err.Error()})
			return
		}
		if err := s.Queries.SavePilotConnectionAccount(c.Request.Context(), queries.SavePilotConnectionAccountParams{ConnectionID: row.ID, PersonID: base.Me(c).ID,
			SealedToken: s.IntegrationCipher.Seal(nil, nil, outside.Pack(headers), AccountScope(row.ID, base.Me(c).ID))}); err != nil {
			base.SettingsError(c, err)
			return
		}
		c.JSON(200, StartConnectionAnswer{})
		return
	}
	way, err := s.Service.ConnectionWay(row)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	ctx, cancel := outsideLimit(c)
	defer cancel()
	state := support.Token()
	address, pending, err := outside.Begin(ctx, row.Url, way, s.Service.ConnectionCallback(), state)
	if problem, ok := errors.AsType[outside.Problem](err); ok {
		base.Problem(c, base.Conflict, string(problem))
		return
	}
	if err == nil && pending.App != way.App {
		// kam registered itself just now. The next person uses the same app.
		err = s.Queries.SavePilotConnectionApp(ctx, queries.SavePilotConnectionAppParams{ID: row.ID, SealedApp: s.IntegrationCipher.Seal(nil, nil, outside.Pack(pending.App), ConnectionScope("app", row.ID))})
	}
	started := startedSignIn{pending, personalPage}
	if in.Settings {
		started.Back = pilotPage
	}
	if err == nil {
		err = s.Queries.AddPilotConnectionState(ctx, queries.AddPilotConnectionStateParams{StateHash: support.Digest(state), ConnectionID: row.ID, PersonID: base.Me(c).ID,
			Sealed: s.IntegrationCipher.Seal(nil, nil, outside.Pack(started), AccountScope(row.ID, base.Me(c).ID))})
	}
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, StartConnectionAnswer{Address: address})
}

func (s Handlers) FinishConnection(c *gin.Context) {
	ctx, cancel := outsideLimit(c)
	defer cancel()
	to := personalPage
	err := func() error {
		// The state works once, and only for the person who started.
		used, err := s.Queries.UsePilotConnectionState(ctx, queries.UsePilotConnectionStateParams{StateHash: support.Digest(c.Query("state")), PersonID: base.Me(c).ID})
		if err != nil {
			return err
		}
		raw, err := s.IntegrationCipher.Open(nil, nil, used.Sealed, AccountScope(used.ConnectionID, base.Me(c).ID))
		var started startedSignIn
		if err != nil || json.Unmarshal(raw, &started) != nil {
			return errors.New("the started sign-in could not be opened")
		}
		to = started.Back
		row, err := s.Queries.PilotConnection(ctx, used.ConnectionID)
		if err != nil {
			return err
		}
		if c.Query("code") == "" {
			return errors.New("there is no code")
		}
		account, err := started.Pending.Finish(ctx, row.Url, c.Query("code"), c.Query("iss"))
		if err != nil {
			s.NoteError(ctx, "service:"+row.ID.String(), "Signing someone in", err)
			return err
		}
		return s.Queries.SavePilotConnectionAccount(ctx, queries.SavePilotConnectionAccountParams{ConnectionID: row.ID, PersonID: base.Me(c).ID, SealedToken: s.IntegrationCipher.Seal(nil, nil, outside.Pack(account), AccountScope(row.ID, base.Me(c).ID))})
	}()
	result := "done"
	if err != nil {
		log.Printf("A sign-in to another service was not finished: %v", err)
		result = "failed"
	}
	c.Redirect(http.StatusSeeOther, to+"?connection="+result)
}

func (s Handlers) LeaveConnection(c *gin.Context) {
	id, ok := base.SettingsID(c, "connection")
	if !ok {
		return
	}
	if err := s.Queries.RemovePilotConnectionAccount(c.Request.Context(), queries.RemovePilotConnectionAccountParams{ConnectionID: id, PersonID: base.Me(c).ID}); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

// AllowConnectionToolInput turns one tool of a service on or off.
type AllowConnectionToolInput struct {
	Name string `json:"name" check:"max=4000"`
	On   bool   `json:"on,omitempty"`
}

// StartConnectionInput signs the person in at a service. With Settings, it only saves the values of their own key.
type StartConnectionInput struct {
	Settings bool     `json:"settings,omitempty"`
	Values   []string `json:"values,omitempty" check:"max=10" doc:"Each up to 4000 bytes."`
}

// FinishConnectionQuery is what a service sends back after its sign-in.
type FinishConnectionQuery struct {
	Code  string `json:"code,omitempty"`
	Iss   string `json:"iss,omitempty"`
	State string `json:"state,omitempty"`
}

// ConnectionsAnswer is every service Pilot can use, with the roles and people who can be given access.
type ConnectionsAnswer struct {
	// Callback is the address to give the service for its sign-in.
	Callback    string             `json:"callback"`
	Connections []Connection       `json:"connections"`
	People      []ConnectionChoice `json:"people"`
	Roles       []ConnectionChoice `json:"roles"`
}

// ConnectionChoice is a role or person who can be given access to a service.
type ConnectionChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Connection is another service that Pilot can use, as admins see it. Headers are only the names.
type Connection struct {
	AllProjects bool               `json:"allProjects"`
	Enabled     bool               `json:"enabled"`
	ForEveryone bool               `json:"forEveryone"`
	Headers     []string           `json:"headers"`
	ID          uuid.UUID          `json:"id"`
	LoadedAt    pgtype.Timestamptz `json:"loadedAt"`
	Name        string             `json:"name"`
	OwnApp      bool               `json:"ownApp"`
	OwnForm     OwnForm            `json:"ownForm"`
	People      []uuid.UUID        `json:"people"`
	Projects    []string           `json:"projects"`
	Roles       []string           `json:"roles"`
	Scopes      string             `json:"scopes"`
	SignIn      string             `json:"signIn" enum:"none,key,own_key,personal,app"`
	SignedIn    bool               `json:"signedIn"`
	Tools       []ConnectionTool   `json:"tools"`
	URL         string             `json:"url"`
}

// ConnectionTool is one tool of a service. Effect is what the service says it does. Roles are the ones it is kept
// to; none means everyone who may use the service.
type ConnectionTool struct {
	Name    string   `json:"name"`
	Title   string   `json:"title"`
	About   string   `json:"about"`
	Effect  string   `json:"effect" enum:"reads,changes,unknown"`
	Problem string   `json:"problem"`
	On      bool     `json:"on"`
	Roles   []string `json:"roles"`
}

// OwnConnection is a service the person can sign in to for Pilot.
type OwnConnection struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Host     string    `json:"host"`
	SignIn   string    `json:"signIn" enum:"none,key,own_key,personal,app"`
	OwnForm  OwnForm   `json:"ownForm"`
	SignedIn bool      `json:"signedIn"`
	Allowed  bool      `json:"allowed"`
}

// AddConnectionAnswer names the service that was added.
type AddConnectionAnswer struct {
	ID uuid.UUID `json:"id"`
}

// StartConnectionAnswer has the address to sign in at, unless the sign-in needed none.
type StartConnectionAnswer struct {
	Address string `json:"address,omitempty"`
}
