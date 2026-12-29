// Package github imports the issues of a repository on GitHub or GitHub Enterprise. It is separate from GitHub as a
// code host and for sign-in.
package github

import (
	"strings"

	"kam/internal/contracts/points/importer"
	"kam/internal/contracts/provider"
	"kam/internal/platform/outside"
)

const Kind = "github"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "GitHub", Points: []string{importer.Importers.Name}}
}

// Register names GitHub's code-host kind for the logins: people match by the GitHub accounts they linked in kam.
func (Provider) Register(*provider.Plug) error {
	importer.Importers.Implement(Kind, importer.Importer{Name: "GitHub", Accounts: "github", Open: open})
	return nil
}

func open(r importer.Request) (importer.Source, error) {
	// The token may be left out for a public repository.
	if !importer.Filled(r.Repository) {
		return nil, importer.Problem("Enter the repository as owner/name.")
	}
	api := "https://api.github.com"
	if strings.TrimSpace(r.API) != "" {
		base, err := outside.BaseAddress(r.API)
		if err != nil {
			return nil, importer.Problem("Enter the GitHub API address in full, such as https://github.example.com/api/v3.")
		}
		api = base
	}
	o := importer.Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments, HTTP: importer.Client(api)}
	return NewGitHub(api, strings.TrimSpace(r.Token), strings.TrimSpace(r.Repository), o), nil
}
