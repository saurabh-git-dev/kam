package codehosts

import (
	"context"
	"errors"
	"log"
	"slices"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/codehosts/queries"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// The repositories of a project, from every code host (ATL-229). Only someone who may manage them sees the list, and
// a repository's name only when their own account at its host can open it, as with the links on items.

// ProjectRepositories lists a project's repositories and the hosts that more can be added from.
func (s Handlers) ProjectRepositories(c *gin.Context) {
	key, person := c.Param("key"), base.Me(c)
	ctx := c.Request.Context()
	if _, err := s.Queries.RepositoryProject(ctx, queries.RepositoryProjectParams{Key: key, Actor: person.ID}); err != nil {
		base.ItemError(c, err)
		return
	}
	rows, err := s.Queries.ProjectRepositoryList(ctx, queries.ProjectRepositoryListParams{Key: key, Actor: person.ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := ProjectRepositoriesAnswer{Repositories: []ProjectRepository{}, Hosts: []RepositoryHost{}}
	hosts, err := s.repositoryHosts(ctx, person)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer.Hosts = hosts
	// What this person's own account at each host can open. A host that does not answer hides its names.
	open := map[string][]RepositoryChoice{}
	for _, row := range rows {
		if _, done := open[row.Host]; done {
			continue
		}
		found, err := s.Service.PersonRepositories(ctx, person, row.Host)
		if err != nil && !errors.Is(err, ErrNoAccount) && !errors.Is(err, ErrNotInstalled) {
			log.Printf("The repositories of a person could not be listed: %v", err)
		}
		open[row.Host] = found
	}
	for _, row := range rows {
		one := ProjectRepository{Host: row.Host, HostName: row.HostName, HostKind: row.HostKind, RepositoryID: row.RepositoryID,
			State: row.State, Hidden: true, LinkPullRequests: row.LinkPullRequests, LinkIssues: row.LinkIssues,
			LinkBranches: row.LinkBranches, LinkCommits: row.LinkCommits}
		if i := slices.IndexFunc(open[row.Host], func(r RepositoryChoice) bool { return r.ID == row.RepositoryID }); i >= 0 {
			one.Name, one.Hidden = open[row.Host][i].Name, false
		}
		if row.UnreachableAt.Valid {
			one.UnreachableAt = &row.UnreachableAt.Time
		}
		answer.Repositories = append(answer.Repositories, one)
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, answer)
}

// repositoryHosts are the hosts the workspace has connected, and whether this person can add from each.
func (s Handlers) repositoryHosts(ctx context.Context, person app.Person) ([]RepositoryHost, error) {
	hosts := []RepositoryHost{}
	places, err := s.Service.Places(ctx)
	if err != nil {
		return nil, err
	}
	for _, place := range places {
		linked, err := place.Linked(ctx, person)
		if err != nil {
			return nil, err
		}
		hosts = append(hosts, RepositoryHost{Key: place.Key(), Name: place.Name(), Kind: place.Kind(), Linked: linked})
	}
	return hosts, nil
}

// ProjectRepositoryChoices lists what this person may add to the project from one host: what their own account there
// can open, without what the project has already.
func (s Handlers) ProjectRepositoryChoices(c *gin.Context) {
	key, person := c.Param("key"), base.Me(c)
	ctx := c.Request.Context()
	host, err := s.Service.HostKey(ctx, c.Query("host"))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	rows, err := s.Queries.ProjectRepositoryList(ctx, queries.ProjectRepositoryListParams{Key: key, Actor: person.ID})
	if err == nil {
		_, err = s.Queries.RepositoryProject(ctx, queries.RepositoryProjectParams{Key: key, Actor: person.ID})
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	found, err := s.Service.PersonRepositories(ctx, person, host)
	if err != nil {
		repositoryError(c, err)
		return
	}
	choices := []RepositoryChoice{}
	for _, one := range found {
		if !slices.ContainsFunc(rows, func(row queries.ProjectRepositoryListRow) bool {
			return row.Host == host && row.RepositoryID == one.ID
		}) {
			choices = append(choices, one)
		}
	}
	slices.SortFunc(choices, func(a, b RepositoryChoice) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})
	c.Header("Cache-Control", "no-store")
	base.List(c, choices, "")
}

// AddProjectRepository adds a repository that the person can open to the project.
func (s Handlers) AddProjectRepository(c *gin.Context) {
	var input ProjectRepositoryInput
	if !base.Bind(c, &input) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	err := s.Service.AddProjectRepository(ctx, c.Param("key"), base.Me(c), input.Host, input.RepositoryID)
	if err != nil {
		repositoryError(c, err)
		return
	}
	c.Status(204)
}

// RemoveProjectRepository takes a repository off the project.
func (s Handlers) RemoveProjectRepository(c *gin.Context) {
	var input ProjectRepositoryInput
	if !base.Bind(c, &input) {
		return
	}
	left, err := s.Service.RemoveProjectRepository(c.Request.Context(), c.Param("key"), base.Me(c), input.Host, input.RepositoryID)
	if err != nil {
		repositoryError(c, err)
		return
	}
	c.JSON(200, RemoveCodeHostRepositoryAnswer{HookLeft: left})
}

// SetRepositoryLinking switches which mentions in a repository link the project's items by themselves.
func (s Handlers) SetRepositoryLinking(c *gin.Context) {
	var input RepositoryLinkingInput
	if !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	host, err := s.Service.HostKey(ctx, input.Host)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	count, err := s.Queries.SetRepositoryLinking(ctx, queries.SetRepositoryLinkingParams{Key: c.Param("key"), Actor: base.Me(c).ID,
		Host: host, RepositoryID: input.RepositoryID, LinkPullRequests: input.LinkPullRequests, LinkIssues: input.LinkIssues,
		LinkBranches: input.LinkBranches, LinkCommits: input.LinkCommits})
	if err == nil && count == 0 {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func repositoryError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNoAccount):
		base.Problem(c, base.Conflict, "Link your own account at this host first, in your settings under Accounts.")
	case errors.Is(err, ErrNotInstalled):
		base.Problem(c, base.Conflict, "The app through which this "+product.Name+" reaches the host is not installed. An admin installs it in Settings, under Integrations.")
	case errors.Is(err, ErrNotVisible):
		base.Problem(c, base.NotFound, "Your account at the host can't open this repository.")
	case errors.Is(err, ErrNoWebhook):
		base.SettingsRefusal(c, product.Name+" could not add a webhook to this repository. The account that connected the host must be an admin of it (a Maintainer on GitLab), and its token needs the right to add webhooks.")
	case errors.Is(err, pgx.ErrNoRows):
		base.ItemError(c, err)
	default:
		codeHostError(c, err)
	}
}

// RepositoryChoicesQuery names the host to list: "github", or the ID of a connected host.
type RepositoryChoicesQuery struct {
	Host string `json:"host"`
}

// ProjectRepositoryInput names a repository at a host: "github", or the ID of a connected host.
type ProjectRepositoryInput struct {
	Host         string `json:"host,omitempty" check:"required,max=64"`
	RepositoryID int64  `json:"repositoryId,omitempty" check:"min=1"`
}

// RepositoryLinkingInput switches which mentions link items by themselves: a title, branch or message that names an
// item's key. A switch that is left out stays as it is.
type RepositoryLinkingInput struct {
	Host             string `json:"host,omitempty" check:"required,max=64"`
	RepositoryID     int64  `json:"repositoryId,omitempty" check:"min=1"`
	LinkPullRequests *bool  `json:"linkPullRequests,omitempty"`
	LinkIssues       *bool  `json:"linkIssues,omitempty"`
	LinkBranches     *bool  `json:"linkBranches,omitempty"`
	LinkCommits      *bool  `json:"linkCommits,omitempty"`
}

// ProjectRepositoriesAnswer is a project's repositories and the hosts more can be added from.
type ProjectRepositoriesAnswer struct {
	Repositories []ProjectRepository `json:"repositories"`
	Hosts        []RepositoryHost    `json:"hosts"`
}

// ProjectRepository is one repository of a project. Only a connected one is read for the project. A GitHub one may be
// under an earlier installation of the App and wait to move, or the App may not be installed or no longer reach it.
type ProjectRepository struct {
	Host         string `json:"host"`
	HostName     string `json:"hostName"`
	HostKind     string `json:"hostKind"`
	RepositoryID int64  `json:"repositoryId"`
	// Name is empty when the person's own account at the host can't open the repository.
	Name          string     `json:"name"`
	Hidden        bool       `json:"hidden"`
	State         string     `json:"state" enum:"connected,earlier_installation,not_installed,unreachable"`
	UnreachableAt *time.Time `json:"unreachableAt,omitempty"`
	// Which mentions link the project's items by themselves. Linking by hand always works.
	LinkPullRequests bool `json:"linkPullRequests"`
	LinkIssues       bool `json:"linkIssues"`
	LinkBranches     bool `json:"linkBranches"`
	LinkCommits      bool `json:"linkCommits"`
}

// RepositoryHost is a host that the workspace has connected. Linked is whether the person has linked their own account.
type RepositoryHost struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Linked bool   `json:"linked"`
}
