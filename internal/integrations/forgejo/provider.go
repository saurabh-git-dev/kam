// Package forgejo connects Forgejo as a code host. The API, shared with Gitea, is in internal/libs/gitea.
package forgejo

import (
	"context"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/libs/gitea"
)

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return gitea.Forgejo }

func (Provider) About() provider.About {
	return provider.About{Name: "Forgejo", Points: []string{codehost.Drivers.Name}}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Implement(Driver)
	return nil
}

// Driver is Forgejo's: a Forgejo host answers to it and to no other kind.
var Driver = codehost.Driver{
	ID:   gitea.Forgejo,
	Name: "Forgejo",
	Open: gitea.Open,
	Detect: func(ctx context.Context, address, token string) (bool, error) {
		kind, err := gitea.Detect(ctx, address, token)
		return kind == gitea.Forgejo, err
	},
	FilePath: gitea.FilePath,
}
