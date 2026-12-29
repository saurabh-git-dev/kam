package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"kam/internal/contracts/points/codehost"
)

func (g gitlab) File(ctx context.Context, path, commit, file string) (string, error) {
	raw, cut, err := codehost.ReadText(ctx, g.service,
		"/api/v4/projects/"+url.PathEscape(path)+"/repository/files/"+url.PathEscape(file)+"/raw?ref="+url.QueryEscape(commit))
	if err != nil {
		return "", err
	}
	if len(raw) > codehost.MaxFile {
		raw, cut = raw[:codehost.MaxFile], true
	}
	return codehost.AsText([]byte(raw), cut)
}

func (g gitlab) Summary(ctx context.Context, path, kind string, number int64) (codehost.Summary, error) {
	var found struct {
		gitlabSubject
		Author struct{ Username string }
	}
	if err := g.get(ctx, fmt.Sprintf("/projects/%s/%s/%d", url.PathEscape(path), gitlabPart(kind), number), &found); err != nil {
		return codehost.Summary{}, err
	}
	if found.Number != number {
		return codehost.Summary{}, errors.New("the host answered with another subject")
	}
	shaped := found.shape(kind)
	return codehost.Summary{Kind: kind, Title: shaped.Title, Author: found.Author.Username, State: shaped.State}, nil
}
