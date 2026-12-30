// Package gitea talks to Gitea and Forgejo, which kept the same API: detecting them, their webhooks and API.
package gitea

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kam/internal/contracts/points/codehost"
	"kam/internal/platform/outside"
)

// The kinds of host that speak this API. Each has a code-host driver of its own.
const (
	Gitea   = "gitea"
	Forgejo = "forgejo"
)

// Open gives the adapter of a host at address. The token may be empty for what needs no account.
func Open(address, token string) (codehost.Host, error) {
	g, err := openGitea(address, token)
	if err != nil {
		return nil, err
	}
	return g, nil
}

// Detect says which of Gitea and Forgejo answers at an address, or "" when neither does. The token is only sent after
// the address answered like one of them.
func Detect(ctx context.Context, address, token string) (string, error) {
	version, signIn, err := gitea{outside.Service{URL: address}}.here(ctx)
	if err != nil {
		return "", err
	}
	if signIn {
		one, err := openGitea(address, token)
		if err != nil {
			return "", err
		}
		if version, err = one.version(ctx); err != nil {
			return "", err
		}
	}
	switch {
	case version == "":
		return "", nil
	// Forgejo names the Gitea version that its API is equal to, such as 11.0.1+gitea-1.22.0.
	case strings.Contains(version, "+gitea-") || strings.Contains(strings.ToLower(version), "forgejo"):
		return Forgejo, nil
	}
	return Gitea, nil
}

// FilePath reads the path of the web address of a file at a commit: the repository, the commit and the file.
func FilePath(rest string) (path, commit, file string, ok bool) {
	match := giteaFilePath.FindStringSubmatch(rest)
	if match == nil {
		return "", "", "", false
	}
	return match[1] + "/" + match[2], match[3], match[4], true
}

var giteaFilePath = regexp.MustCompile(`^/([A-Za-z0-9._-]{1,100})/([A-Za-z0-9._-]{1,100})/src/commit/([0-9a-f]{7,64})/(.+)$`)

type gitea struct{ service outside.Service }

func openGitea(address, token string) (gitea, error) {
	var headers []outside.Header
	if token != "" {
		var err error
		if headers, err = outside.Headers(outside.Bearer, nil, []string{token}); err != nil {
			return gitea{}, err
		}
	}
	return gitea{outside.Service{URL: address, Headers: headers}}, nil
}

func (g gitea) do(ctx context.Context, method, path string, input, output any) (int, error) {
	return codehost.Ask(ctx, g.service, method, "/api/v1"+path, input, output)
}

func (g gitea) get(ctx context.Context, path string, output any) error {
	_, err := g.do(ctx, http.MethodGet, path, nil, output)
	return err
}

// here asks for the version without a token. An instance that wants everyone to sign in says so in its own words.
func (g gitea) here(ctx context.Context) (version string, signIn bool, err error) {
	answer, err := codehost.Probe(ctx, g.service, "/api/v1/version")
	if answer.Status == http.StatusOK {
		version = answer.Version
	}
	return version, answer.Status == http.StatusForbidden && answer.Message == "Only signed in user is allowed to call APIs.", err
}

func (g gitea) version(ctx context.Context) (string, error) {
	var found struct{ Version string }
	err := g.get(ctx, "/version", &found)
	return found.Version, err
}

func (g gitea) Account(ctx context.Context) (codehost.Account, error) {
	var user struct {
		ID    int64
		Login string
	}
	err := g.get(ctx, "/user", &user)
	if err == nil && (user.ID <= 0 || user.Login == "") {
		err = codehost.ErrUnknown
	}
	return codehost.Account{ID: user.ID, Login: user.Login}, err
}

type giteaRepository struct {
	ID          int64
	FullName    string `json:"full_name"`
	Permissions struct{ Admin bool }
}

func (r giteaRepository) shape() codehost.Repository {
	return codehost.Repository{ID: r.ID, Path: r.FullName, Admin: r.Permissions.Admin}
}

func (g gitea) Repositories(ctx context.Context) ([]codehost.Repository, error) {
	all := []codehost.Repository{}
	// A server may send fewer than asked for, so only an empty page is the end.
	for page := 1; page <= 40; page++ {
		var found []giteaRepository
		if err := g.get(ctx, fmt.Sprintf("/user/repos?limit=50&page=%d", page), &found); err != nil {
			return nil, err
		}
		if len(found) == 0 {
			break
		}
		for _, one := range found {
			if one.ID > 0 && one.FullName != "" {
				all = append(all, one.shape())
			}
		}
	}
	return all, nil
}

func (g gitea) Repository(ctx context.Context, id int64) (codehost.Repository, error) {
	var found giteaRepository
	if err := g.get(ctx, fmt.Sprintf("/repositories/%d", id), &found); err != nil {
		return codehost.Repository{}, err
	}
	if found.ID != id || found.FullName == "" {
		return codehost.Repository{}, errors.New("the host answered with another repository")
	}
	return found.shape(), nil
}

