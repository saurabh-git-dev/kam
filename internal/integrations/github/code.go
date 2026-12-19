package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kam/internal/contracts/codehost"
)

// github reads code, issues and pull requests on one GitHub as one person, with their user token.
type github struct {
	way   http.RoundTripper
	token string
	at    place
}

func (g github) ask(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.at.api+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	client := http.Client{Transport: g.way, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return client.Do(req)
}

func (g github) get(ctx context.Context, path string, output any) error {
	res, err := g.ask(ctx, path)
	if err != nil {
		return err
	}
	if res.StatusCode == http.StatusConflict { // How GitHub says that there is no commit.
		res.Body.Close()
		return codehost.ErrEmpty
	}
	body, err := codehost.OpenArchive(res)
	if err != nil {
		return err
	}
	defer body.Close()
	return json.NewDecoder(io.LimitReader(body, 4<<20)).Decode(output)
}

func (g github) Source(ctx context.Context, id int64) (codehost.Source, error) {
	var found struct {
		ID         int64
		FullName   string `json:"full_name"`
		Branch     string `json:"default_branch"`
		Private    bool
		Visibility string
	}
	if err := g.get(ctx, fmt.Sprintf("/repositories/%d", id), &found); err != nil {
		return codehost.Source{}, err
	}
	if found.ID != id || found.FullName == "" {
		return codehost.Source{}, errors.New("the host answered with another repository")
	}
	// "internal" is for a whole company, which is not open either.
	source := codehost.Source{ID: id, Path: found.FullName, Branch: found.Branch, Open: !found.Private && (found.Visibility == "" || found.Visibility == "public")}
	var commit struct{ SHA string }
	err := g.get(ctx, codehost.RepositoryPath(source.Path)+"/commits/"+codehost.Escaped(source.Branch), &commit)
	if err == nil && commit.SHA == "" {
		err = codehost.ErrEmpty
	}
	source.Commit = commit.SHA
	return source, err
}

func (g github) Archive(ctx context.Context, from codehost.Source) (io.ReadCloser, error) {
	res, err := g.ask(ctx, codehost.RepositoryPath(from.Path)+"/tarball/"+url.PathEscape(from.Commit))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusFound {
		return codehost.OpenArchive(res)
	}
	res.Body.Close()
	// The file is on another server of GitHub. Its address works for a few minutes, so the token stays here.
	to, err := url.Parse(res.Header.Get("Location"))
	if err != nil || to.Scheme != "https" || (to.Host != "codeload."+g.at.host() && to.Host != g.at.host()) {
		return nil, errors.New("GitHub named an unknown address")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, to.String(), nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Transport: g.way, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if res, err = client.Do(req); err != nil {
		return nil, err
	}
	body, err := codehost.OpenArchive(res)
	if err != nil {
		return nil, err
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(body, codehost.MaxArchive), body}, nil
}

func (g github) History(ctx context.Context, from codehost.Source, file string) ([]codehost.Past, error) {
	var found []struct {
		SHA    string
		Commit struct {
			Message string
			Author  struct {
				Name string
				Date time.Time
			}
		}
	}
	query := url.Values{"sha": {from.Commit}, "path": {file}, "per_page": {strconv.Itoa(codehost.PastShown)}}
	if err := g.get(ctx, codehost.RepositoryPath(from.Path)+"/commits?"+query.Encode(), &found); err != nil {
		return nil, err
	}
	past := make([]codehost.Past, 0, len(found))
	for _, one := range found {
		past = append(past, codehost.Past{Hash: one.SHA, Message: one.Commit.Message, Who: one.Commit.Author.Name, At: one.Commit.Author.Date})
	}
	return past, nil
}

func (g github) FileURL(from codehost.Source, file string, line int) string {
	return codehost.Lined(g.at.web+"/"+codehost.Escaped(from.Path)+"/blob/"+url.PathEscape(from.Commit)+"/"+codehost.Escaped(strings.TrimPrefix(file, "/")), "#L", line)
}

func (g github) Look(ctx context.Context, id int64) (string, bool, error) {
	var found struct {
		ID         int64
		FullName   string `json:"full_name"`
		Private    bool
		Visibility string
	}
	if err := g.get(ctx, fmt.Sprintf("/repositories/%d", id), &found); err != nil {
		return "", false, err
	}
	if found.ID != id || found.FullName == "" {
		return "", false, errors.New("the host answered with another repository")
	}
	// "internal" is for a whole company, which is not open either.
	return found.FullName, !found.Private && (found.Visibility == "" || found.Visibility == "public"), nil
}

func (g github) SubjectURL(path, kind string, number int64) string {
	part := "issues"
	if kind == codehost.PullRequest {
		part = "pull"
	}
	return fmt.Sprintf("%s/%s/%s/%d", g.at.web, codehost.Escaped(path), part, number)
}

func (g github) Discussion(ctx context.Context, from codehost.Repository, kind string, number int64) (codehost.Discussion, error) {
	var d codehost.Discussion
	base := fmt.Sprintf("/repositories/%d", from.ID)
	type user struct{ Login string }
	var subject struct {
		Title, Body, State string
		Draft              bool
		MergedAt           *time.Time `json:"merged_at"`
		User               user
		Head               struct{ Ref string }
	}
	part := "issues"
	if kind == codehost.PullRequest {
		part = "pulls"
	}
	if err := g.get(ctx, fmt.Sprintf("%s/%s/%d", base, part, number), &subject); err != nil {
		return d, err
	}
	d.Title, d.Author, d.Branch, d.Body = subject.Title, subject.User.Login, subject.Head.Ref, subject.Body
	switch {
	case subject.MergedAt != nil:
		d.State = "merged"
	case subject.State == "closed":
		d.State = "closed"
	case subject.Draft:
		d.State = "draft"
	default:
		d.State = "open"
	}
	paths := []string{fmt.Sprintf("/issues/%d/comments", number)}
	if kind == codehost.PullRequest {
		paths = append(paths, fmt.Sprintf("/pulls/%d/reviews", number), fmt.Sprintf("/pulls/%d/comments", number))
		var files []struct {
			Filename, Status, Patch string
			Additions, Deletions    int
		}
		if err := g.get(ctx, fmt.Sprintf("%s/pulls/%d/files?per_page=%d", base, number, codehost.NotesRead), &files); err != nil {
			return d, err
		}
		d.More = len(files) == codehost.NotesRead
		for _, file := range files {
			d.Files = append(d.Files, codehost.ChangedFile{Name: file.Filename, Status: file.Status, Added: file.Additions, Removed: file.Deletions, Patch: file.Patch})
		}
	}
	for _, path := range paths {
		var comments []struct {
			Body, Path string
			User       user
			CreatedAt  time.Time `json:"created_at"`
			// A review has no creation time.
			SubmittedAt time.Time `json:"submitted_at"`
			State       string
		}
		if err := g.get(ctx, fmt.Sprintf("%s%s?per_page=%d", base, path, codehost.NotesRead), &comments); err != nil {
			return d, err
		}
		d.More = d.More || len(comments) == codehost.NotesRead
		for _, one := range comments {
			if one.CreatedAt.IsZero() {
				one.CreatedAt = one.SubmittedAt
			}
			d.Comments = append(d.Comments, codehost.Note{Who: one.User.Login, File: one.Path, Text: codehost.ReviewText(one.State, one.Body), At: one.CreatedAt})
		}
	}
	d.Tidy()
	return d, nil
}

func (g github) File(ctx context.Context, path, commit, file string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		g.at.api+"/repos/"+codehost.Escaped(path)+"/contents/"+codehost.Escaped(file)+"?ref="+url.QueryEscape(commit), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github.raw")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	client := http.Client{Transport: g.way, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	body, err := codehost.OpenArchive(res)
	if err != nil {
		return "", err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, codehost.MaxFile+1))
	if err != nil {
		return "", err
	}
	return codehost.AsText(raw[:min(len(raw), codehost.MaxFile)], len(raw) > codehost.MaxFile)
}

func (g github) Summary(ctx context.Context, path, kind string, number int64) (codehost.Summary, error) {
	var found struct {
		Title, State string
		Draft        bool
		MergedAt     *time.Time `json:"merged_at"`
		User         struct{ Login string }
		PullRequest  json.RawMessage `json:"pull_request"`
	}
	part := "issues"
	if kind == codehost.PullRequest {
		part = "pulls"
	}
	if err := g.get(ctx, fmt.Sprintf("/repos/%s/%s/%d", codehost.Escaped(path), part, number), &found); err != nil {
		return codehost.Summary{}, err
	}
	if found.Title == "" {
		return codehost.Summary{}, errors.New("the host answered without a title")
	}
	// An issue address can lead to a pull request, which GitHub serves under /issues too.
	if kind == codehost.Issue && len(found.PullRequest) > 0 && string(found.PullRequest) != "null" {
		return g.Summary(ctx, path, codehost.PullRequest, number)
	}
	state := "open"
	switch {
	case found.MergedAt != nil:
		state = "merged"
	case found.State == "closed":
		state = "closed"
	case found.Draft:
		state = "draft"
	}
	return codehost.Summary{Kind: kind, Title: found.Title, Author: found.User.Login, State: state}, nil
}

func (g github) Progress(ctx context.Context, from codehost.Repository, number int64) (codehost.Progress, error) {
	base := fmt.Sprintf("/repositories/%d", from.ID)
	var pull struct {
		Number int64
		Head   struct{ SHA string }
	}
	if err := g.get(ctx, fmt.Sprintf("%s/pulls/%d", base, number), &pull); err != nil {
		return codehost.Progress{}, err
	}
	if pull.Number != number {
		return codehost.Progress{}, errors.New("the host answered with another pull request")
	}
	var said []codehost.Verdict
	for page := 1; page <= 5; page++ {
		var reviews []struct {
			User  struct{ Login string }
			State string
		}
		if err := g.get(ctx, fmt.Sprintf("%s/pulls/%d/reviews?per_page=100&page=%d", base, number, page), &reviews); err != nil {
			return codehost.Progress{}, err
		}
		for _, one := range reviews {
			switch one.State {
			case "APPROVED":
				said = append(said, codehost.Verdict{Who: one.User.Login, State: codehost.Approved})
			case "CHANGES_REQUESTED":
				said = append(said, codehost.Verdict{Who: one.User.Login, State: codehost.ChangesRequested})
			case "DISMISSED":
				said = append(said, codehost.Verdict{Who: one.User.Login, State: ""})
			}
		}
		if len(reviews) < 100 {
			break
		}
	}
	progress := codehost.Progress{Review: codehost.ReviewOf(said)}
	if pull.Head.SHA == "" {
		return progress, nil
	}
	commit := base + "/commits/" + url.PathEscape(pull.Head.SHA)
	var states []string
	var runs struct {
		CheckRuns []struct{ Status, Conclusion string } `json:"check_runs"`
	}
	if err := codehost.Optional(g.get(ctx, commit+"/check-runs?per_page=100", &runs)); err != nil {
		return progress, err
	}
	for _, one := range runs.CheckRuns {
		switch {
		case one.Status != "completed":
			states = append(states, codehost.ChecksRunning)
		case one.Conclusion == "failure" || one.Conclusion == "timed_out" || one.Conclusion == "cancelled" || one.Conclusion == "action_required" || one.Conclusion == "startup_failure":
			states = append(states, codehost.ChecksFailed)
		case one.Conclusion == "success" || one.Conclusion == "neutral" || one.Conclusion == "skipped":
			states = append(states, codehost.ChecksPassed)
		}
	}
	// Older services report commit statuses instead of checks.
	var status struct {
		State      string
		TotalCount int `json:"total_count"`
	}
	if err := codehost.Optional(g.get(ctx, commit+"/status", &status)); err != nil {
		return progress, err
	}
	if status.TotalCount > 0 {
		states = append(states, codehost.StatusOf(status.State))
	}
	progress.Checks = codehost.ChecksOf(states)
	return progress, nil
}
