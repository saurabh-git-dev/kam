// Package forgejo connects Forgejo as a code host. The API, shared with Gitea, is in internal/libs/gitea.
package forgejo

import (
	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/libs/gitea"
)

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return gitea.Forgejo }

func (Provider) About() provider.About {
	return provider.About{Name: "Forgejo", Points: []string{codehost.Families.Name}}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Implement(gitea.Forgejo, gitea.Family(codehost.Kind{ID: gitea.Forgejo, Name: "Forgejo"}))
	return nil
}
