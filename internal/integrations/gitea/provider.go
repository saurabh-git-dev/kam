// Package gitea connects Gitea as a code host. The API, shared with Forgejo, is in internal/libs/gitea.
package gitea

import (
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
	api "kam/internal/libs/gitea"
)

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return codehost.Gitea }

func (Provider) About() provider.About {
	return provider.About{Name: "Gitea", Points: []string{codehost.Families.Name}}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Implement(codehost.Gitea, api.Family(codehost.Kind{ID: codehost.Gitea, Name: "Gitea"}))
	return nil
}
