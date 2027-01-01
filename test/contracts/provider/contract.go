// Package contract is the one conformance test that every provider runs from its contract_test.go:
// contract.Run(t, New()). It checks what kam relies on, whatever the vendor, and the addresses and jobs that a
// provider adds through Plug.
package contract

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"kam/internal/contracts/points/ai"
	"kam/internal/contracts/points/auth"
	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/points/importer"
	"kam/internal/contracts/points/notification"
	"kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"

	"github.com/gin-gonic/gin"
)

var kindShape = regexp.MustCompile(`^[a-z][a-z0-9]{1,30}$`)

// point is what the contract test knows of an extension point: whether a kind implements it, and its checks.
type point struct {
	has   func(kind string) bool
	check func(t *testing.T, kind string)
}

func found[T any](lookup func(string) (T, bool)) func(string) bool {
	return func(kind string) bool { _, ok := lookup(kind); return ok }
}

var points = map[string]point{
	codehost.Drivers.Name:      {found(codehost.Lookup), codeHost},
	ai.Models.Name:             {found(ai.Lookup), model},
	auth.Drivers.Name:          {found(auth.Lookup), signIn},
	discussion.Drivers.Name:    {found(discussion.Lookup), chatService},
	notification.Channels.Name: {found(notification.Lookup), channel},
	importer.Importers.Name:    {found(importer.Lookup), importerCheck},
	pilot.Surfaces.Name:        {found(pilot.Lookup), surface},
}

// Run checks a provider on each point it names, after registering it if none of them has it yet.
func Run(t *testing.T, p provider.Provider) {
	t.Helper()
	kind, about := p.Kind(), p.About()
	if !kindShape.MatchString(kind) || about.Name == "" || len(about.Points) == 0 {
		t.Fatalf("kind %q, about %+v: a kind is lowercase letters and digits, and About names the provider and its points", kind, about)
	}
	registered := false
	for _, name := range about.Points {
		one, ok := points[name]
		if !ok {
			t.Fatalf("the contract test has no checks for the point %q", name)
		}
		registered = registered || one.has(kind)
	}
	if !registered {
		if err := provider.Register([]provider.Provider{p}); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range about.Points {
		if !points[name].has(kind) {
			t.Fatalf("%s: names the point %s, but does not implement it", kind, name)
		}
		points[name].check(t, kind)
	}
	plugged(t, p)
}

func plugged(t *testing.T, p provider.Provider) {
	t.Helper()
	plug := &provider.Plug{Kind: p.Kind()}
	if a, ok := p.(provider.Addressed); ok {
		hooks, at, item := &routes{}, provider.Addresses{Settings: &routes{}, Personal: &routes{}}, &routes{}
		a.Hooks(plug, hooks, nil)
		a.Routes(plug, at)
		a.ItemRoutes(plug, item, nil)
		all := slices.Concat(hooks.all(), at.Settings.(*routes).all(), at.Personal.(*routes).all(), item.all())
		if len(all) == 0 {
			t.Errorf("%s: addressed, but adds no address", p.Kind())
		}
		for _, one := range all {
			if one.handler == nil || !one.answers || (one.path != "" && !strings.HasPrefix(one.path, "/")) {
				t.Errorf("%s: %s %q needs a handler, a path below its group and what it answers", p.Kind(), one.method, one.path)
			}
		}
	}
	if s, ok := p.(provider.Scheduled); ok {
		for _, job := range s.Jobs(plug) {
			if job.Name == "" || job.Every <= 0 || job.First < 0 || job.Round == nil {
				t.Errorf("%s: job %+v needs a name, a round and a time to run again", p.Kind(), job)
			}
		}
	}
}

type routes struct {
	prefix string
	routes *[]*route
}

type route struct {
	method, path string
	handler      gin.HandlerFunc
	answers      bool
}

func (r *routes) all() []*route {
	if r.routes == nil {
		return nil
	}
	return *r.routes
}

func (r *routes) Group(path string) provider.Routes {
	if r.routes == nil {
		r.routes = &[]*route{}
	}
	return &routes{r.prefix + path, r.routes}
}

func (r *routes) add(method, path string, handler gin.HandlerFunc) provider.Route {
	if r.routes == nil {
		r.routes = &[]*route{}
	}
	one := &route{method: method, path: r.prefix + path, handler: handler}
	*r.routes = append(*r.routes, one)
	return one
}

func (r *routes) GET(path string, handler gin.HandlerFunc) provider.Route {
	return r.add("GET", path, handler)
}
func (r *routes) POST(path string, handler gin.HandlerFunc) provider.Route {
	return r.add("POST", path, handler)
}

func (r *route) Says(string) provider.Route      { return r }
func (r *route) Reads(any) provider.Route        { return r }
func (r *route) ReadsRaw(string) provider.Route  { return r }
func (r *route) Query(any) provider.Route        { return r }
func (r *route) Problems(...int) provider.Route  { return r }
func (r *route) Named(string) provider.Route     { return r }
func (r *route) Comments() provider.Route        { return r }
func (r *route) Returns(int, any) provider.Route { r.answers = true; return r }
func (r *route) Redirects(int) provider.Route    { r.answers = true; return r }
func (r *route) Raw(int, string) provider.Route  { r.answers = true; return r }

func codeHost(t *testing.T, kind string) {
	t.Helper()
	var driver codehost.Driver
	for _, one := range codehost.Drivers.All() {
		if one.Kind == kind {
			driver = one.Impl
		}
	}
	switch {
	case driver.ID != kind || driver.Name == "":
		t.Fatalf("%s: the driver needs its own kind as its ID, and a name", kind)
	case driver.Open == nil || driver.Detect == nil || driver.FilePath == nil:
		t.Fatalf("%s: the driver needs Open, Detect and FilePath", kind)
	}
	if found, ok := codehost.Lookup(kind); !ok || found.ID != kind {
		t.Errorf("%s: Lookup does not give this driver", kind)
	}
	if host, err := codehost.Open(kind, "https://code.example.test", ""); err != nil || host == nil {
		t.Errorf("%s: opens without a token for what needs no account: %v", kind, err)
	}
	if _, _, _, ok := driver.FilePath("/"); ok {
		t.Errorf("%s: reads a file from an address without one", kind)
	}
	if driver.AppAccess != nil {
		app(t, kind)
	}
	// An address that is no host is not taken for one, and hears no token.
	var mu sync.Mutex
	var heard []string
	nothing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		for name := range r.Header {
			if slices.Contains([]string{"Authorization", "Private-Token"}, name) {
				heard = append(heard, name)
			}
		}
		http.NotFound(w, r)
	}))
	defer nothing.Close()
	found, err := driver.Detect(t.Context(), nothing.URL, "secret-token")
	if found {
		t.Errorf("%s: took an address that is no host for one (%v)", kind, err)
	}
	if len(heard) > 0 {
		t.Errorf("%s: sent %v to an address that did not answer like a host", kind, heard)
	}
}

