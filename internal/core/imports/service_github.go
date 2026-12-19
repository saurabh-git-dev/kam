package imports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kam/internal/platform/product"
)

// github reads the issues of one GitHub repository through GitHub's REST API.
type github struct {
	api   string
	token string
	repo  string
	o     Options
}

// NewGitHub reads the issues of repo, written as owner/name. apiBase is "" for github.com, or the API address of a
// GitHub Enterprise server, such as https://git.example.com/api/v3.
func NewGitHub(apiBase, token, repo string, o Options) Source {
	apiBase = strings.TrimRight(strings.TrimSpace(apiBase), "/")
	if apiBase == "" {
		apiBase = "https://api.github.com"
	}
	return &github{api: apiBase, token: token, repo: strings.Trim(strings.TrimSpace(repo), "/"), o: o}
}

func (g *github) Name() string { return "github" }

var githubRepoName = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

type githubUser struct {
	Login string `json:"login"`
}

type githubIssue struct {
	Number        int          `json:"number"`
	HTMLURL       string       `json:"html_url"`
	RepositoryURL string       `json:"repository_url"`
	Title         string       `json:"title"`
	Body          string       `json:"body"`
	State         string       `json:"state"`
	StateReason   string       `json:"state_reason"`
	CreatedAt     time.Time    `json:"created_at"`
	Assignees     []githubUser `json:"assignees"`
	Labels        []struct {
		Name string `json:"name"`
	} `json:"labels"`
	Milestone *struct {
		Title string `json:"title"`
	} `json:"milestone"`
	PullRequest      json.RawMessage `json:"pull_request"`
	SubIssuesSummary *struct {
		Total int `json:"total"`
	} `json:"sub_issues_summary"`
}

