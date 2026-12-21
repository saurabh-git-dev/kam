package pilot

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"golang.org/x/oauth2"
	"kam/internal/contracts/provider"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/outside"
)

// Other services that Pilot may use in an answer. Admins add them, allow each tool and may keep a tool to some roles.
// Pilot is offered only the tools that the person may use, each call is checked again just before it runs, and every
// call, allowed or refused, is recorded in pilot_tool_calls.

const (
	// Every offered tool is sent with every question, so there is a limit.
	maxOffers     = 40
	maxOfferBytes = 60 << 10
	outsideTime   = 45 * time.Second
)

type pilotOutside struct {
	s       Service
	person  uuid.UUID
	Offers  []assistant.Offer
	tools   map[string]outsideTool
	missing []string
	open    map[uuid.UUID]*outside.Session
	failed  map[uuid.UUID]string
}

type outsideTool struct {
	connection queries.PilotConnectionsRow
	tool       outside.Tool
}

// OutsideFor finds what may be used for one answer. Every project that the answer may read, and every one that the chat has
// read already, must be allowed, because anything from them could be sent along. In a comment, which everyone on the item
// reads, only services that an admin marked as fine for everyone count.
func (s Service) OutsideFor(ctx context.Context, who assistant.Caller, comment bool, read []string) (*pilotOutside, error) {
	rows, err := s.Queries.PilotConnections(ctx, who.Person)
	if err != nil {
		return nil, err
	}
	p := &pilotOutside{s: s, person: who.Person, tools: map[string]outsideTool{}, open: map[uuid.UUID]*outside.Session{}, failed: map[uuid.UUID]string{}}
	projects := slices.Concat(who.Projects, read)
	size := 0
	for _, row := range rows {
		if !row.Enabled || !row.Allowed || comment && (!row.ForEveryone || PerPerson(row.SignIn)) ||
			!row.AllProjects && slices.ContainsFunc(projects, func(key string) bool { return !slices.Contains(row.ProjectKeys, key) }) {
			continue
		}
		var tools []outside.Tool
		if json.Unmarshal(row.Tools, &tools) != nil || !slices.ContainsFunc(tools, usable) {
			continue
		}
		if PerPerson(row.SignIn) && len(row.SealedToken) == 0 {
			p.missing = append(p.missing, row.Name)
			continue
		}
		for _, tool := range tools {
			about := tool.Title + ". " + tool.About
			more := len(about) + len(tool.Schema)
			if !slices.Contains(row.UsableTools, tool.Name) || !usable(tool) || len(p.Offers) >= maxOffers || size+more > maxOfferBytes {
				continue
			}
			size += more
			name := offerName(row.Name, tool.Name, func(name string) bool { _, taken := p.tools[name]; return taken })
			p.tools[name] = outsideTool{row, tool}
			p.Offers = append(p.Offers, assistant.Offer{Name: name, From: row.Name, About: about, Schema: tool.Schema})
		}
	}
	return p, nil
}

func usable(tool outside.Tool) bool { return tool.On && tool.Allowable() }

var notInName = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func offerName(service, tool string, taken func(string) bool) string {
	part := func(text string, limit int) string {
		text = strings.Trim(notInName.ReplaceAllString(text, "_"), "_")
		return strings.ToLower(text[:min(len(text), limit)])
	}
	base := assistant.OfferPrefix + part(service, 18) + "_" + part(tool, 38)
	name := base
	for i := 2; taken(name); i++ {
		name = fmt.Sprintf("%s_%d", base, i)
	}
	return name
}

func (p *pilotOutside) Context() string { return assistant.OffersContext(p.Offers, p.missing) }

func (p *pilotOutside) use(ctx context.Context, call assistant.Call) (text string, failed, known bool) {
	one, ok := p.tools[call.Name]
	if !ok {
		return "", false, false
	}
	id := one.connection.ID
	ctx, cancel := context.WithTimeout(ctx, outsideTime)
	defer cancel()
	defer func() { text = assistant.FromOutside(one.connection.Name, one.tool.Title, text) }()
	// A role, an access or a setting may have changed since the tool was offered, also during this answer.
	allowed, err := p.s.Queries.PilotToolAllowed(ctx, queries.PilotToolAllowedParams{ConnectionID: id, Tool: one.tool.Name, Actor: p.person})
	if err != nil || !allowed {
		if err != nil {
			log.Printf("Whether a tool of another service may be used could not be read (%s): %v", id, err)
		}
		p.record(ctx, one, CallRefused)
		return "This person may not use this tool any more. Answer without it.", true, true
	}
	defer func() {
		outcome := CallAllowed
		if failed {
			outcome = CallFailed
		}
		p.record(ctx, one, outcome)
	}()
	if why := p.failed[id]; why != "" {
		return why, true, true
	}
	session := p.open[id]
	if session == nil {
		c := one.connection
		service, err := p.s.outsideService(ctx, ConnectionOf(c), p.person)
		if err == nil {
			session, err = service.Open(ctx)
		}
		if err != nil {
			p.failed[id] = p.whyNot(ctx, c, err)
			return p.failed[id], true, true
		}
		p.open[id] = session
	}
	text, failed, err = session.Call(ctx, one.tool.Name, call.Input)
	if err != nil {
		return p.whyNot(ctx, one.connection, err), true, true
	}
	return text, failed, true
}

