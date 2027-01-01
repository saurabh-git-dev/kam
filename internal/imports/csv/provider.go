// Package csv imports the rows of a CSV file that the admin uploads, one work item each.
package csv

import (
	"bytes"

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
	importer.Importers.Implement(Kind, importer.Importer{Name: "CSV", File: true, Reads: reads, Open: open})
	return nil
}

// reads takes every file, so the importers of files with a shape of their own register before this one.
func reads(string, []byte) bool { return true }

func open(r importer.Request) (importer.Source, error) {
	if len(r.File) == 0 {
		return nil, importer.Problem("Choose a CSV file.")
	}
	if start := bytes.TrimSpace(r.File); bytes.HasPrefix(start, []byte("{")) || bytes.HasPrefix(start, []byte("PK\x03\x04")) {
		return nil, importer.Problem("This file cannot be read. Choose a CSV file, or the JSON export of a board.")
	}
	return NewCSV(r.FileName, r.File, importer.Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments}), nil
}
