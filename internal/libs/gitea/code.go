package gitea

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"time"

	"kam/internal/contracts/points/codehost"
)

func (g gitea) Source(ctx context.Context, id int64) (codehost.Source, error) {
	var found struct {
		giteaRepository
		Branch   string `json:"default_branch"`
		Private  bool
		Internal bool
		Empty    bool
	}
	if err := g.get(ctx, fmt.Sprintf("/repositories/%d", id), &found); err != nil {
		return codehost.Source{}, err
	}
	if found.ID != id || found.FullName == "" {
		return codehost.Source{}, errors.New("the host answered with another repository")
	}
	source := codehost.Source{ID: id, Path: found.FullName, Branch: found.Branch, Open: !found.Private && !found.Internal}
	if found.Empty || found.Branch == "" {
		return source, codehost.ErrEmpty
	}
	var branch struct{ Commit struct{ ID string } }
	err := g.get(ctx, codehost.RepositoryPath(source.Path)+"/branches/"+codehost.Escaped(source.Branch), &branch)
	if err == nil && branch.Commit.ID == "" {
		err = codehost.ErrEmpty
	}
	source.Commit = branch.Commit.ID
	return source, err
}

func (g gitea) Archive(ctx context.Context, from codehost.Source) (io.ReadCloser, error) {
	return codehost.Download(ctx, g.service, "/api/v1"+codehost.RepositoryPath(from.Path)+"/archive/"+url.PathEscape(from.Commit)+".tar.gz")
}

func (g gitea) History(ctx context.Context, from codehost.Source, file string) ([]codehost.Past, error) {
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
	query := url.Values{"sha": {from.Commit}, "path": {file}, "limit": {strconv.Itoa(codehost.PastShown)}, "stat": {"false"}, "files": {"false"}, "verification": {"false"}}
	if err := g.get(ctx, codehost.RepositoryPath(from.Path)+"/commits?"+query.Encode(), &found); err != nil {
		return nil, err
	}
	past := make([]codehost.Past, 0, len(found))
	for _, one := range found[:min(len(found), codehost.PastShown)] {
		past = append(past, codehost.Past{Hash: one.SHA, Message: one.Commit.Message, Who: one.Commit.Author.Name, At: one.Commit.Author.Date})
	}
	return past, nil
}

func (g gitea) FileURL(from codehost.Source, file string, line int) string {
	return codehost.Lined(g.page(from.Path)+"/src/commit/"+url.PathEscape(from.Commit)+"/"+codehost.Escaped(file), "#L", line)
}
