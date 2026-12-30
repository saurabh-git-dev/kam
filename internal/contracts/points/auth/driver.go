package auth

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"kam/internal/contracts/extension"
)

// Driver is one way to sign in that kam speaks, such as Google or any OpenID Connect provider.
type Driver struct {
	// ID is the kind that kam stores, such as google; Name is how people know it, such as Google.
	ID, Name string
	// Word names it in the API's operations, such as startOpenIDSignIn.
	Word string
	Open func(ctx context.Context, config Config) (Method, error)
	// Settle fills in what the driver decides itself, such as the issuer and the scopes, and says what is wrong with
	// OnlyFrom, or "".
	Settle func(*Settings) string
	// OpenID means an OpenID Connect provider that an admin sets up: it can sign people in again, follow their session
	// there, sign them out there, and read roles from the claims.
	OpenID bool
}

type Settings struct {
	OnlyFrom, Issuer, Scopes, RolesPath string
	// Roles counts the roles that people get from where they are at the provider.
	Roles int
}

// The first driver is the one meant when none is named.
var Drivers = extension.Point[Driver]{Name: "auth"}

// Implement registers the driver of a kind.
func Implement(d Driver) {
	Drivers.Implement(d.ID, d)
}

func Lookup(kind string) (Driver, bool) {
	for _, one := range Drivers.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Driver{}, false
}

func Kinds() []string {
	var kinds []string
	for _, one := range Drivers.All() {
		kinds = append(kinds, one.Kind)
	}
	return kinds
}

// Places reads the domains or organizations that people have to be from: separated by spaces or commas, each
// matching shape, at most 50. They come back sorted, once each.
func Places(raw string, shape *regexp.Regexp) ([]string, bool) {
	from := strings.Fields(strings.ToLower(strings.ReplaceAll(raw, ",", " ")))
	ok := len(from) <= 50 && !slices.ContainsFunc(from, func(one string) bool { return !shape.MatchString(one) })
	slices.Sort(from)
	return slices.Compact(from), ok
}
