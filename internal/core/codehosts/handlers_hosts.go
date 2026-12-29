package codehosts

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"kam/internal/contracts/points/codehost"
	"kam/internal/core/base"
	"kam/internal/core/codehosts/queries"
	"kam/internal/platform/outside"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Connected code hosts: an admin connects one with a token. Each person links an own account, and what they see of a
// repository depends on that account. A host reached through an app has no token here.

func codeHostError(c *gin.Context, err error) {
	var problem outside.Problem
	switch {
	case errors.As(err, &problem):
		base.SettingsRefusal(c, problem.Error())
	case errors.Is(err, codehost.ErrSignIn):
		base.SettingsRefusal(c, "The host did not accept this token. It may have ended, or it was not copied completely.")
	case errors.Is(err, codehost.ErrHidden):
		base.SettingsRefusal(c, "This token may not do that. Check the rights that are listed next to the token field.")
	case errors.Is(err, codehost.ErrUnknown):
		base.SettingsRefusal(c, product.Name+" found no "+connectedNames()+" at this address. Use the address of its start page.")
	case errors.Is(err, codehost.ErrAddress):
		base.SettingsRefusal(c, "The host did not accept the address of "+product.Name+" for its webhook. If "+product.Name+" is in your own network, an administrator of the host has to allow webhooks to the local network.")
	case outside.Forbidden(err):
		base.SettingsRefusal(c, product.Name+" may not send to this address. Outside your own network, it has to start with https.")
	default:
		base.Problem(c, base.Upstream, "The host did not answer. Check that it runs and that "+product.Name+" can reach it.")
	}
}

// connectedNames lists the hosts an admin can connect, such as "GitLab, Gitea or Forgejo".
func connectedNames() string {
	var names []string
	for _, f := range codehost.Connected() {
		for _, kind := range f.Kinds {
			names = append(names, kind.Name)
		}
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

func (s Handlers) codeHost(c *gin.Context) (queries.CodeHost, bool) {
	id, ok := base.SettingsID(c, "host")
	if !ok {
		return queries.CodeHost{}, false
	}
	row, err := s.Queries.CodeHost(c.Request.Context(), id)
	if err != nil {
		base.SettingsError(c, err)
	}
	return row, err == nil
}

func (s Handlers) ListCodeHosts(c *gin.Context) {
	ctx := c.Request.Context()
	hosts, err := s.Queries.CodeHosts(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	repositories, err := s.Queries.CodeHostRepositories(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]CodeHostSettings, len(hosts))
	for i, one := range hosts {
		own := []WatchedRepository{}
		for _, repo := range repositories {
			if repo.HostID == one.ID {
				own = append(own, WatchedRepository{ID: repo.RepositoryID, LastEvent: repo.LastEvent, LastEventAt: repo.LastEventAt, Name: repo.Name, Projects: repo.Projects})
			}
		}
		list[i] = CodeHostSettings{Address: one.Address, ID: one.ID, Kind: one.Kind, LastRejectedAt: one.LastRejectedAt, Login: one.Login, Name: one.Name, Repositories: own}
	}
	base.List(c, list, "")
}

func (s Handlers) AddCodeHost(c *gin.Context) {
	// Family is the family whose page the admin is on. A host of another family is refused.
	var in AddCodeHostInput
	problems, ok := base.Read(c, &in, 4096)
	if !ok {
		return
	}
	address, err := outside.BaseAddress(in.Address)
	if err != nil {
		problems = append(problems, base.FieldError{Pointer: "#/address", Detail: err.Error()})
	}
	name, wrong := codeHostName(in.Name, address)
	token := strings.TrimSpace(in.Token)
	if token == "" {
		problems = append(problems, base.FieldError{Pointer: "#/token", Detail: "Enter a token."})
	}
	if base.Refuse(c, append(problems, wrong...)...) {
		return
	}
	ctx, cancel := CodeHostContext(c.Request.Context())
	defer cancel()
	kind, err := codehost.Find(ctx, address, token)
	if err != nil {
		codeHostError(c, err)
		return
	}
	if found, _ := codehost.Lookup(kind); in.Family != "" && found.Name() != in.Family {
		base.SettingsRefusal(c, "This address is a "+found.Names("or")+". Connect it under Integrations, "+found.Names("and")+".")
		return
	}
	account, err := CodeHostAccount(ctx, kind, address, token)
	if err != nil {
		codeHostError(c, err)
		return
	}
	id := uuid.New()
	if s.SettingsChange(c, "Connected a code host", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		err := q.AddCodeHost(ctx, queries.AddCodeHostParams{ID: id, Kind: kind, Name: name, Address: address, Login: account.Login,
			EncryptedToken:  s.IntegrationCipher.Seal(nil, nil, []byte(token), CodeHostTokenScope(id)),
			EncryptedSecret: s.IntegrationCipher.Seal(nil, nil, []byte(support.Token()), CodeHostSecretScope(id))})
		if err == nil {
			err = q.EnsureHostBots(ctx)
		}
		return name, err
	}) {
		base.Created(c, "/api/v1/integrations/code-hosts", AddCodeHostAnswer{ID: id})
	}
}

func (s Handlers) RenewCodeHostToken(c *gin.Context) {
	row, ok := s.codeHost(c)
	if !ok {
		return
	}
	token, account, ok := readCodeHostToken(c, row)
	if !ok {
		return
	}
	if s.SettingsChange(c, "Changed the token of a code host", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		count, err := q.RenewCodeHostToken(ctx, queries.RenewCodeHostTokenParams{ID: row.ID, Login: account.Login,
			EncryptedToken: s.IntegrationCipher.Seal(nil, nil, []byte(token), CodeHostTokenScope(row.ID))})
		if err == nil && count == 0 {
			err = pgx.ErrNoRows
		}
		return row.Name, err
	}) {
		c.Status(204)
	}
}

