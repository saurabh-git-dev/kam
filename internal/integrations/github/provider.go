// Package github is GitHub as a code host, at github.com or a GitHub Enterprise server. kam reaches it through a
// GitHub App that an admin registers here, so no admin connects it with an account: its settings, people's own
// accounts, its webhook and the job that keeps the repositories of projects on the App's active installation are all
// in this package, with their store. It reads code, issues and
// pull requests, and their progress, as one person with their user token.
package github

import (
	"context"
	"log"
	"regexp"
	"strings"
	"time"

	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
)

// Kind is GitHub's kind. kam reaches it through its App, not through an admin's account.
const Kind = "github"

// Provider is GitHub on the code-host extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "GitHub", Point: codehost.Families.Name}
}

func (Provider) Register(*provider.Plug) error {
	codehost.Families.Implement(Kind, Family)
	return nil
}

// Hooks adds the webhook that the App sends its events to.
func (Provider) Hooks(p *provider.Plug, hooks provider.Routes, web provider.Web) {
	h := handlers{Bind(p), web}
	hooks.POST(strings.TrimPrefix(WebhookPath, hooksPath), h.GitHubWebhook).Says("An event, sent by GitHub").ReadsRaw("application/json").Returns(202, nil).Returns(204, nil).Problems(400, 401, 413, 500)
}

// Routes adds a person's own GitHub account, and the App in the settings.
func (Provider) Routes(p *provider.Plug, at provider.Addresses) {
	h := handlers{Bind(p), at.Web}
	own := at.Personal
	own.GET("", h.GitHubAccountStatus).Returns(200, GitHubAccountStatusAnswer{})
	own.POST("/authorize", h.StartGitHubAccount).Reads(provider.LinkInput{}).Returns(200, provider.AuthorizeAnswer{}).Problems(400, 409)
	own.GET("/callback", h.FinishGitHubAccount).Says("GitHub sends the browser back here after the caller approves").Query(CallbackQuery{}).Redirects(303)
	own.POST("/unlink", h.UnlinkGitHubAccount).Returns(204, nil)
	own.GET("/repositories", h.GitHubUserRepositories).Query(GitHubUserRepositoriesQuery{}).Returns(200, GitHubUserRepositoriesAnswer{}).Problems(400, 401, 409, 502)
	app := at.Settings
	app.GET("", h.GitHubIntegration).Returns(200, GitHubIntegrationAnswer{}).Problems(500)
	app.POST("", h.SaveGitHubIntegration).Reads(SaveGitHubIntegrationInput{}).Returns(204, nil).Problems(400, 409, 422, 500)
	app.POST("/registration", h.StartGitHubRegistration).Reads(StartGitHubRegistrationInput{}).Returns(200, GitHubRegistrationAnswer{}).Problems(400, 404, 409, 422, 502)
	app.GET("/registration/callback", h.FinishGitHubRegistration).Says("GitHub sends the browser back here with the new App").Query(CallbackQuery{}).Redirects(303)
	app.GET("/installed-repositories", h.GitHubInstallationRepositories).Returns(200, Page[GitHubRepositoryName]{}).Problems(500, 502)
}

// ItemRoutes adds nothing: what GitHub shows of a work item, core's code hosts answer for every host.
func (Provider) ItemRoutes(*provider.Plug, provider.Routes, provider.Web) {}

// Jobs keeps the repositories of projects on the App's active installation: those linked under an earlier one, as after
// a reinstall, follow to it where it can reach them. It runs soon after the start, then every hour.
func (Provider) Jobs(p *provider.Plug) []provider.Job {
	return []provider.Job{{Name: "github installations", First: 30 * time.Second, Every: time.Hour, Round: func(ctx context.Context) {
		if err := Bind(p).FollowInstallations(ctx); err != nil && ctx.Err() == nil {
			log.Printf("GitHub repositories did not follow the active installation yet: %v", err)
		}
	}}}
}

// Family is GitHub, at github.com or a GitHub Enterprise server. kam reaches it through the App, which is its way in.
var Family = codehost.Family{
	Kinds:    []codehost.Kind{{ID: Kind, Name: "GitHub"}},
	Open:     open,
	Find:     find,
	FilePath: filePath,
	Reach:    func(p *provider.Plug) codehost.Reach { return Bind(p) },
}

var filePattern = regexp.MustCompile(`^/([A-Za-z0-9-]{1,39})/([A-Za-z0-9._-]{1,100})/blob/([0-9a-f]{7,64})/(.+)$`)

func filePath(rest string) (path, commit, file string, ok bool) {
	match := filePattern.FindStringSubmatch(rest)
	if match == nil {
		return "", "", "", false
	}
	return match[1] + "/" + match[2], match[3], match[4], true
}