const (
	CallAllowed = "allowed"
	CallRefused = "refused"
	CallFailed  = "failed"
)

// record keeps who called which tool and what came of it, never what was sent or answered. It is kept also when the
// answer was stopped meanwhile.
func (p *pilotOutside) record(ctx context.Context, one outsideTool, outcome string) {
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := p.s.Queries.AddPilotToolCall(save, queries.AddPilotToolCallParams{ConnectionID: one.connection.ID, ConnectionName: one.connection.Name,
		Tool: one.tool.Name, ToolTitle: one.tool.Title, PersonID: p.person, Outcome: outcome}); err != nil {
		log.Printf("A call to a tool of another service could not be recorded (%s): %v", one.connection.ID, err)
	}
}

func (p *pilotOutside) whyNot(ctx context.Context, c queries.PilotConnectionsRow, err error) string {
	if !errors.Is(err, outside.ErrSignIn) || !PerPerson(c.SignIn) {
		said := err
		// The words of the service could quote what someone asked.
		if refused, ok := errors.AsType[*jsonrpc.Error](err); ok {
			said = fmt.Errorf("the service refused the request (code %d)", refused.Code)
		}
		p.s.NoteError(ctx, "service:"+c.ID.String(), "Using a tool", said)
	}
	switch {
	case !errors.Is(err, outside.ErrSignIn):
		log.Printf("Another service could not be used (%s): %v", c.ID, err)
		return "This service did not answer."
	case PerPerson(c.SignIn):
		return "This person has to sign in to this service again, in Personal settings."
	}
	return "This service did not accept the sign-in. Someone who manages AI has to check it in the settings."
}

func (p *pilotOutside) Close() {
	for _, session := range p.open {
		session.Close()
	}
}

// Sealed are the saved secrets of Pilot: the keys of AI models, and of the services it may use.
func (s Service) Sealed(ctx context.Context) ([]provider.Sealed, error) {
	models, err := s.Queries.AIProviders(ctx)
	if err != nil {
		return nil, err
	}
	var sealed []provider.Sealed
	for _, row := range models {
		sealed = append(sealed, provider.Sealed{What: "The API key of " + cmp.Or(ProviderName(row.Kind), row.Kind), Value: row.SealedKey, Scope: KeyScope(row.Kind)})
	}
	rows, err := s.Queries.SealedPilotConnections(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		for kind, value := range map[string][]byte{"headers": row.SealedHeaders, "key": row.SealedKey, "app": row.SealedApp} {
			if len(value) > 0 {
				sealed = append(sealed, provider.Sealed{What: "What Pilot signs in to " + row.Name + " with", Value: value, Scope: ConnectionScope(kind, row.ID)})
			}
		}
	}
	accounts, err := s.Queries.SealedPilotAccounts(ctx)
	for _, row := range accounts {
		sealed = append(sealed, provider.Sealed{What: "People's own sign-ins to Pilot's services", Value: row.SealedToken, Scope: AccountScope(row.ConnectionID, row.PersonID)})
	}
	return sealed, err
}

func ConnectionScope(kind string, id uuid.UUID) []byte {
	return []byte("pilot-connection-" + kind + ":" + id.String())
}

func AccountScope(id, person uuid.UUID) []byte {
	return []byte("pilot-connection-account:" + id.String() + ":" + person.String())
}

// renewing keeps two answers from using up the same refresh token.
var renewing sync.Map

func PerPerson(signIn string) bool { return signIn == "personal" || signIn == "own_key" }

func ConnectionOf(c queries.PilotConnectionsRow) queries.PilotConnection {
	return queries.PilotConnection{ID: c.ID, Url: c.Url, SignIn: c.SignIn, Header: c.Header, SealedKey: c.SealedKey, SealedApp: c.SealedApp, SealedHeaders: c.SealedHeaders,
		Scopes: c.Scopes, AuthorizeUrl: c.AuthorizeUrl, TokenUrl: c.TokenUrl}
}

