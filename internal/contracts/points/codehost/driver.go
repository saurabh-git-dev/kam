package codehost

import (
	"context"
	"fmt"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/points/bot"
	"kam/internal/contracts/provider"
)

// Driver is one kind of host software and what kam needs to talk to it. Each kind has a driver of its own, also where
// two kinds speak one API, as Gitea and Forgejo do: their shared code is a library.
type Driver struct {
	// ID is the kind that kam stores, such as gitlab; Name is how people know it, such as GitLab.
	ID, Name string
	// Open gives the adapter of a host of this kind. The token may be empty for what needs no account.
	Open func(address, token string) (Host, error)
	// Detect says whether a host of this kind answers at an address, and of no other kind. The token is only sent
	// after the address answered like a host of this kind.
	Detect func(ctx context.Context, address, token string) (bool, error)
	// FilePath reads the path of the web address of a file at a commit: the repository, the commit and the file.
	FilePath func(rest string) (path, commit, file string, ok bool)
	// AppAccess is set for a driver whose hosts kam reaches through an app that its provider keeps, such as GitHub's
	// App: the app is the host's way in, so no admin connects such a host with an account, and its row in the hosts
	// has no token. It gives the app as one kam reaches it, with what the Plug of that kam hands the provider.
	AppAccess func(p *provider.Plug) AppAccess
	// Reference says how people write a link to an issue or pull request of this kind, from the kind of the subject and
	// the number as kam keeps them: a word and a reference. Nil gives "PR" or "issue", and "#12".
	Reference func(kind string, number int64) (word, ref string)
}

type Reader interface {
	Code
	Reviewed
}

// Drivers is the extension point of code hosts. Each code-host integration in internal/integrations implements it with
// its driver, in the order of integrations/all, which is the order Detect asks them in.
var Drivers = extension.Point[Driver]{Name: "codehost"}

func drivers() []Driver {
	var all []Driver
	for _, one := range Drivers.All() {
		all = append(all, one.Impl)
	}
	return all
}

// Connected are the drivers of the hosts that an admin connects with an account, in order: every driver but those
// reached through an app.
func Connected() []Driver {
	var all []Driver
	for _, d := range drivers() {
		if d.AppAccess == nil {
			all = append(all, d)
		}
	}
	return all
}

// Kinds are the kinds of every driver, those reached through an app too.
func Kinds() []string {
	var all []string
	for _, d := range drivers() {
		all = append(all, d.ID)
	}
	return all
}

func Lookup(kind string) (Driver, bool) {
	for _, d := range drivers() {
		if d.ID == kind {
			return d, true
		}
	}
	return Driver{}, false
}

// Reference is how people write a link to an issue or pull request on a host of a kind. See Driver.Reference.
func Reference(hostKind, kind string, number int64) (word, ref string) {
	if d, ok := Lookup(hostKind); ok && d.Reference != nil {
		return d.Reference(kind, number)
	}
	if kind == Issue {
		return "issue", fmt.Sprintf("#%d", number)
	}
	return "PR", fmt.Sprintf("#%d", number)
}

func Name(kind string) string {
	d, _ := Lookup(kind)
	return d.Name
}

// Implement registers the driver of a kind, with the bot that each host of that kind has. The bot completes items when
// their pull requests are merged, with its own role in each project that adds it.
func Implement(d Driver) {
	Drivers.Implement(d.ID, d)
	bot.Bots.Implement(d.ID, bot.Bot{Key: d.ID, Name: d.Name, Access: bot.Own, PerConnection: true,
		Description: "Acts for each " + d.Name + " connection: completes items when their pull requests are merged."})
}
