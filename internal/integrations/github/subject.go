package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/codehost"

	"github.com/jackc/pgx/v5"
)

var subjectURLPath = regexp.MustCompile(`^/([A-Za-z0-9-]{1,39})/([A-Za-z0-9._-]{1,100})/(pull|issues)/([1-9][0-9]{0,8})(?:/.*)?$`)

type subject struct {
	ID          int64
	Number      int64
	Title       string
	Body        string
	State       string
	Draft       bool
	MergedAt    *time.Time `json:"merged_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Head        struct{ Ref string }
	PullRequest json.RawMessage `json:"pull_request"`
}

func (s subject) status() string {
	switch {
	case s.MergedAt != nil:
		return "merged"
	case s.State == "closed":
		return "closed"
	case s.Draft:
		return "draft"
	}
	return "open"
}

func (s subject) subject(kind string) codehost.Subject {
	return codehost.Subject{Kind: kind, Number: s.Number, Title: s.Title, Body: s.Body, State: s.status(), Branch: s.Head.Ref, UpdatedAt: s.UpdatedAt}
}

func (h Hub) record(ctx context.Context, tx pgx.Tx, repositoryID int64, event, action string, item subject) ([]string, error) {
	kind := codehost.Issue
	if event == "pull_request" {
		kind = codehost.PullRequest
	} else if event != "issues" {
		return nil, nil
	}
	removed := kind == codehost.Issue && (action == "deleted" || action == "transferred")
	return h.core.Record(ctx, tx, h.plug.Kind, repositoryID, item.subject(kind), removed)
}

// parseSubjectURL reads the web address of an issue or a pull request at this GitHub. github.com's is read with or
// without www.
func (p place) parseSubjectURL(value string) (repo, kind string, number int64, ok bool) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || !utf8.ValidString(value) || parsed.User != nil {
		return "", "", 0, false
	}
	if p == dotCom && strings.EqualFold(parsed.Host, "www.github.com") {
		parsed.Host = "github.com"
	}
	rest, ok := codehost.Below(p.web, parsed.String())
	if !ok {
		return "", "", 0, false
	}
	match := subjectURLPath.FindStringSubmatch(rest)
	if match == nil || match[2] == "." || match[2] == ".." {
		return "", "", 0, false
	}
	number, err = strconv.ParseInt(match[4], 10, 64)
	kind = codehost.Issue
	if match[3] == "pull" {
		kind = codehost.PullRequest
	}
	return match[1] + "/" + match[2], kind, number, err == nil
}

func fetchSubject(ctx context.Context, at place, token, repo, kind string, number int64) (int64, string, subject, int, error) {
	var source GitHubRepositoryName
	var found subject
	status, err := readUserAPI(ctx, at, token, "/repos/"+repo, &source)
	if err != nil || status != http.StatusOK {
		return 0, kind, found, status, err
	}
	base := fmt.Sprintf("/repositories/%d", source.ID)
	if kind == codehost.Issue {
		status, err = readUserAPI(ctx, at, token, fmt.Sprintf("%s/issues/%d", base, number), &found)
		if err != nil || status != http.StatusOK || len(found.PullRequest) == 0 {
			return source.ID, kind, found, status, err
		}
		// GitHub also serves pull requests under /issues.
		kind, found = codehost.PullRequest, subject{}
	}
	status, err = readUserAPI(ctx, at, token, fmt.Sprintf("%s/pulls/%d", base, number), &found)
	return source.ID, kind, found, status, err
}

// FindRef reads a branch or a commit with the account, for a host and for a person's own account alike.
func (g github) FindRef(ctx context.Context, path, kind, ref string) (codehost.Repository, codehost.Ref, error) {
	var source repository
	if err := g.get(ctx, codehost.RepositoryPath(path), &source); err != nil {
		return codehost.Repository{}, codehost.Ref{}, err
	}
	at := fmt.Sprintf("/repositories/%d", source.ID)
	if kind == codehost.Commit {
		found, err := g.commit(ctx, at+"/commits/"+url.PathEscape(ref))
		return source.shape(), found, err
	}
	found, err := codehost.FindBranch(ref, func(name string) (codehost.Ref, error) {
		var branch struct{ Name string }
		err := g.get(ctx, at+"/branches/"+codehost.Escaped(name), &branch)
		return codehost.Ref{Kind: kind, Name: branch.Name}, err
	})
	return source.shape(), found, err
}

func (g github) commit(ctx context.Context, path string) (codehost.Ref, error) {
	res, err := g.ask(ctx, path)
	if err != nil {
		return codehost.Ref{}, err
	}
	if res.StatusCode == http.StatusUnprocessableEntity { // How GitHub says that there is no such commit.
		res.Body.Close()
		return codehost.Ref{}, codehost.ErrHidden
	}
	body, err := codehost.OpenArchive(res)
	if err != nil {
		return codehost.Ref{}, err
	}
	defer body.Close()
	var found struct {
		SHA    string
		Commit struct{ Message string }
	}
	err = json.NewDecoder(io.LimitReader(body, 4<<20)).Decode(&found)
	return codehost.Ref{Kind: codehost.Commit, Name: found.SHA, Message: found.Commit.Message}, err
}
