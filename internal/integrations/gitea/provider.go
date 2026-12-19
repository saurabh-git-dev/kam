// Package gitea connects Gitea as a code host. The API, shared with Forgejo, is in internal/libs/gitea.
package gitea

import (
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
	api "kam/internal/libs/gitea"
)

// Provider is Gitea on the code-host extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return codehost.Gitea }

func (Provider) About() provider.About {
	return provider.About{Name: "Gitea", Point: codehost.Families.Name}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Families.Implement(codehost.Gitea, api.Family(codehost.Kind{ID: codehost.Gitea, Name: "Gitea"}))
	return nil
}
