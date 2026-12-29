package codehost

import (
	"context"
	"fmt"
	"strings"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/points/bot"
	"kam/internal/contracts/provider"
)

// Family is one kind of host software and what kam needs to talk to it. A family can answer to more than one kind:
// Forgejo is a kind of the Gitea family.
type Family struct {
	// Kinds are the kinds of this family, the family's own first.
	Kinds []Kind
	// Open gives the adapter of a host of one of the kinds. The token may be empty for what needs no account.
	Open func(kind, address, token string) (Host, error)
	// Find says which of the kinds answers at an address, or "" when none does. The token is only sent after the
	// address answered like a host of this family.
	Find func(ctx context.Context, address, token string) (string, error)
	// FilePath reads the path of the web address of a file at a commit: the repository, the commit and the file.
	FilePath func(rest string) (path, commit, file string, ok bool)
	// Reach is set for a family whose hosts kam reaches through an app that its provider keeps, such as GitHub's
	// App: the app is the host's way in, so no admin connects such a host with an account, and its row in the hosts
	// has no token. It gives the app as one kam reaches it, with what the Plug of that kam hands the provider.
	Reach func(p *provider.Plug) Reach
	// Reference says how people write a link to an issue or pull request of this family, from the kind and the number
	// as kam keeps them: a word and a reference. Nil gives "PR" or "issue", and "#12".
	Reference func(kind string, number int64) (word, ref string)
}

type Reader interface {
	Code
	Reviewed
}

type Kind struct{ ID, Name string }

func (f Family) Name() string { return f.Kinds[0].ID }

func (f Family) Names(word string) string {
	names := make([]string, len(f.Kinds))
	for i, k := range f.Kinds {
		names[i] = k.Name
	}
	return strings.Join(names, " "+word+" ")
}

// Families is the extension point of code hosts. Each code-host integration in internal/integrations implements it with its family,
// in the order of integrations/all, which is the order Find asks them in.
var Families = extension.Point[Family]{Name: "codehost"}

func families() []Family {
	var all []Family
	for _, one := range Families.All() {
		all = append(all, one.Impl)
	}
	return all
}

// Connected are the families that an admin connects with an account, in order: every family but those reached through
// an app.
func Connected() []Family {
	var all []Family
	for _, f := range families() {
		if f.Reach == nil {
			all = append(all, f)
		}
	}
	return all
}

// Kinds are the kinds of every family, those reached through an app too.
func Kinds() []string {
	var all []string
	for _, f := range families() {
		for _, k := range f.Kinds {
			all = append(all, k.ID)
		}
	}
	return all
}

func Lookup(kind string) (Family, bool) {
	for _, f := range families() {
		for _, k := range f.Kinds {
			if k.ID == kind {
				return f, true
			}
		}
	}
	return Family{}, false
}

// Reference is how people write a link to an issue or pull request on a host of a kind. See Family.Reference.
func Reference(hostKind, kind string, number int64) (word, ref string) {
	if f, ok := Lookup(hostKind); ok && f.Reference != nil {
		return f.Reference(kind, number)
	}
	if kind == Issue {
		return "issue", fmt.Sprintf("#%d", number)
	}
	return "PR", fmt.Sprintf("#%d", number)
}

func Name(kind string) string {
	for _, f := range families() {
		for _, k := range f.Kinds {
			if k.ID == kind {
				return k.Name
			}
		}
	}
	return ""
}

// Implement registers the family of a kind, with the bot that each host of that kind has. The bot completes items
// when their pull requests are merged, with its own role in each project that adds it.
func Implement(kind string, f Family) {
	Families.Implement(kind, f)
	name := kind
	for _, k := range f.Kinds {
		if k.ID == kind {
			name = k.Name
		}
	}
	bot.Bots.Implement(kind, bot.Bot{Key: kind, Name: name, Access: bot.Own, PerConnection: true,
		Description: "Acts for each " + name + " connection: completes items when their pull requests are merged."})
}
