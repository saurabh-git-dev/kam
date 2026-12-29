package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"kam/internal/contracts/points/codehost"
)

func (g gitlab) Look(ctx context.Context, id int64) (string, bool, error) {
	var found struct {
		gitlabProject
		Visibility string
	}
	if err := g.get(ctx, fmt.Sprintf("/projects/%d", id), &found); err != nil {
		return "", false, err
	}
	if found.ID != id || found.Path == "" {
		return "", false, errors.New("the host answered with another repository")
	}
	return found.Path, found.Visibility == "public", nil
}

func (g gitlab) Discussion(ctx context.Context, from codehost.Repository, kind string, number int64) (codehost.Discussion, error) {
	var d codehost.Discussion
	iid := codehost.Signed(kind, number)
	base := fmt.Sprintf("/projects/%d/%s/%d", from.ID, gitlabPart(kind), iid)
	type user struct{ Username string }
	var subject struct {
		gitlabSubject
		Author user
	}
	if err := g.get(ctx, base, &subject); err != nil {
		return d, err
	}
	if subject.ProjectID != from.ID || subject.Number != iid {
		return d, errors.New("the host answered with another subject")
	}
	shaped := subject.shape(kind)
	d.Title, d.State, d.Author, d.Branch, d.Body = shaped.Title, shaped.State, subject.Author.Username, shaped.Branch, shaped.Body
	var notes []struct {
		Body      string
		Author    user
		CreatedAt gitlabTime `json:"created_at"`
		// Changes of the state, written by GitLab itself.
		System   bool
		Position *struct {
			NewPath string `json:"new_path"`
		}
	}
	query := url.Values{"per_page": {fmt.Sprint(codehost.NotesRead)}, "sort": {"asc"}, "order_by": {"created_at"}}
	if err := g.get(ctx, base+"/notes?"+query.Encode(), &notes); err != nil {
		return d, err
	}
	d.More = len(notes) == codehost.NotesRead
	for _, one := range notes {
		if one.System {
			continue
		}
		note := codehost.Note{Who: one.Author.Username, Text: one.Body, At: one.CreatedAt.Time}
		if one.Position != nil {
			note.File = one.Position.NewPath
		}
		d.Comments = append(d.Comments, note)
	}
	if kind == codehost.PullRequest {
		var diffs []struct {
			OldPath string `json:"old_path"`
			NewPath string `json:"new_path"`
			Diff    string
			New     bool `json:"new_file"`
			Renamed bool `json:"renamed_file"`
			Deleted bool `json:"deleted_file"`
		}
		if err := g.get(ctx, fmt.Sprintf("%s/diffs?per_page=%d", base, codehost.NotesRead), &diffs); err != nil {
			return d, err
		}
		d.More = d.More || len(diffs) == codehost.NotesRead
		for _, one := range diffs {
			file := codehost.ChangedFile{Name: one.NewPath, Status: "modified", Patch: strings.TrimSuffix(one.Diff, "\n")}
			switch {
			case one.New:
				file.Status = "added"
			case one.Deleted:
				file.Name, file.Status = one.OldPath, "removed"
			case one.Renamed:
				file.Status = "renamed"
			}
			d.Files = append(d.Files, codehost.Counted(file))
		}
	}
	d.Tidy()
	return d, nil
}