func codeHostName(name, address string) (string, []base.FieldError) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		u, _ := url.Parse(address)
		name = u.Hostname()
	}
	if len([]rune(name)) > 40 {
		return "", []base.FieldError{{Pointer: "#/name", Detail: "Give it a name of up to 40 characters."}}
	}
	return name, nil
}

func (s Handlers) RenameCodeHost(c *gin.Context) {
	row, ok := s.codeHost(c)
	if !ok {
		return
	}
	var in RenameCodeHostInput
	problems, ok := base.Read(c, &in, 4096)
	if !ok {
		return
	}
	name, wrong := codeHostName(in.Name, row.Address)
	if base.Refuse(c, append(problems, wrong...)...) {
		return
	}
	if s.SettingsChange(c, "Renamed a code host", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		count, err := q.RenameCodeHost(ctx, queries.RenameCodeHostParams{ID: row.ID, Name: name})
		if err == nil && count == 0 {
			err = pgx.ErrNoRows
		}
		if err == nil {
			err = q.EnsureHostBots(ctx) // The bot goes by the name of its host.
		}
		return row.Name + " to " + name, err
	}) {
		c.Status(204)
	}
}

func readCodeHostToken(c *gin.Context, row queries.CodeHost) (string, codehost.Account, bool) {
	var in TokenInput
	if !base.Bind(c, &in) {
		return "", codehost.Account{}, false
	}
	token := strings.TrimSpace(in.Token)
	if token == "" {
		base.Refuse(c, base.FieldError{Pointer: "#/token", Detail: "Enter a token."})
		return "", codehost.Account{}, false
	}
	ctx, cancel := CodeHostContext(c.Request.Context())
	defer cancel()
	account, err := CodeHostAccount(ctx, row.Kind, row.Address, token)
	if err != nil {
		codeHostError(c, err)
		return "", codehost.Account{}, false
	}
	return token, account, true
}

func (s Handlers) RemoveCodeHost(c *gin.Context) {
	row, ok := s.codeHost(c)
	if !ok {
		return
	}
	repositories, err := s.Queries.CodeHostRepositories(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	host, err := s.Service.OpenCodeHost(row)
	ctx, cancel := CodeHostContext(c.Request.Context())
	defer cancel()
	left := 0
	for _, one := range repositories {
		if one.HostID == row.ID && (err != nil || !Unwatch(ctx, host, one.RepositoryID, one.HookID)) {
			left++
		}
	}
	if s.SettingsChange(c, "Removed a code host", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return q.RemoveCodeHost(ctx, row.ID)
	}) {
		c.JSON(200, RemoveCodeHostAnswer{HooksLeft: left})
	}
}

func (s Handlers) RemoveCodeHostRepository(c *gin.Context) {
	row, ok := s.codeHost(c)
	if !ok {
		return
	}
	var in RemoveCodeHostRepositoryInput
	if !base.Bind(c, &in) {
		return
	}
	ctx, cancel := CodeHostContext(c.Request.Context())
	defer cancel()
	which := queries.CodeHostRepositoryParams{HostID: row.ID, RepositoryID: in.RepositoryID}
	saved, err := s.Queries.CodeHostRepository(ctx, which)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	host, err := s.Service.OpenCodeHost(row)
	gone := err == nil && Unwatch(ctx, host, in.RepositoryID, saved.HookID)
	if s.SettingsChange(c, "Removed a repository of a code host", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return row.Name, q.RemoveCodeHostRepository(ctx, queries.RemoveCodeHostRepositoryParams(which))
	}) {
		c.JSON(200, RemoveCodeHostRepositoryAnswer{HookLeft: !gone})
	}
}

