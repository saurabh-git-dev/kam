package imports

import (
	"strings"

	"kam/internal/contracts/points/importer"
)

// Request is what the admin typed to start an import. The secrets in it go to the source and nowhere else.
type Request struct {
	// Source is where to import from; a file comes as a form, not here.
	Source     string `json:"source" check:"required" enum:"@importer"`
	Token      string `json:"token" check:"max=4000"`
	Email      string `json:"email" check:"max=4000"`
	Site       string `json:"site" check:"max=4000"`
	Team       string `json:"team" check:"max=4000"`
	Project    string `json:"project" check:"max=4000"`
	Repository string `json:"repository" check:"max=4000"`
	API        string `json:"api" check:"max=4000"`
	OnlyOpen   bool   `json:"onlyOpen"`
	NoComments bool   `json:"noComments"`
	FileName   string `json:"-"`
	File       []byte `json:"-"`
}

type Inputs struct {
	Site       string `json:"site,omitempty"`
	Team       string `json:"team,omitempty"`
	Project    string `json:"project,omitempty"`
	Repository string `json:"repository,omitempty"`
	API        string `json:"api,omitempty"`
}

// Remembered keeps what may be shown again: never the token, the email or the file.
func (r Request) Remembered() Inputs {
	trim := strings.TrimSpace
	return Inputs{Site: trim(r.Site), Team: trim(r.Team), Project: trim(r.Project), Repository: trim(r.Repository), API: trim(r.API)}
}

// Open gives the source of the importer that the request names, which checks the fields it needs.
func Open(r Request) (importer.Source, error) {
	one, ok := importer.Lookup(r.Source)
	if !ok {
		return nil, importer.Problem("Choose where to import from.")
	}
	return one.Open(importer.Request{Token: r.Token, Email: r.Email, Site: r.Site, Team: r.Team, Project: r.Project, Repository: r.Repository,
		API: r.API, OnlyOpen: r.OnlyOpen, NoComments: r.NoComments, FileName: r.FileName, File: r.File})
}

// fileImporter is the importer that reads a file, which an import's form sends.
func fileImporter() (kind, name string) {
	for _, one := range importer.Importers.All() {
		if one.Impl.File {
			return one.Kind, one.Impl.Name
		}
	}
	return "", ""
}
