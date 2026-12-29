package gitea

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"kam/internal/contracts/points/codehost"
)

func (g gitea) Progress(ctx context.Context, from codehost.Repository, number int64) (codehost.Progress, error) {
	at := codehost.RepositoryPath(from.Path)
	var pull struct {
		Number int64
		Head   struct{ SHA string }
	}
	if err := g.get(ctx, fmt.Sprintf("%s/pulls/%d", at, number), &pull); err != nil {
		return codehost.Progress{}, err
	}
	if pull.Number != number {
		return codehost.Progress{}, errors.New("the host answered with another pull request")
	}
	var said []codehost.Verdict
	for page := 1; page <= 5; page++ {
		var reviews []struct {
			User      struct{ Login string }
			State     string
			Dismissed bool
			Stale     bool
		}
		if err := g.get(ctx, fmt.Sprintf("%s/pulls/%d/reviews?limit=50&page=%d", at, number, page), &reviews); err != nil {
			return codehost.Progress{}, err
		}
		for _, one := range reviews {
			switch {
			case one.Dismissed:
				said = append(said, codehost.Verdict{Who: one.User.Login, State: ""})
			case one.State == "APPROVED":
				said = append(said, codehost.Verdict{Who: one.User.Login, State: codehost.Approved})
			case one.State == "REQUEST_CHANGES":
				said = append(said, codehost.Verdict{Who: one.User.Login, State: codehost.ChangesRequested})
			case one.State == "REQUEST_REVIEW":
				// Asked again: what this reviewer said before does not count anymore.
				said = append(said, codehost.Verdict{Who: one.User.Login, State: ""})
			}
		}
		if len(reviews) < 50 {
			break
		}
	}
	progress := codehost.Progress{Review: codehost.ReviewOf(said)}
	if pull.Head.SHA == "" {
		return progress, nil
	}
	// Gitea and Forgejo Actions, and outside services, report commit statuses.
	var status struct {
		State      string
		TotalCount int `json:"total_count"`
	}
	if err := codehost.Optional(g.get(ctx, at+"/commits/"+url.PathEscape(pull.Head.SHA)+"/status", &status)); err != nil {
		return progress, err
	}
	if status.TotalCount > 0 {
		progress.Checks = codehost.StatusOf(status.State)
	}
	return progress, nil
}
