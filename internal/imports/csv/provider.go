// Package csv imports the rows of a CSV file that the admin uploads, one work item each.
package csv

import (
	"kam/internal/contracts/points/importer"
	"kam/internal/contracts/provider"
)

const Kind = "csv"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "CSV", Points: []string{importer.Importers.Name}}
}

func (Provider) Register(*provider.Plug) error {
	importer.Importers.Implement(Kind, importer.Importer{Name: "CSV", File: true, Open: open})
	return nil
}

func open(r importer.Request) (importer.Source, error) {
	if len(r.File) == 0 {
		return nil, importer.Problem("Choose a CSV file.")
	}
	return NewCSV(r.FileName, r.File, importer.Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments}), nil
}
