// Package jira imports the issues of a project of Jira Cloud.
package jira

import (
	"net/url"
	"strings"

	"kam/internal/contracts/points/importer"
	"kam/internal/contracts/provider"
)

const Kind = "jira"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "Jira", Points: []string{importer.Importers.Name}}
}

func (Provider) Register(*provider.Plug) error {
	importer.Importers.Implement(Kind, importer.Importer{Name: "Jira", Open: open})
	return nil
}

func open(r importer.Request) (importer.Source, error) {
	if !importer.Filled(r.Token, r.Email, r.Site, r.Project) {
		return nil, importer.Problem("Enter the Jira site, your email, an API token and the project key.")
	}
	site := strings.TrimSpace(r.Site)
	if !strings.Contains(site, "://") {
		site = "https://" + site
	}
	u, err := url.Parse(site)
	if err != nil || u.Hostname() == "" {
		return nil, importer.Problem("Enter the Jira site as it is in your browser, such as example.atlassian.net.")
	}
	o := importer.Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments, HTTP: importer.Client("https://" + strings.ToLower(u.Host))}
	return NewJira(u.Host, strings.TrimSpace(r.Email), strings.TrimSpace(r.Token), strings.TrimSpace(r.Project), o), nil
}
