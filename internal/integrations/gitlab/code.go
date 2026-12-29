package gitlab

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"

	"kam/internal/contracts/points/codehost"
)

func (g gitlab) Source(ctx context.Context, id int64) (codehost.Source, error) {
	var found struct {
		gitlabProject
		Branch     string `json:"default_branch"`
		Visibility string
	}
	if err := g.get(ctx, fmt.Sprintf("/projects/%d", id), &found); err != nil {
		return codehost.Source{}, err
	}
	if found.ID != id || found.Path == "" {
		return codehost.Source{}, errors.New("the host answered with another repository")
	}
	source := codehost.Source{ID: id, Path: found.Path, Branch: found.Branch, Open: found.Visibility == "public"}
	if found.Branch == "" {
		return source, codehost.ErrEmpty
	}
	var branch struct{ Commit struct{ ID string } }
	err := g.get(ctx, fmt.Sprintf("/projects/%d/repository/branches/%s", id, url.PathEscape(source.Branch)), &branch)
	if err == nil && branch.Commit.ID == "" {
		err = codehost.ErrEmpty
	}
	source.Commit = branch.Commit.ID
	return source, err
}

func (g gitlab) Archive(ctx context.Context, from codehost.Source) (io.ReadCloser, error) {
	return codehost.Download(ctx, g.service, fmt.Sprintf("/api/v4/projects/%d/repository/archive.tar.gz?sha=%s", from.ID, url.QueryEscape(from.Commit)))
}

func (g gitlab) History(ctx context.Context, from codehost.Source, file string) ([]codehost.Past, error) {
	var found []struct {
		ID, Message string
		Who         string     `json:"author_name"`
		At          gitlabTime `json:"created_at"`
	}
	query := url.Values{"ref_name": {from.Commit}, "path": {file}, "per_page": {strconv.Itoa(codehost.PastShown)}}
	if err := g.get(ctx, fmt.Sprintf("/projects/%d/repository/commits?%s", from.ID, query.Encode()), &found); err != nil {
		return nil, err
	}
	past := make([]codehost.Past, 0, len(found))
	for _, one := range found {
		past = append(past, codehost.Past{Hash: one.ID, Message: one.Message, Who: one.Who, At: one.At.Time})
	}
	return past, nil
}

func (g gitlab) FileURL(from codehost.Source, file string, line int) string {
	return codehost.Lined(g.service.URL+"/"+codehost.Escaped(from.Path)+"/-/blob/"+url.PathEscape(from.Commit)+"/"+codehost.Escaped(file), "#L", line)
}
