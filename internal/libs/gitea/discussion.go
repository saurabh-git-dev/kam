package gitea

import (
	"context"
	"errors"
	"fmt"
	"time"

	"kam/internal/contracts/points/codehost"
)

func (g gitea) Look(ctx context.Context, id int64) (string, bool, error) {
	var found struct {
		giteaRepository
		Private, Internal bool
	}
	if err := g.get(ctx, fmt.Sprintf("/repositories/%d", id), &found); err != nil {
		return "", false, err
	}
	if found.ID != id || found.FullName == "" {
		return "", false, errors.New("the host answered with another repository")
	}
	return found.FullName, !found.Private && !found.Internal, nil
}

func (g gitea) Discussion(ctx context.Context, from codehost.Repository, kind string, number int64) (codehost.Discussion, error) {
	var d codehost.Discussion
	base := codehost.RepositoryPath(from.Path)
	type user struct{ Login string }
	var subject struct {
		giteaSubject
		User user
	}
	part := "issues"
	if kind == codehost.PullRequest {
		part = "pulls"
	}
	if err := g.get(ctx, fmt.Sprintf("%s/%s/%d", base, part, number), &subject); err != nil {
		return d, err
	}
	if subject.Number != number {
		return d, errors.New("the host answered with another subject")
	}
	shaped := subject.shape(kind)
	d.Title, d.State, d.Author, d.Branch, d.Body = shaped.Title, shaped.State, subject.User.Login, shaped.Branch, shaped.Body
	var comments []struct {
		Body      string
		User      user
		CreatedAt time.Time `json:"created_at"`
	}
	if err := g.get(ctx, fmt.Sprintf("%s/issues/%d/comments?limit=%d", base, number, codehost.NotesRead), &comments); err != nil {
		return d, err
	}
	d.More = len(comments) == codehost.NotesRead
	for _, one := range comments {
		d.Comments = append(d.Comments, codehost.Note{Who: one.User.Login, Text: one.Body, At: one.CreatedAt})
	}
	if kind == codehost.PullRequest {
		var reviews []struct {
			Body, State string
			User        user
			SubmittedAt time.Time `json:"submitted_at"`
		}
		if err := g.get(ctx, fmt.Sprintf("%s/pulls/%d/reviews?limit=%d", base, number, codehost.NotesRead), &reviews); err != nil {
			return d, err
		}
		d.More = d.More || len(reviews) == codehost.NotesRead
		for _, one := range reviews {
			d.Comments = append(d.Comments, codehost.Note{Who: one.User.Login, Text: codehost.ReviewText(one.State, one.Body), At: one.SubmittedAt})
		}
		diff, cut, err := codehost.ReadText(ctx, g.service, fmt.Sprintf("/api/v1%s/pulls/%d.diff", base, number))
		if err != nil {
			return d, err
		}
		d.Files, d.More = codehost.SplitDiff(diff), d.More || cut
	}
	d.Tidy()
	return d, nil
}
