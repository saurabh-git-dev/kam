package pilot

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/outside"
	"kam/internal/platform/support"
)

const (
	ConnectionsPath    = "/pilot/connections"
	oldConnectionsPath = "/ai/connections"
)

// ConnectionCallback is where a service sends a person back after signing in, as kam gives it out now.
func (s Service) ConnectionCallback() string {
	return s.Origin + "/api/v1" + ConnectionsPath + "/callback"
}

func (s Service) oldConnectionCallback() string {
	return s.Origin + "/api/v1" + oldConnectionsPath + "/callback"
}

// connectionReturn is the address a sign-in with app sends the person back to: the one the app was registered with.
// An app saved before kam kept that address was registered with the old one, which still answers.
func (s Service) connectionReturn(app outside.App) string {
	switch {
	case app.Redirect != "":
		return app.Redirect
	case app.ID != "":
		return s.oldConnectionCallback()
	}
	return s.ConnectionCallback()
}

const ConnectionDocument = "/api/pilot/client.json"

type OwnForm struct {
	Way     string   `json:"way" enum:",bearer,basic,headers"`
	Headers []string `json:"headers"`
}

func ReadOwnForm(raw []byte) (form OwnForm) {
	_ = json.Unmarshal(raw, &form)
	if form.Headers == nil {
		form.Headers = []string{}
	}
	return form
}

type ConnectionInput struct {
	Name         string           `json:"name" check:"max=200" doc:"Up to 40 characters once spaces are tidied."`
	URL          string           `json:"url" check:"max=500" doc:"Only when adding one."`
	SignIn       string           `json:"signIn,omitempty" enum:"none,key,own_key,personal,app"`
	Way          string           `json:"way,omitempty" enum:"bearer,basic,headers"`
	Names        []string         `json:"names,omitempty" check:"max=10"`
	Values       []string         `json:"values,omitempty" check:"max=10"`
	Headers      []outside.Header `json:"headers,omitempty" check:"max=10"`
	ClientID     string           `json:"clientId,omitempty" check:"max=1000" doc:"Up to 500 bytes once outer spaces are left out."`
	ClientSecret string           `json:"clientSecret,omitempty" check:"max=2000" doc:"Up to 1000 bytes once outer spaces are left out."`
	Scopes       string           `json:"scopes,omitempty" check:"max=4000" doc:"Up to 1000 bytes once spaces are tidied."`
	AuthorizeURL string           `json:"authorizeUrl,omitempty" check:"max=500"`
	TokenURL     string           `json:"tokenUrl,omitempty" check:"max=500"`
	Enabled      bool             `json:"enabled,omitempty"`
	ForEveryone  bool             `json:"forEveryone,omitempty"`
	AllProjects  bool             `json:"allProjects,omitempty"`
	Projects     []string         `json:"projects,omitempty" check:"max=1000"`
	Roles        []string         `json:"roles,omitempty" check:"max=1000"`
	People       []uuid.UUID      `json:"people,omitempty" check:"max=1000"`
}

type WrongField struct {
	Field string
	Err   error
}

func (w WrongField) Error() string { return w.Err.Error() }
func (w WrongField) Unwrap() error { return w.Err }

func wrongField(field string, err error) error {
	if err == nil {
		return nil
	}
	return WrongField{Field: field, Err: err}
}

func (s Service) SealHeaders(in ConnectionInput, signIn string, id uuid.UUID) ([]byte, error) {
	var headers []outside.Header
	var err error
	if signIn == "key" {
		if len(in.Values) > 0 {
			headers, err = outside.Headers(in.Way, in.Names, in.Values)
			err = wrongField("values", err)
		}
	} else if len(in.Headers) > 0 {
		names, values := make([]string, len(in.Headers)), make([]string, len(in.Headers))
		for i, one := range in.Headers {
			names[i], values[i] = strings.TrimSpace(one.Name), one.Value
			if signIn != "none" && strings.EqualFold(names[i], "Authorization") {
				return nil, wrongField("headers", outside.Problem("The header “Authorization” is needed for the sign-in itself."))
			}
		}
		headers, err = outside.Headers(outside.Plain, names, values)
		err = wrongField("headers", err)
	}
	if err != nil || len(headers) == 0 {
		return nil, err
	}
	return s.IntegrationCipher.Seal(nil, nil, outside.Pack(headers), ConnectionScope("headers", id)), nil
}