type giteaSubject struct {
	Number      int64
	Title       string
	Body        string
	State       string
	Draft       bool
	Merged      bool
	MergedAt    *time.Time `json:"merged_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Head        struct{ Ref string }
	PullRequest json.RawMessage `json:"pull_request"`
}

func (s giteaSubject) shape(kind string) codehost.Subject {
	state := "open"
	switch {
	case s.Merged || s.MergedAt != nil:
		state = "merged"
	case s.State == "closed":
		state = "closed"
	case s.Draft:
		state = "draft"
	}
	return codehost.Subject{Kind: kind, Number: s.Number, Title: s.Title, Body: s.Body, State: state, Branch: s.Head.Ref, UpdatedAt: s.UpdatedAt}
}

func (g gitea) Subject(ctx context.Context, path, kind string, number int64) (codehost.Repository, codehost.Subject, error) {
	var source giteaRepository
	var found giteaSubject
	if err := g.get(ctx, codehost.RepositoryPath(path), &source); err != nil {
		return codehost.Repository{}, codehost.Subject{}, err
	}
	if kind == codehost.Issue {
		if err := g.get(ctx, fmt.Sprintf("%s/issues/%d", codehost.RepositoryPath(source.FullName), number), &found); err != nil {
			return codehost.Repository{}, codehost.Subject{}, err
		}
		// Pull requests are served under /issues too.
		if len(found.PullRequest) > 0 && string(found.PullRequest) != "null" {
			kind, found = codehost.PullRequest, giteaSubject{}
		}
	}
	if kind == codehost.PullRequest {
		if err := g.get(ctx, fmt.Sprintf("%s/pulls/%d", codehost.RepositoryPath(source.FullName), number), &found); err != nil {
			return codehost.Repository{}, codehost.Subject{}, err
		}
	}
	if source.ID <= 0 || found.Number != number || found.UpdatedAt.IsZero() {
		return codehost.Repository{}, codehost.Subject{}, errors.New("the host answered with another subject")
	}
	return source.shape(), found.shape(kind), nil
}

// Readable asks once for the kind, because the rights of Gitea are for all issues or all pull requests of a repository.
// The list is refused without the right. It has at least one entry when one is linked.
func (g gitea) Readable(ctx context.Context, from codehost.Repository, kind string, numbers []int64) ([]codehost.Subject, error) {
	list := "/issues?type=issues&state=all&limit=1"
	if kind == codehost.PullRequest {
		list = "/pulls?state=all&limit=1"
	}
	if ok, err := g.reads(ctx, from, list); !ok {
		return nil, err
	}
	all := make([]codehost.Subject, len(numbers))
	for i, one := range numbers {
		all[i] = codehost.Subject{Kind: kind, Number: one}
	}
	return all, nil
}

func (g gitea) ReadsCode(ctx context.Context, from codehost.Repository) (bool, error) {
	return g.reads(ctx, from, "/branches?limit=1")
}

func (g gitea) reads(ctx context.Context, from codehost.Repository, list string) (bool, error) {
	var found []json.RawMessage
	err := g.get(ctx, codehost.RepositoryPath(from.Path)+list, &found)
	if errors.Is(err, codehost.ErrHidden) {
		return false, nil
	}
	return err == nil && len(found) > 0, err
}

func (g gitea) Watch(ctx context.Context, path, address, secret string) (int64, error) {
	var made struct{ ID int64 }
	_, err := g.do(ctx, http.MethodPost, codehost.RepositoryPath(path)+"/hooks", map[string]any{
		"type": "gitea", "active": true, "events": []string{"issues", "pull_request", "push", "delete"},
		"config": map[string]string{"url": address, "content_type": "json", "secret": secret},
	}, &made)
	return made.ID, err
}

func (g gitea) Unwatch(ctx context.Context, path string, hook int64) error {
	_, err := g.do(ctx, http.MethodDelete, fmt.Sprintf("%s/hooks/%d", codehost.RepositoryPath(path), hook), nil, nil)
	return err
}

func (g gitea) Event(header http.Header, body []byte, secret string) (codehost.Event, error) {
	first := func(name string) string {
		if value := header.Get("X-Forgejo-" + name); value != "" {
			return value
		}
		return header.Get("X-Gitea-" + name)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	digest, err := hex.DecodeString(first("Signature"))
	if err != nil || secret == "" || !hmac.Equal(digest, mac.Sum(nil)) {
		return codehost.Event{}, codehost.ErrSignature
	}
	var sent struct {
		Action      string
		Repository  giteaRepository
		Issue       *giteaSubject
		PullRequest *giteaSubject `json:"pull_request"`
		Ref         string
		RefType     string `json:"ref_type"`
		After       string
		Commits     []struct{ ID, Message string }
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		return codehost.Event{}, err
	}
	event := codehost.Event{Name: first("Event"), Delivery: codehost.Delivery(first("Delivery")), Repository: sent.Repository.shape()}
	subject := func(from *giteaSubject, kind string) {
		if from == nil || from.Number <= 0 {
			return
		}
		one := from.shape(kind)
		event.Subject, event.Removed = &one, sent.Action == "deleted"
	}
	switch event.Name {
	case "issues":
		subject(sent.Issue, codehost.Issue)
	case "pull_request":
		subject(sent.PullRequest, codehost.PullRequest)
	case "delete":
		if sent.RefType == "branch" {
			event.Branch, event.Gone = strings.TrimPrefix(sent.Ref, "refs/heads/"), true
		}
	case "push":
		branch, ok := strings.CutPrefix(sent.Ref, "refs/heads/")
		if !ok {
			break // A tag.
		}
		event.Branch, event.Gone = branch, strings.Trim(sent.After, "0") == ""
		for _, one := range sent.Commits {
			event.Changes = append(event.Changes, codehost.Change{Hash: one.ID, Message: one.Message})
		}
	}
	return event, nil
}

// An address is owner/name and what follows, which is read with the others. A commit of a pull request is a commit too.
var (
	giteaRepoPath    = regexp.MustCompile(`^/([A-Za-z0-9._-]{1,100})/([A-Za-z0-9._-]{1,100})/(.+)$`)
	giteaSubjectPath = regexp.MustCompile(`^(pulls|issues)/([1-9][0-9]{0,8})(?:/.*)?$`)
	giteaCommitPath  = regexp.MustCompile(`^(?:commit|pulls/[1-9][0-9]{0,8}/commits)/([0-9a-fA-F]{7,64})/?$`)
)

func (g gitea) ParseURL(typed string) (path, kind string, number int64, ref string, ok bool) {
	rest, inside := codehost.Below(g.service.URL, typed)
	repo := giteaRepoPath.FindStringSubmatch(rest)
	if !inside || repo == nil || strings.Trim(repo[1], ".") == "" || strings.Trim(repo[2], ".") == "" {
		return "", "", 0, "", false
	}
	path, rest = repo[1]+"/"+repo[2], repo[3]
	if match := giteaCommitPath.FindStringSubmatch(rest); match != nil {
		return path, codehost.Commit, 0, strings.ToLower(match[1]), true
	}
	if branch, ok := strings.CutPrefix(rest, "src/branch/"); ok {
		branch = strings.TrimSuffix(branch, "/")
		for part := range strings.SplitSeq(branch, "/") {
			if strings.Trim(part, ".") == "" {
				return "", "", 0, "", false
			}
		}
		return path, codehost.Branch, 0, branch, len(branch) <= 1000
	}
	match := giteaSubjectPath.FindStringSubmatch(rest)
	if match == nil {
		return "", "", 0, "", false
	}
	number, err := strconv.ParseInt(match[2], 10, 64)
	kind = codehost.Issue
	if match[1] == "pulls" {
		kind = codehost.PullRequest
	}
	return path, kind, number, "", err == nil
}

func (g gitea) FindRef(ctx context.Context, path, kind, ref string) (codehost.Repository, codehost.Ref, error) {
	var source giteaRepository
	if err := g.get(ctx, codehost.RepositoryPath(path), &source); err != nil {
		return codehost.Repository{}, codehost.Ref{}, err
	}
	at := codehost.RepositoryPath(source.FullName)
	if kind == codehost.Commit {
		var found struct {
			SHA    string
			Commit struct{ Message string }
		}
		err := g.get(ctx, at+"/git/commits/"+url.PathEscape(ref), &found)
		return source.shape(), codehost.Ref{Kind: kind, Name: found.SHA, Message: found.Commit.Message}, err
	}
	found, err := codehost.FindBranch(ref, func(name string) (codehost.Ref, error) {
		var branch struct{ Name string }
		err := g.get(ctx, at+"/branches/"+codehost.Escaped(name), &branch)
		return codehost.Ref{Kind: kind, Name: branch.Name}, err
	})
	return source.shape(), found, err
}

func (g gitea) page(path string) string {
	owner, name, _ := strings.Cut(path, "/")
	return g.service.URL + "/" + url.PathEscape(owner) + "/" + url.PathEscape(name)
}

func (g gitea) SubjectURL(path, kind string, number int64) string {
	part := "issues"
	if kind == codehost.PullRequest {
		part = "pulls"
	}
	return fmt.Sprintf("%s/%s/%d", g.page(path), part, number)
}

func (g gitea) RefURL(path, kind, ref string) string {
	if kind == codehost.Commit {
		return g.page(path) + "/commit/" + url.PathEscape(ref)
	}
	return g.page(path) + "/src/branch/" + codehost.Escaped(ref)
}
