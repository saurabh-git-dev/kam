// Package gitea connects Gitea as a code host. The API, shared with Forgejo, is in internal/libs/gitea.
package gitea

import (
	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	api "kam/internal/libs/gitea"
)

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return api.Gitea }

func (Provider) About() provider.About {
	return provider.About{Name: "Gitea", Points: []string{codehost.Families.Name}}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Implement(api.Gitea, api.Family(codehost.Kind{ID: api.Gitea, Name: "Gitea"}))
	return nil
}