// SealApp seals the app an admin typed in, with the return address the settings showed them for it. One that keeps
// its client ID keeps the address it had.
func (s Service) SealApp(in ConnectionInput, id uuid.UUID, had outside.App) []byte {
	if in.ClientID == "" {
		return nil
	}
	redirect := s.ConnectionCallback()
	if had.ID == in.ClientID {
		redirect = had.Redirect
	}
	return s.IntegrationCipher.Seal(nil, nil, outside.Pack(outside.App{ID: in.ClientID, Secret: in.ClientSecret, Redirect: redirect}), ConnectionScope("app", id))
}

func (s Service) NewConnection(in ConnectionInput) (row queries.AddPilotConnectionParams, err error) {
	row = queries.AddPilotConnectionParams{ID: uuid.New(), Name: in.Name, SignIn: in.SignIn, OwnForm: []byte("{}")}
	if row.Url, err = outside.Address(in.URL); err != nil {
		return row, wrongField("url", err)
	}
	switch in.SignIn {
	case "none":
	case "key":
		if len(in.Values) == 0 {
			return row, wrongField("values", outside.Problem("Paste the key."))
		}
	case "own_key":
		form := OwnForm{Way: in.Way, Headers: []string{}}
		switch {
		case in.Way == outside.Plain && len(in.Names) > 0:
			if err := outside.HeaderNames(in.Names); err != nil {
				return row, wrongField("names", err)
			}
			form.Headers = in.Names
		case in.Way != outside.Bearer && in.Way != outside.Basic:
			return row, wrongField("way", outside.Problem("Say what each person fills in."))
		}
		row.OwnForm = outside.Pack(form)
	case "personal", "app":
		row.SealedApp, row.Scopes = s.SealApp(in, row.ID, outside.App{}), in.Scopes
		if in.TokenURL != "" {
			if row.TokenUrl, err = outside.Address(in.TokenURL); err != nil {
				return row, wrongField("tokenUrl", err)
			}
		}
		if in.SignIn == "app" {
			if in.ClientID == "" {
				return row, wrongField("clientId", outside.Problem("Enter the client ID and the secret."))
			}
			if in.ClientSecret == "" {
				return row, wrongField("clientSecret", outside.Problem("Enter the client ID and the secret."))
			}
			break
		}
		if in.AuthorizeURL != "" {
			if row.AuthorizeUrl, err = outside.Address(in.AuthorizeURL); err != nil {
				return row, wrongField("authorizeUrl", err)
			}
		}
		if (row.TokenUrl == "") != (row.AuthorizeUrl == "") {
			missing := "tokenUrl"
			if row.AuthorizeUrl == "" {
				missing = "authorizeUrl"
			}
			return row, wrongField(missing, outside.Problem("Enter both addresses of the sign-in, or none."))
		}
		if row.AuthorizeUrl != "" && in.ClientID == "" {
			return row, wrongField("clientId", outside.Problem("With your own sign-in addresses, the client ID is needed too."))
		}
	default:
		return row, wrongField("signIn", outside.Problem("Choose how to sign in."))
	}
	row.SealedHeaders, err = s.SealHeaders(in, in.SignIn, row.ID)
	return row, err
}

func (s Service) AskForTools(ctx context.Context, row queries.PilotConnection, person uuid.UUID) ([]outside.Tool, error) {
	service, err := s.outsideService(ctx, row, person)
	if err != nil {
		return nil, err
	}
	session, err := service.Open(ctx)
	if err != nil {
		return nil, err
	}
	defer session.Close()
	return session.Tools(ctx)
}

var ErrTogether = support.Refusal("Someone else changed this at the same time. Try again.")
