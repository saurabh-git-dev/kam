package auth

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"kam/internal/contracts/extension"
)

// A Family is one kind of provider that people sign in with, as its provider in internal/signin describes it.
type Family struct {
	// Word names it in the API's operations, such as startOpenIDSignIn.
	Word string
	// Open prepares sign-in with one provider of the family.
	Open func(ctx context.Context, config Config) (Method, error)
	// Settle fills in what the family decides itself, such as the issuer and the scopes, and says what is wrong with
	// OnlyFrom, or "".
	Settle func(*Settings) string
	// OpenID means an OpenID Connect provider that an admin sets up: it can sign people in again, follow their session
	// there, sign them out there, and read roles from the claims.
	OpenID bool
}

// Settings are what an admin chose for a provider, as the family settles them before they are kept.
type Settings struct {
	OnlyFrom, Issuer, Scopes, RolesPath string
	// Roles counts the roles that people get from where they are at the provider.
	Roles int
}

// Families are the kinds of sign-in providers, in their order. The first is the one meant when none is named.
var Families = extension.Point[Family]{Name: "auth"}

// Lookup finds a family by its kind.
func Lookup(kind string) (Family, bool) {
	for _, one := range Families.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Family{}, false
}

// Kinds are the kinds of all families, in their order.
func Kinds() []string {
	var kinds []string
	for _, one := range Families.All() {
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
