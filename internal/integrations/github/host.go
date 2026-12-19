package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"kam/internal/contracts/codehost"
	"kam/internal/platform/outside"
)

// errThroughApp means that what an admin's account does at another host, such as adding webhooks, the App does at
// GitHub.
var errThroughApp = errors.New("GitHub is reached through its App")

// open is GitHub at an address as one account, a user token or none.
func open(_, address, token string) (codehost.Host, error) {
	return host{github{UserTransport, token, placeOf(address)}}, nil
}

// find says whether GitHub answers at an address: its API tells its meta to anyone, with no token.
func find(ctx context.Context, address, _ string) (string, error) {
	web, ok := Address(address)
	if !ok {
		return "", nil
	}
	service := outside.Service{URL: placeOf(web).api}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, service.URL+"/meta", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := service.Client(ctx).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var meta struct {
		Password *bool `json:"verifiable_password_authentication"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&meta) != nil || meta.Password == nil {
		return "", nil
	}
	return Kind, nil
}

// host is one GitHub as a codehost.Host. People read it with their own user tokens; listing and watching repositories
// are the App's.
type host struct{ github }

func (h host) Account(ctx context.Context) (codehost.Account, error) {
	var found struct {
		ID    int64
		Login string
	}
	if err := h.get(ctx, "/user", &found); err != nil {
		return codehost.Account{}, err
	}
	return codehost.Account{ID: found.ID, Login: found.Login}, nil
}

// repository is a repository as GitHub answers it, with what the account may do.
type repository struct {
	ID          int64
	FullName    string `json:"full_name"`
	Permissions struct{ Admin, Pull bool }
}

func (r repository) shape() codehost.Repository {
	return codehost.Repository{ID: r.ID, Path: r.FullName, Admin: r.Permissions.Admin}
}

func (h host) Repositories(ctx context.Context) ([]codehost.Repository, error) {
	found := []codehost.Repository{}
	for page := 1; page <= 10; page++ {
		var some []repository
		if err := h.get(ctx, fmt.Sprintf("/user/repos?per_page=100&page=%d", page), &some); err != nil {
			return nil, err
		}
		for _, one := range some {
			found = append(found, one.shape())
		}
		if len(some) < 100 {
			break
		}
	}
	return found, nil
}

func (h host) Repository(ctx context.Context, id int64) (codehost.Repository, error) {
	var found repository
	if err := h.get(ctx, fmt.Sprintf("/repositories/%d", id), &found); err != nil {
		return codehost.Repository{}, err
	}
	if found.ID != id {
		return codehost.Repository{}, errors.New("the host answered with another repository")
	}
	return found.shape(), nil
}

func (h host) Readable(ctx context.Context, from codehost.Repository, kind string, numbers []int64) ([]codehost.Subject, error) {
	var readable []codehost.Subject
	for _, number := range numbers {
		var found subject
		err := h.get(ctx, fmt.Sprintf("/repositories/%d/issues/%d", from.ID, number), &found)
		if errors.Is(err, codehost.ErrHidden) {
			continue
		}
		if err != nil {
			return nil, err
		}
		readable = append(readable, found.subject(kind))
	}
	return readable, nil
}

func (h host) ReadsCode(ctx context.Context, from codehost.Repository) (bool, error) {
	var found repository
	if err := h.get(ctx, fmt.Sprintf("/repositories/%d", from.ID), &found); err != nil {
		return false, err
	}
	return found.Permissions.Pull, nil
}

func (h host) Subject(ctx context.Context, path, kind string, number int64) (codehost.Repository, codehost.Subject, error) {
	var source repository
	if err := h.get(ctx, codehost.RepositoryPath(path), &source); err != nil {
		return codehost.Repository{}, codehost.Subject{}, err
	}
	part := "issues"
	if kind == codehost.PullRequest {
		part = "pulls"
	}
	var found subject
	if err := h.get(ctx, fmt.Sprintf("/repositories/%d/%s/%d", source.ID, part, number), &found); err != nil {
		return codehost.Repository{}, codehost.Subject{}, err
	}
	if kind == codehost.Issue && len(found.PullRequest) > 0 {
		kind = codehost.PullRequest
	}
	return source.shape(), found.subject(kind), nil
}

func (host) Watch(context.Context, string, string, string) (int64, error) { return 0, errThroughApp }
func (host) Unwatch(context.Context, string, int64) error                 { return errThroughApp }
func (host) Event(http.Header, []byte, string) (codehost.Event, error) {
	return codehost.Event{}, errThroughApp
}

func (h host) ParseURL(typed string) (path, kind string, number int64, ok bool) {
	return h.at.parseSubjectURL(typed)
}

func (h host) RefURL(path, kind, ref string) string {
	part := "tree"
	if kind == codehost.Commit {
		part = "commit"
	}
	return h.at.web + "/" + codehost.Escaped(path) + "/" + part + "/" + codehost.Escaped(ref)
}
