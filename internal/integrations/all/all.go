//go:build !kamnoint

// Package all is the one list of providers compiled into kam. Its order is the order they register in, which is the
// order code hosts are asked at an address and listed in the API.
package all

import (
	"sync"

	"kam/internal/contracts/provider"
	"kam/internal/imports/csv"
	githubimport "kam/internal/imports/github"
	"kam/internal/imports/jira"
	"kam/internal/imports/linear"
	"kam/internal/imports/trello"
	"kam/internal/integrations/anthropic"
	"kam/internal/integrations/forgejo"
	"kam/internal/integrations/gemini"
	"kam/internal/integrations/gitea"
	githubcode "kam/internal/integrations/github"
	"kam/internal/integrations/gitlab"
	"kam/internal/integrations/openai"
	"kam/internal/integrations/slack"
	githubsignin "kam/internal/signin/github"
	"kam/internal/signin/google"
	"kam/internal/signin/oidc"
)

// All are the providers, in order. GitLab comes first: it answers its probe in its own words, and Gitea's answer is
// read for Forgejo.
var All = []provider.Provider{
	gitlab.New(), gitea.New(), forgejo.New(), githubcode.New(), // code hosts
	anthropic.New(), openai.New(), gemini.New(), // models for Pilot
	oidc.New(), google.New(), githubsignin.New(), // sign-in: OpenID Connect is meant when none is named
	slack.New(),                                  // chat
	linear.New(), jira.New(), githubimport.New(), // importers of work items, apart from the integrations
	trello.New(), csv.New(), // importers that read a file; CSV takes any file, so it comes last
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

func MustRegister() {
	if err := Register(); err != nil {
		panic(err)
	}
}