func (s Service) ConnectionHeaders(c queries.PilotConnection) ([]outside.Header, error) {
	var headers []outside.Header
	if len(c.SealedHeaders) > 0 {
		raw, err := s.IntegrationCipher.Open(nil, nil, c.SealedHeaders, ConnectionScope("headers", c.ID))
		if err != nil || json.Unmarshal(raw, &headers) != nil {
			return nil, errors.New("the saved headers could not be opened")
		}
	} else if len(c.SealedKey) > 0 {
		// Saved before a service could have more than one header.
		key, err := s.IntegrationCipher.Open(nil, nil, c.SealedKey, ConnectionScope("key", c.ID))
		if err != nil {
			return nil, errors.New("the saved key could not be opened")
		}
		value := string(key)
		if strings.EqualFold(c.Header, "Authorization") && !strings.Contains(value, " ") {
			value = "Bearer " + value
		}
		headers = []outside.Header{{Name: c.Header, Value: value}}
	}
	return headers, nil
}

func (s Service) ConnectionWay(c queries.PilotConnection) (outside.Way, error) {
	way := outside.Way{Scopes: strings.Fields(c.Scopes), AuthURL: c.AuthorizeUrl, TokenURL: c.TokenUrl}
	if len(c.SealedApp) > 0 {
		raw, err := s.IntegrationCipher.Open(nil, nil, c.SealedApp, ConnectionScope("app", c.ID))
		if err != nil || json.Unmarshal(raw, &way.App) != nil {
			return way, errors.New("the saved app could not be opened")
		}
	}
	if strings.HasPrefix(s.Origin, "https://") {
		way.Document = s.Origin + ConnectionDocument
	}
	var err error
	way.Headers, err = s.ConnectionHeaders(c)
	return way, err
}

var appTokens sync.Map

type appToken struct {
	// A changed secret or scope needs a new token.
	of    string
	token oauth2.Token
}

func (s Service) outsideService(ctx context.Context, c queries.PilotConnection, person uuid.UUID) (outside.Service, error) {
	service := outside.Service{URL: c.Url}
	way, err := s.ConnectionWay(c)
	if err != nil {
		return service, err
	}
	service.Headers = way.Headers
	token := ""
	switch c.SignIn {
	case "own_key":
		sealed, err := s.Queries.PilotConnectionAccount(ctx, queries.PilotConnectionAccountParams{ConnectionID: c.ID, PersonID: person})
		if errors.Is(err, pgx.ErrNoRows) {
			return service, outside.ErrSignIn
		}
		if err != nil {
			return service, err
		}
		raw, err := s.IntegrationCipher.Open(nil, nil, sealed, AccountScope(c.ID, person))
		var own []outside.Header
		if err != nil || json.Unmarshal(raw, &own) != nil {
			return service, outside.ErrSignIn
		}
		service.Headers = append(service.Headers, own...)
		return service, nil
	case "app":
		of := string(c.SealedApp) + " " + c.Scopes
		if held, ok := appTokens.Load(c.ID); ok {
			if last := held.(appToken); last.of == of && (outside.Account{Token: last.token}).Fresh() {
				token = last.token.AccessToken
				break
			}
		}
		made, err := outside.AppToken(ctx, c.Url, way)
		if err != nil {
			return service, err
		}
		appTokens.Store(c.ID, appToken{of, made})
		token = made.AccessToken
	case "personal":
		if token, err = s.outsideToken(ctx, c, person); err != nil {
			return service, err
		}
	default:
		return service, nil
	}
	service.Headers = append(service.Headers, outside.Header{Name: "Authorization", Value: "Bearer " + token})
	return service, nil
}

func (s Service) outsideToken(ctx context.Context, c queries.PilotConnection, person uuid.UUID) (string, error) {
	held, _ := renewing.LoadOrStore(c.ID.String()+person.String(), &sync.Mutex{})
	lock := held.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()
	sealed, err := s.Queries.PilotConnectionAccount(ctx, queries.PilotConnectionAccountParams{ConnectionID: c.ID, PersonID: person})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", outside.ErrSignIn
	}
	if err != nil {
		return "", err
	}
	raw, err := s.IntegrationCipher.Open(nil, nil, sealed, AccountScope(c.ID, person))
	var account outside.Account
	if err != nil || json.Unmarshal(raw, &account) != nil {
		return "", outside.ErrSignIn
	}
	if account.Fresh() {
		return account.Token.AccessToken, nil
	}
	if account, err = account.Renew(ctx, c.Url); err != nil {
		return "", err
	}
	// Kept even when the person stops the answer now, because the old token may not work any more.
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	count, err := s.Queries.RenewPilotConnectionAccount(save, queries.RenewPilotConnectionAccountParams{ConnectionID: c.ID, PersonID: person, Before: sealed,
		SealedToken: s.IntegrationCipher.Seal(nil, nil, outside.Pack(account), AccountScope(c.ID, person))})
	if err == nil && count == 0 {
		err = outside.ErrSignIn
	}
	return account.Token.AccessToken, err
}
