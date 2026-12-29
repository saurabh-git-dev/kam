// Package gitlab connects gitlab.com and GitLab on an own server as code hosts.
package gitlab

import (
	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
)

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "GitLab", Points: []string{codehost.Families.Name}}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Implement(Kind, Family)
	return nil
}
