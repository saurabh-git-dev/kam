// Package gitlab connects gitlab.com and GitLab on an own server as code hosts.
package gitlab

import (
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
)

// Provider is GitLab on the code-host extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return codehost.GitLab }

func (Provider) About() provider.About {
	return provider.About{Name: "GitLab", Point: codehost.Families.Name}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Families.Implement(codehost.GitLab, Family)
	return nil
}
