// Package gitea connects Gitea as a code host. The API, shared with Forgejo, is in internal/libs/gitea.
package gitea

import (
	"context"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	api "kam/internal/libs/gitea"
)

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return api.Gitea }

func (Provider) About() provider.About {
	return provider.About{Name: "Gitea", Points: []string{codehost.Drivers.Name}}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Implement(Driver)
	return nil
}

// Driver is Gitea's: a Gitea host answers to it and to no other kind.
var Driver = codehost.Driver{
	ID:   api.Gitea,
	Name: "Gitea",
	Open: api.Open,
	Detect: func(ctx context.Context, address, token string) (bool, error) {
		kind, err := api.Detect(ctx, address, token)
		return kind == api.Gitea, err
	},
	FilePath: api.FilePath,
}