// refusing answers every request as an API does to a wrong key, and keeps where they went.
type refusing struct{ sent []string }

func (r *refusing) RoundTrip(req *http.Request) (*http.Response, error) {
	r.sent = append(r.sent, req.URL.Scheme+"://"+req.URL.Host)
	return &http.Response{StatusCode: 401, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"error":{"message":"bad key"}}`)), Request: req}, nil
}

func model(t *testing.T, kind string) {
	t.Helper()
	m, _ := ai.Lookup(kind)
	way := &refusing{}
	s := ai.Settings{HTTP: &http.Client{Transport: way}, Key: "wrong-key-for-tests", Model: "some-model"}
	turn := ai.Turn{Rules: "Rules", History: []ai.Message{{Role: "user", Content: ai.Pack(ai.Block{Kind: ai.KindText, Text: "Hi"})}},
		MaxTokens: 100, Effort: "medium", Said: func(string) {}, Looked: func(ai.Step, bool) {}}
	reply, chat := m.Chat(t.Context(), s, turn)
	answer, complete := m.Complete(t.Context(), s, ai.Request{System: "S", Prompt: "P", MaxTokens: 100, Schema: map[string]any{"type": "object"}})
	for what, err := range map[string]error{"Check": m.Check(t.Context(), s), "Chat": chat, "Complete": complete} {
		if !errors.Is(err, ai.ErrKey) || ai.Failure(err) != "key" {
			t.Errorf("%s: %s with a wrong key gives %v, not the key failure", kind, what, err)
		}
	}
	if reply.Usage.Tokens() != 0 || answer.Usage.Tokens() != 0 {
		t.Errorf("%s: a refused call reported usage: %+v, %+v", kind, reply.Usage, answer.Usage)
	}
	for _, to := range way.sent {
		if !strings.HasPrefix(to, "https://") {
			t.Errorf("%s: called %s without https", kind, to)
		}
	}
	if len(way.sent) == 0 {
		t.Errorf("%s: called nothing with the client it was given", kind)
	}
	defaults(t, kind, m.Defaults())
}

// defaults checks the models a provider ships with, which fill its registry: each named once, with limits and prices
// that can be true, and price steps that rise.
func defaults(t *testing.T, kind string, list []ai.ModelInfo) {
	t.Helper()
	efforts := []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}
	seen := map[string]bool{}
	for _, m := range list {
		if m.ID == "" || m.Name == "" || seen[m.ID] || strings.ContainsFunc(m.ID, func(r rune) bool { return r <= 32 || r > 126 }) {
			t.Errorf("%s: the default model %q (%q) needs a name and an id of its own without spaces", kind, m.ID, m.Name)
		}
		seen[m.ID] = true
		for what, n := range map[string]*int32{"context window": m.ContextWindow, "input limit": m.MaxInputTokens, "output limit": m.MaxOutputTokens} {
			if n != nil && *n < 1 {
				t.Errorf("%s: %s has a %s of %d", kind, m.ID, what, *n)
			}
		}
		if m.ContextWindow != nil && m.MaxInputTokens != nil && *m.MaxInputTokens > *m.ContextWindow {
			t.Errorf("%s: %s reads more than its context window", kind, m.ID)
		}
		for _, level := range m.EffortLevels {
			if !slices.Contains(efforts, level) {
				t.Errorf("%s: %s has the unknown effort %q", kind, m.ID, level)
			}
		}
		types := map[string]bool{}
		for _, one := range m.Reads {
			if len(one.Types) == 0 || one.MaxSize < 0 || one.MaxPages < 0 {
				t.Errorf("%s: what %s reads needs types, and limits above zero: %+v", kind, m.ID, one)
			}
			for _, name := range one.Types {
				if parsed, _, err := mime.ParseMediaType(name); err != nil || parsed != name || types[name] {
					t.Errorf("%s: %s reads %q, which is no media type or is listed twice", kind, m.ID, name)
				}
				types[name] = true
			}
		}
		if m.InputPrice == nil || m.OutputPrice == nil {
			t.Errorf("%s: %s has no input or output price, so it could not be turned on", kind, m.ID)
		}
		for what, p := range map[string]*float64{"input": m.InputPrice, "output": m.OutputPrice, "cache read": m.CacheReadPrice, "cache write": m.CacheWritePrice} {
			if p != nil && (*p < 0 || *p > 10_000) {
				t.Errorf("%s: %s has a %s price of %v dollars per million tokens", kind, m.ID, what, *p)
			}
		}
		last := int32(0)
		for _, tier := range m.PriceTiers {
			if tier.MinPromptTokens <= last || tier.Input < 0 || tier.Output < 0 {
				t.Errorf("%s: the price steps of %s must rise and have prices: %+v", kind, m.ID, tier)
			}
			last = tier.MinPromptTokens
		}
	}
}

// signIn checks a sign-in driver: it settles what it decides itself, refuses places it cannot read, and
// sends people and its own calls only over https.
func signIn(t *testing.T, kind string) {
	t.Helper()
	driver, _ := auth.Lookup(kind)
	if driver.ID != kind || driver.Name == "" || driver.Word == "" || driver.Open == nil || driver.Settle == nil {
		t.Fatalf("%s: a driver needs its kind as its ID, a name, its word, Open and Settle", kind)
	}
	settings := auth.Settings{Issuer: "https://id.example.test", Scopes: "profile", OnlyFrom: "not a place!"}
	problem := driver.Settle(&settings)
	switch {
	case settings.Scopes == "":
		t.Errorf("%s: settled no scopes", kind)
	case auth.Issuer(settings.Issuer) != nil:
		t.Errorf("%s: settled the issuer %q", kind, settings.Issuer)
	case problem == "" && settings.OnlyFrom != "":
		t.Errorf("%s: kept places it cannot read: %q", kind, settings.OnlyFrom)
	}
	sent := &refusing{}
	auth.Transport = sent
	defer func() { auth.Transport = nil }()
	config := auth.Config{Kind: kind, Issuer: settings.Issuer, ClientID: "kam", ClientSecret: "secret", RedirectURL: "https://kam.example.test/back", Scopes: settings.Scopes}
	method, err := driver.Open(context.Background(), config)
	if err == nil {
		if begin := method.Begin("state", "nonce", "verifier-verifier-verifier-verifier-verifier"); !strings.HasPrefix(begin, "https://") {
			t.Errorf("%s: sends people to %q", kind, begin)
		}
	}
	for _, to := range sent.sent {
		if !strings.HasPrefix(to, "https://") {
			t.Errorf("%s: called %s without https", kind, to)
		}
	}
}

// app checks a driver whose hosts kam reaches through an app: no admin connects one, and a host reads its own
// addresses and no other host's.
func app(t *testing.T, kind string) {
	t.Helper()
	if slices.ContainsFunc(codehost.Connected(), func(d codehost.Driver) bool { return d.ID == kind }) {
		t.Errorf("%s: a driver reached through an app is no kind to connect", kind)
	}
	address := "https://code.example.test"
	if _, ok := codehost.ReadLink(kind, address, "https://other.example.test/team/shop/issues/3"); ok {
		t.Errorf("%s: read a link of another host", kind)
	}
	host, err := codehost.Open(kind, address, "")
	if err != nil {
		t.Fatalf("%s: %v", kind, err)
	}
	for _, sort := range []string{codehost.Issue, codehost.PullRequest} {
		link, ok := codehost.ReadLink(kind, address, host.SubjectURL("team/shop", sort, 3))
		if !ok || link.Path != "team/shop" || link.Kind != sort || link.Number != 3 {
			t.Errorf("%s: does not read its own address of a %s", kind, sort)
		}
	}
}

func chatService(t *testing.T, kind string) {
	t.Helper()
	driver, _ := discussion.Lookup(kind)
	if driver.ID != kind || driver.Name == "" {
		t.Fatalf("%s: the driver names its own kind and what people call it: %q %q", kind, driver.ID, driver.Name)
	}
	seen := 0
	for _, one := range discussion.Drivers.All() {
		if one.Impl.ID == kind {
			seen++
		}
		if one.Kind != one.Impl.ID {
			t.Errorf("%s: implemented the point as %q", one.Impl.ID, one.Kind)
		}
	}
	if seen != 1 {
		t.Errorf("%s: %d drivers of this kind", kind, seen)
	}
	if driver.History != nil && driver.File == nil {
		t.Errorf("%s: a driver that gives the messages of a channel opens their files too", kind)
	}
}

func channel(t *testing.T, kind string) {
	t.Helper()
	ch, _ := notification.Lookup(kind)
	if ch.Name == "" || ch.Send == nil || ch.StoresNotices {
		t.Errorf("%s: a channel names itself and sends; only core's inbox keeps notices", kind)
	}
	if b := ch.Timing.Bundle; b != notification.Item && b != notification.All {
		t.Errorf("%s: bundles %q, not item or all", kind, b)
	}
	for _, d := range ch.Timing.Digests {
		if d != notification.EveryDay && d != notification.EveryWeek && d != notification.EveryMonth {
			t.Errorf("%s: no digest %q", kind, d)
		}
	}
	for _, rule := range ch.Defaults {
		if len(rule.Events) == 0 {
			t.Errorf("%s: a default rule without events", kind)
		}
	}
}

// surface checks a place where people talk with Pilot: it is named for people, posts its answers, and says how it
// writes text.
func surface(t *testing.T, kind string) {
	t.Helper()
	one, _ := pilot.Lookup(kind)
	if one.Label == "" || one.Post == nil {
		t.Errorf("%s: a surface has a label and posts its answers", kind)
	}
	if m := one.Shows.Markup; m != "markdown" && m != "plain" {
		t.Errorf("%s: writes text as %q, not markdown or plain", kind, m)
	}
}

// importerCheck checks an importer: it names its tracker, and refuses a request without the fields it needs in words
// for the admin, without calling anyone.
func importerCheck(t *testing.T, kind string) {
	t.Helper()
	one, _ := importer.Lookup(kind)
	if one.Name == "" || one.Open == nil {
		t.Fatalf("%s: an importer needs its name and Open", kind)
	}
	if one.Accounts != "" && !kindShape.MatchString(one.Accounts) {
		t.Errorf("%s: matches logins at %q, which is no kind of code host", kind, one.Accounts)
	}
	if one.File != (one.Reads != nil) {
		t.Errorf("%s: an importer of files, and only one, says with Reads which files it reads", kind)
	}
	source, err := one.Open(importer.Request{})
	var problem importer.Problem
	if source != nil || !errors.As(err, &problem) || problem == "" {
		t.Errorf("%s: opened an empty request (%v), or refused it without a Problem", kind, err)
	}
}
