package gitea

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"kam/internal/contracts/points/codehost"
)

func (g gitea) File(ctx context.Context, path, commit, file string) (string, error) {
	raw, cut, err := codehost.ReadText(ctx, g.service, "/api/v1"+codehost.RepositoryPath(path)+"/raw/"+codehost.Escaped(file)+"?ref="+url.QueryEscape(commit))
	if err != nil {
		return "", err
	}
	if len(raw) > codehost.MaxFile {
		raw, cut = raw[:codehost.MaxFile], true
	}
	return codehost.AsText([]byte(raw), cut)
}

func (g gitea) Summary(ctx context.Context, path, kind string, number int64) (codehost.Summary, error) {
	var found struct {
		giteaSubject
		User struct{ Login string }
	}
	part := "issues"
	if kind == codehost.PullRequest {
		part = "pulls"
	}
	if err := g.get(ctx, fmt.Sprintf("%s/%s/%d", codehost.RepositoryPath(path), part, number), &found); err != nil {
		return codehost.Summary{}, err
	}
	if found.Number != number {
		return codehost.Summary{}, errors.New("the host answered with another subject")
	}
	if kind == codehost.Issue && len(found.PullRequest) > 0 && string(found.PullRequest) != "null" {
		return g.Summary(ctx, path, codehost.PullRequest, number)
	}
	shaped := found.shape(kind)
	return codehost.Summary{Kind: kind, Title: shaped.Title, Author: found.User.Login, State: shaped.State}, nil
}
