package auth

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"kam/internal/contracts/extension"
)

type Family struct {
	// Word names it in the API's operations, such as startOpenIDSignIn.
	Word string
	Open func(ctx context.Context, config Config) (Method, error)
	// Settle fills in what the family decides itself, such as the issuer and the scopes, and says what is wrong with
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

// The first family is the one meant when none is named.
var Families = extension.Point[Family]{Name: "auth"}

func Lookup(kind string) (Family, bool) {
	for _, one := range Families.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Family{}, false
}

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
