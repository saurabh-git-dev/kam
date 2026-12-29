// Package linear imports the issues of a Linear team.
package linear

import (
	"strings"

	"kam/internal/contracts/points/importer"
	"kam/internal/contracts/provider"
)

const Kind = "linear"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "Linear", Points: []string{importer.Importers.Name}}
}

func (Provider) Register(*provider.Plug) error {
	importer.Importers.Implement(Kind, importer.Importer{Name: "Linear", Open: open})
	return nil
}

func open(r importer.Request) (importer.Source, error) {
	if !importer.Filled(r.Token, r.Team) {
		return nil, importer.Problem("Enter a Linear API key and the key of the team, such as ENG.")
	}
	o := importer.Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments, HTTP: importer.Client("https://api.linear.app/graphql")}
	return NewLinear(strings.TrimSpace(r.Token), strings.TrimSpace(r.Team), o), nil
}
