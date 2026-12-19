// Package forgejo connects Forgejo as a code host. The API, shared with Gitea, is in internal/libs/gitea.
package forgejo

import (
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/libs/gitea"
)

// Provider is Forgejo on the code-host extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return codehost.Forgejo }

func (Provider) About() provider.About {
	return provider.About{Name: "Forgejo", Point: codehost.Families.Name}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Families.Implement(codehost.Forgejo, gitea.Family(codehost.Kind{ID: codehost.Forgejo, Name: "Forgejo"}))
	return nil
}