func (s Handlers) ListCodeHostAccounts(c *gin.Context) {
	ctx := c.Request.Context()
	hosts, err := s.Queries.CodeHosts(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	accounts, err := s.Queries.CodeHostAccounts(ctx, base.Me(c).ID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]CodeHostLogin, len(hosts))
	for i, one := range hosts {
		login := ""
		for _, account := range accounts {
			if account.HostID == one.ID {
				login = account.Login
			}
		}
		list[i] = CodeHostLogin{Address: one.Address, ID: one.ID, Kind: one.Kind, Login: login, Name: one.Name}
	}
	base.List(c, list, "")
}

// AppInstall says whether the app of a kind of host reached through an app is installed.
type AppInstall struct {
	Kind      string `json:"kind"`
	Installed bool   `json:"installed"`
}

func (s Handlers) ListAppInstalls(c *gin.Context) {
	rows, err := s.Queries.AppInstalls(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]AppInstall, len(rows))
	for i, one := range rows {
		list[i] = AppInstall{Kind: one.Kind, Installed: one.Installed}
	}
	base.List(c, list, "")
}

func (s Handlers) LinkCodeHostAccount(c *gin.Context) {
	row, ok := s.codeHost(c)
	if !ok {
		return
	}
	token, account, ok := readCodeHostToken(c, row)
	if !ok {
		return
	}
	person := base.Me(c).ID
	if err := s.Queries.SaveCodeHostAccount(c.Request.Context(), queries.SaveCodeHostAccountParams{HostID: row.ID, PersonID: person, Login: account.Login,
		EncryptedToken: s.IntegrationCipher.Seal(nil, nil, []byte(token), CodeHostAccountScope(row.ID, person))}); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) UnlinkCodeHostAccount(c *gin.Context) {
	id, ok := base.SettingsID(c, "host")
	if !ok {
		return
	}
	if err := s.Queries.RemoveCodeHostAccount(c.Request.Context(), queries.RemoveCodeHostAccountParams{HostID: id, PersonID: base.Me(c).ID}); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type AddCodeHostInput struct {
	Name    string `json:"name,omitempty" check:"max=200" doc:"Up to 40 characters once spaces are tidied; left out, the host goes by its address."`
	Address string `json:"address,omitempty" check:"required,max=500"`
	Token   string `json:"token,omitempty" check:"required,max=4000"`
	Family  string `json:"family,omitempty" enum:"@codehost-family"`
}

type RenameCodeHostInput struct {
	Name string `json:"name,omitempty" check:"max=200" doc:"Up to 40 characters once spaces are tidied; left out, the host goes by its address."`
}

type TokenInput struct {
	Token string `json:"token,omitempty" check:"required,max=4000"`
}

type RemoveCodeHostRepositoryInput struct {
	RepositoryID int64 `json:"repositoryId,omitempty"`
}

type CodeHostSettings struct {
	Address        string              `json:"address"`
	ID             uuid.UUID           `json:"id"`
	Kind           string              `json:"kind" enum:"@codehost"`
	LastRejectedAt pgtype.Timestamptz  `json:"lastRejectedAt"`
	Login          string              `json:"login"`
	Name           string              `json:"name"`
	Repositories   []WatchedRepository `json:"repositories"`
}

type WatchedRepository struct {
	ID          int64              `json:"id"`
	LastEvent   *string            `json:"lastEvent"`
	LastEventAt pgtype.Timestamptz `json:"lastEventAt"`
	Name        string             `json:"name"`
	// Projects is how many projects list the repository. One in none has its webhook still, until an admin removes it.
	Projects int64 `json:"projects"`
}

type AddCodeHostAnswer struct {
	ID uuid.UUID `json:"id"`
}

// RemoveCodeHostAnswer counts the webhooks that kam could not take away at the host, for the admin to remove.
type RemoveCodeHostAnswer struct {
	HooksLeft int `json:"hooksLeft"`
}

type RemoveCodeHostRepositoryAnswer struct {
	HookLeft bool `json:"hookLeft"`
}

type CodeHostLogin struct {
	Address string    `json:"address"`
	ID      uuid.UUID `json:"id"`
	Kind    string    `json:"kind" enum:"@codehost"`
	Login   string    `json:"login"`
	Name    string    `json:"name"`
}
