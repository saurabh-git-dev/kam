// Package provider is how something outside kam plugs in: a code host, an AI model, a chat service, a way to sign in.
// A provider is one package under integrations/<vendor> or signin/<vendor>, listed once in integrations/all, and serves
// every extension point it names in About. Each point's contract defines what a provider implements there; this
// package only lets a provider claim several. It gets what Plug hands it, its own tables included, and never the app, a
// service or another provider (the plan's §4.3; the layout test checks it).
package provider

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
)

type Provider interface {
	// Kind is the provider's name in the data, such as gitlab. Its secrets, errors and webhooks are kept under it.
	Kind() string
	About() About
	// Register gives the extension point what the provider implements. It runs once, at start.
	Register(p *Plug) error
}

type About struct {
	Name string
	// Points are the extension points the provider serves, such as codehost and chat, each once. Register implements
	// each of them; the provider's addresses are in the area of the first that has its own in core.
	Points []string
	// Uses are the host services the provider asks of core (contracts/host), whatever its points: Plug.Cores hands
	// it each of them, and no other.
	Uses []string
}

// kindShape is what a kind may look like: it names tables, secret scopes and addresses.
var kindShape = regexp.MustCompile(`^[a-z][a-z0-9]{1,30}$`)

var (
	mu         sync.RWMutex
	registered []Provider
)

// Lookup finds a registered provider of an extension point by its kind. A kind is unique on each point, and the same
// kind can be on several: one provider that serves them, or a provider for each, such as GitHub for code and for
// sign-in.
func Lookup(point, kind string) (Provider, bool) {
	mu.RLock()
	defer mu.RUnlock()
	for _, p := range registered {
		if p.Kind() == kind && slices.Contains(p.About().Points, point) {
			return p, true
		}
	}
	return nil, false
}

func Registered() []Provider {
	mu.RLock()
	defer mu.RUnlock()
	return slices.Clone(registered)
}

// Register registers each provider in order, once whatever the number of its points. It stops at the first that
// fails, and refuses two of one kind on one point, also one that registered before.
func Register(list []Provider) error {
	seen := map[string]bool{}
	for _, p := range Registered() {
		for _, point := range p.About().Points {
			seen[point+"/"+p.Kind()] = true
		}
	}
	for _, p := range list {
		kind, about := p.Kind(), p.About()
		switch {
		case !kindShape.MatchString(kind):
			return fmt.Errorf("provider %q: a kind is lowercase letters and digits", kind)
		case about.Name == "" || len(about.Points) == 0 || slices.Contains(about.Points, ""):
			return fmt.Errorf("provider %q: About needs its name and points", kind)
		}
		for i, point := range about.Points {
			if seen[point+"/"+kind] || slices.Contains(about.Points[:i], point) {
				return fmt.Errorf("provider %q is listed twice on %s", kind, point)
			}
		}
		for _, point := range about.Points {
			seen[point+"/"+kind] = true
		}
		if err := p.Register(&Plug{Kind: kind}); err != nil {
			return errors.Join(fmt.Errorf("provider %s", kind), err)
		}
		mu.Lock()
		registered = append(registered, p)
		mu.Unlock()
	}
	return nil
}