type githubComment struct {
	ID        int64      `json:"id"`
	IssueURL  string     `json:"issue_url"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	User      githubUser `json:"user"`
}

func (g *github) Fetch(ctx context.Context, found func(int)) (Batch, error) {
	if found == nil {
		found = func(int) {}
	}
	if !githubRepoName.MatchString(g.repo) || strings.HasPrefix(g.repo, ".") || strings.Contains(g.repo, "/.") {
		return Batch{}, errors.New("Write the GitHub repository as owner/name, such as acme/web.")
	}
	base, err := url.Parse(g.api)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return Batch{}, errors.New("The GitHub API address is not valid.")
	}
	batch := Batch{
		Site:  strings.ToLower(base.Host + "/" + g.repo),
		Label: "GitHub " + g.repo,
	}

	state := "all"
	if g.o.OnlyOpen {
		state = "open"
	}
	next := g.api + "/repos/" + g.repo + "/issues?state=" + state + "&per_page=100"
	byNumber := map[int]int{}
	var parents []int
	read := 0
	for next != "" {
		var page []githubIssue
		next, err = g.get(ctx, next, &page, true)
		if err != nil {
			return Batch{}, err
		}
		for _, is := range page {
			if len(is.PullRequest) > 0 && string(is.PullRequest) != "null" {
				continue
			}
			read++
			item := githubItem(is)
			if g.o.OnlyOpen && !item.Open() {
				continue
			}
			byNumber[is.Number] = len(batch.Items)
			batch.Items = append(batch.Items, item)
			if is.SubIssuesSummary != nil && is.SubIssuesSummary.Total > 0 {
				parents = append(parents, is.Number)
			}
		}
		found(read)
	}

	// Parents come from the sub-issues of each issue that has some.
parentLoop:
	for _, n := range parents {
		next := fmt.Sprintf("%s/repos/%s/issues/%d/sub_issues?per_page=100", g.api, g.repo, n)
		for next != "" {
			var children []githubIssue
			next, err = g.get(ctx, next, &children, false)
			if errors.Is(err, errGitHubNotFound) {
				break parentLoop // older GitHub Enterprise has no sub-issues
			}
			if err != nil {
				return Batch{}, err
			}
			for _, c := range children {
				if !g.sameRepo(c.RepositoryURL) {
					key := c.HTMLURL
					if key == "" {
						key = "#" + strconv.Itoa(c.Number)
					}
					batch.Skipped = append(batch.Skipped, Skip{
						Key:    key,
						Reason: fmt.Sprintf("a sub-issue of #%d in another repository", n),
					})
					continue
				}
				if i, ok := byNumber[c.Number]; ok {
					batch.Items[i].ParentKey = "#" + strconv.Itoa(n)
				}
			}
		}
	}

	if !g.o.NoComments && len(batch.Items) > 0 {
		next := g.api + "/repos/" + g.repo + "/issues/comments?per_page=100"
		for next != "" {
			var page []githubComment
			next, err = g.get(ctx, next, &page, true)
			if err != nil {
				return Batch{}, err
			}
			for _, c := range page {
				n, err := strconv.Atoi(path.Base(c.IssueURL))
				if err != nil {
					continue
				}
				i, ok := byNumber[n]
				if !ok {
					continue // a pull request, or an issue left out
				}
				batch.Items[i].Comments = append(batch.Items[i].Comments, Comment{
					ID:     strconv.FormatInt(c.ID, 10),
					Author: Person{Name: c.User.Login, Login: c.User.Login},
					At:     c.CreatedAt,
					Body:   c.Body,
				})
			}
		}
	}
	return batch, nil
}

// githubItem turns one GitHub issue into an Item, without its parent and comments.
func githubItem(is githubIssue) Item {
	item := Item{
		Key:         "#" + strconv.Itoa(is.Number),
		URL:         is.HTMLURL,
		Title:       is.Title,
		Description: is.Body,
		Status:      githubStatus(is.State, is.StateReason),
		Priority:    "none",
		CreatedAt:   is.CreatedAt,
	}
	for _, l := range is.Labels {
		item.Labels = append(item.Labels, l.Name)
	}
	for _, a := range is.Assignees {
		item.Assignees = append(item.Assignees, Person{Name: a.Login, Login: a.Login})
	}
	if is.Milestone != nil {
		item.Module = is.Milestone.Title
	}
	return item
}

// githubStatus names the state of an issue and the kam state group it is most like.
func githubStatus(state, reason string) Status {
	if state != "closed" {
		return Status{Name: "Open", Kind: "unstarted"}
	}
	switch reason {
	case "not_planned":
		return Status{Name: "Closed as not planned", Kind: "cancelled"}
	case "duplicate":
		return Status{Name: "Closed as duplicate", Kind: "cancelled"}
	}
	return Status{Name: "Closed", Kind: "completed"}
}

// sameRepo reports whether an issue's repository_url is the repository being read.
func (g *github) sameRepo(repositoryURL string) bool {
	if repositoryURL == "" {
		return true
	}
	return strings.HasSuffix(strings.ToLower(repositoryURL), "/repos/"+strings.ToLower(g.repo))
}

var errGitHubNotFound = errors.New("not found")

var githubNextLink = regexp.MustCompile(`<([^>]+)>\s*;\s*rel="next"`)

// get reads one page into out and returns the address of the next page, or "". When repo is true a 404 means the
// repository cannot be read; otherwise it is errGitHubNotFound.
func (g *github) get(ctx context.Context, address string, out any, repo bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", errors.New("The GitHub API address is not valid.")
	}
	// A public repository can be read without a token, at GitHub's lower limit of 60 requests an hour.
	if g.token != "" {
		req.Header.Set("Authorization", "Bearer "+g.token)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	c := g.o.HTTP
	if c == nil {
		c = &http.Client{Timeout: time.Minute}
	}
	resp, err := c.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New(product.Name + " could not reach GitHub. Try again in a moment.")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return "", fmt.Errorf("GitHub refused the token. Check it and that it can read %s.", g.repo)
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != ""):
		if g.token == "" {
			return "", errors.New("GitHub allows only a few requests an hour without a token. Add a token, or try again in an hour.")
		}
		return "", errors.New("GitHub asks to wait; try again in a few minutes.")
	case resp.StatusCode == http.StatusForbidden:
		return "", fmt.Errorf("GitHub refused the token for %s. Check that it can read the repository's issues.", g.repo)
	case resp.StatusCode == http.StatusNotFound && repo:
		if g.token == "" {
			return "", fmt.Errorf("GitHub has no public repository %s. For a private one, add a token that can read it.", g.repo)
		}
		return "", fmt.Errorf("GitHub has no repository %s that this token can read.", g.repo)
	case resp.StatusCode == http.StatusNotFound:
		return "", errGitHubNotFound
	case resp.StatusCode >= 300:
		return "", fmt.Errorf("GitHub answered with status %d.", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(out); err != nil {
		return "", errors.New("GitHub's answer was not what " + product.Name + " expected.")
	}
	return g.nextPage(resp.Header.Get("Link")), nil
}

// nextPage finds the next page in a Link header. It is followed only on the same server, so the token goes nowhere else.
func (g *github) nextPage(link string) string {
	m := githubNextLink.FindStringSubmatch(link)
	if m == nil {
		return ""
	}
	next, err := url.Parse(m[1])
	base, err2 := url.Parse(g.api)
	if err != nil || err2 != nil || !strings.EqualFold(next.Host, base.Host) || next.Scheme != base.Scheme {
		return ""
	}
	return next.String()
}
