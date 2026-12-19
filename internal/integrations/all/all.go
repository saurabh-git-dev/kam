//go:build !kamnoint

// Package all is the one list of providers compiled into kam. Its order is the order they register in, which is the
// order code hosts are asked at an address and listed in the API.
package all

import (
	"sync"

	"kam/internal/contracts/provider"
	"kam/internal/integrations/claude"
	"kam/internal/integrations/forgejo"
	"kam/internal/integrations/gitea"
	githubcode "kam/internal/integrations/github"
	"kam/internal/integrations/gitlab"
	"kam/internal/integrations/openai"
	"kam/internal/integrations/openrouter"
	"kam/internal/integrations/slack"
	githubsignin "kam/internal/signin/github"
	"kam/internal/signin/google"
	"kam/internal/signin/oidc"
)

// All are the providers, in order. GitLab comes first: it answers its probe in its own words, and Gitea's answer is
// read for Forgejo.
var All = []provider.Provider{
	gitlab.New(), gitea.New(), forgejo.New(), githubcode.New(), // code hosts
	claude.New(), openai.New(), openrouter.New(), // models for Pilot
	oidc.New(), google.New(), githubsignin.New(), // sign-in: OpenID Connect is meant when none is named
	slack.New(), // chat
}

var (
	once sync.Once
	err  error
)

// Register registers every provider once. Starting the server, building the routes and tests call it; the calls after
// the first give the first one's result.
func Register() error {
	once.Do(func() { err = provider.Register(All) })
	return err
}

// MustRegister is Register for where a failure is a mistake in the code, such as building the routes.
func MustRegister() {
	if err := Register(); err != nil {
		panic(err)
	}
}
