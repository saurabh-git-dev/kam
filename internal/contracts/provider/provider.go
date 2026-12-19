// Package provider is how something outside kam plugs in: a code host, an AI model, later chat and sign-in. A
// provider is one package under <point>/providers/<vendor>, listed once in integrations/all. It gets what Plug hands it,
// its own tables included, and never the app, a service or another provider (the plan's §4.3; the layout test checks
// it).
package provider

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
)

// Provider is one vendor on one extension point.
type Provider interface {
	// Kind is the provider's name in the data, such as gitlab. Its secrets, errors and webhooks are kept under it.
	Kind() string
	// About is what people and Pilot need to know about it.
	About() About
	// Register gives the extension point what the provider implements. It runs once, at start.
	Register(p *Plug) error
}

// About describes a provider.
type About struct {
	// Name is what people call it, such as GitLab.
	Name string
	// Point is the extension point it implements, such as codehost or inference.
	Point string
}

// kindShape is what a kind may look like: it names tables, secret scopes and addresses.
var kindShape = regexp.MustCompile(`^[a-z][a-z0-9]{1,30}$`)

var (
	mu         sync.RWMutex
	registered []Provider
)

// Lookup finds a registered provider of an extension point by its kind. One vendor can have a provider on each point,
// such as GitHub for code and for sign-in, under the same kind.
func Lookup(point, kind string) (Provider, bool) {
	mu.RLock()
	defer mu.RUnlock()
	for _, p := range registered {
		if p.Kind() == kind && p.About().Point == point {
			return p, true
		}
	}
	return nil, false
}

// Registered are the providers that registered, in order.
func Registered() []Provider {
	mu.RLock()
	defer mu.RUnlock()
	return slices.Clone(registered)
}

// Register registers each provider in order. It stops at the first that fails, and refuses two of one kind on one
// point, also one that registered before.
func Register(list []Provider) error {
	seen := map[string]bool{}
	for _, p := range Registered() {
		seen[p.About().Point+"/"+p.Kind()] = true
	}
	for _, p := range list {
		kind := p.Kind()
		switch {
		case !kindShape.MatchString(kind):
			return fmt.Errorf("provider %q: a kind is lowercase letters and digits", kind)
		case p.About().Name == "" || p.About().Point == "":
			return fmt.Errorf("provider %q: About needs its name and point", kind)
		case seen[p.About().Point+"/"+kind]:
			return fmt.Errorf("provider %q is listed twice", kind)
		}
		seen[p.About().Point+"/"+kind] = true
		if err := p.Register(&Plug{Kind: kind}); err != nil {
			return errors.Join(fmt.Errorf("provider %s", kind), err)
		}
		mu.Lock()
		registered = append(registered, p)
		mu.Unlock()
	}
	return nil
}
