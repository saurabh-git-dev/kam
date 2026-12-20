package codehosts

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	"kam/internal/contracts/codehost"
	"kam/internal/core/codehosts/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const maxCommitsOfPush = 100

var commitHash = regexp.MustCompile(`^[0-9a-f]{40,64}$`)

// eventName is the name of an event that is safe to keep.
var eventName = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

// storedTitle is one line of a host, safe to keep.
func storedTitle(text string) string {
	title := []rune(support.ScrubSecrets(strings.ReplaceAll(strings.ToValidUTF8(text, ""), "\x00", "")))
	if len(title) > 300 {
		title = title[:300]
	}
	return string(title)
}

// SaveCodeEvent can run twice for the same message, because older news never replaces newer.
func SaveCodeEvent(ctx context.Context, tx pgx.Tx, row queries.CodeHost, event codehost.Event) ([]string, error) {
	q := queries.New(tx)
	source, err := q.CodeHostRepository(ctx, queries.CodeHostRepositoryParams{HostID: row.ID, RepositoryID: event.Repository.ID})
	if err != nil {
		return nil, err
	}
	if eventName.MatchString(event.Name) {
		name := event.Repository.Path
		if name == "" {
			name = source.Name
		}
		if err := q.NoteCodeHostEvent(ctx, queries.NoteCodeHostEventParams{HostID: row.ID, RepositoryID: source.RepositoryID, LastEvent: &event.Name, Name: name}); err != nil {
			return nil, err
		}
	}
	if one := event.Subject; one != nil {
		if event.Removed {
			return nil, q.DeleteGitHubItem(ctx, queries.DeleteGitHubItemParams{Host: row.ID.String(), RepositoryID: source.RepositoryID, Number: one.Number})
		}
		if one.Title == "" || one.UpdatedAt.IsZero() {
			return nil, nil
		}
		refs, numbers := itemMentions(one.Title + "\n" + one.Body + "\n" + strings.ReplaceAll(one.Branch, "_", " "))
		return saveSubject(ctx, tx, queries.LinkGitHubMentionsParams{Host: row.ID.String(), RepositoryID: source.RepositoryID, Number: one.Number,
			Refs: refs, Numbers: numbers}, one.Kind, one.State, func() (int64, error) {
			return SaveCodeSubject(ctx, q, row, source.RepositoryID, *one)
		})
	}
	add := func(kind, ref, title, text string) error {
		refs, numbers := itemMentions(text)
		if len(refs) == 0 {
			return nil
		}
		return q.AddCodeRef(ctx, queries.AddCodeRefParams{Host: row.ID.String(), RepositoryID: source.RepositoryID,
			Kind: kind, Ref: ref, Title: storedTitle(title), Refs: refs, Numbers: numbers})
	}
	if branch := event.Branch; branch != "" && len(branch) <= 255 {
		if event.Gone {
			return nil, q.RemoveCodeBranch(ctx, queries.RemoveCodeBranchParams{Host: row.ID.String(), RepositoryID: source.RepositoryID, Ref: branch})
		}
		// A name is kept as it is, because the link needs it. One with a secret in it is left out.
		if storedTitle(branch) == branch {
			if err := add(codehost.Branch, branch, branch, strings.ReplaceAll(branch, "_", " ")); err != nil {
				return nil, err
			}
		}
	}
	for _, one := range event.Changes[:min(len(event.Changes), maxCommitsOfPush)] {
		title, _, _ := strings.Cut(strings.TrimSpace(one.Message), "\n")
		if commitHash.MatchString(one.Hash) {
			if err := add(codehost.Commit, one.Hash, title, one.Message); err != nil {
				return nil, err
			}
		}
	}
	return nil, nil
}

// clockSkew is how far ahead of kam the clock of a host may be.
const clockSkew = 5 * time.Minute

// sourceTime keeps a time from a host from lying far ahead. Older news never replaces newer, so one time in the future
// would freeze the subject until then.
func sourceTime(at, now time.Time) time.Time {
	if at.After(now.Add(clockSkew)) {
		return now
	}
	return at
}

func SaveCodeSubject(ctx context.Context, q *queries.Queries, row queries.CodeHost, repositoryID int64, one codehost.Subject) (int64, error) {
	title := storedTitle(one.Title)
	if one.Confidential {
		// The host is asked for its title for each person, so it is not kept.
		title = "Confidential issue"
	}
	return q.SaveGitHubItem(ctx, queries.SaveGitHubItemParams{Host: row.ID.String(), RepositoryID: repositoryID, Number: one.Number, Kind: one.Kind,
		Title: title, State: one.State, SourceUpdatedAt: pgtype.Timestamptz{Time: sourceTime(one.UpdatedAt, time.Now()), Valid: true}})
}

// CodeHostView is what one person can see of one host right now.
type CodeHostView struct {
	ID         uuid.UUID     `json:"id"`
	Kind       string        `json:"kind" enum:"@codehost"`
	Name       string        `json:"name"`
	Status     string        `json:"status" enum:"unlinked,reconnect,ready"`
	Unverified bool          `json:"unverified"`
	Host       codehost.Host `json:"-"`
	names      map[int64]string
	// read has what the account can read, because the repository alone does not tell.
	read map[CodeThing]codehost.Subject
}

// CodeThing is something that a link points to. Branches and commits are one thing, without a number.
type CodeThing struct {
	RepositoryID, Number int64
	Kind                 string
}

func CodeOf(repositoryID int64) CodeThing { return CodeThing{repositoryID, 0, codehost.Branch} }

func (view *CodeHostView) Look(ctx context.Context, wanted []CodeThing) {
	var mu sync.Mutex
	ended := false
	note := func(err error) {
		if errors.Is(err, codehost.ErrSignIn) {
			mu.Lock()
			ended = true
			mu.Unlock()
		}
	}
	ids := make([]int64, len(wanted))
	for i, one := range wanted {
		ids[i] = one.RepositoryID
	}
	names, verified := codehost.Visible(ids, func(id int64) (string, bool) {
		repo, err := view.Host.Repository(ctx, id)
		note(err)
		return repo.Path, err == nil || errors.Is(err, codehost.ErrHidden)
	})
	read, all := map[CodeThing]codehost.Subject{}, true
	if !ended {
		read, all = readable(ctx, view.Host, names, wanted, note)
	}
	if ended {
		view.Status = "reconnect"
		return
	}
	view.names, view.read, view.Unverified = names, read, !verified || !all
}

// readable asks about each kind of thing in each repository, a few at a time. all is false when a question had no answer.
func readable(ctx context.Context, host codehost.Host, names map[int64]string, wanted []CodeThing, note func(error)) (read map[CodeThing]codehost.Subject, all bool) {
	groups, asked := map[CodeThing][]int64{}, map[CodeThing]bool{}
	for _, one := range wanted {
		if names[one.RepositoryID] != "" && !asked[one] {
			asked[one] = true
			group := CodeThing{RepositoryID: one.RepositoryID, Kind: one.Kind}
			groups[group] = append(groups[group], one.Number)
		}
	}
	read, all = map[CodeThing]codehost.Subject{}, true
	var mu sync.Mutex
	var wait sync.WaitGroup
	slots := make(chan struct{}, 4)
	for group, numbers := range groups {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			from := codehost.Repository{ID: group.RepositoryID, Path: names[group.RepositoryID]}
			var found []codehost.Subject
			var err error
			if group.Kind == codehost.Branch {
				var ok bool
				if ok, err = host.ReadsCode(ctx, from); ok {
					found = []codehost.Subject{{}}
				}
			} else {
				found, err = host.Readable(ctx, from, group.Kind, numbers)
			}
			note(err)
			mu.Lock()
			defer mu.Unlock()
			all = all && err == nil
			for _, one := range found {
				read[CodeThing{group.RepositoryID, one.Number, group.Kind}] = one
			}
		})
	}
	wait.Wait()
	return read, all
}

// Path gives the repository of something that this person may see.
func (view *CodeHostView) Path(thing CodeThing) string {
	if _, ok := view.read[thing]; !ok {
		return ""
	}
	return view.names[thing.RepositoryID]
}

func (view *CodeHostView) Link(repositoryID, number int64, kind, title, state string) (DevelopmentLink, bool) {
	thing := CodeThing{repositoryID, number, kind}
	path := view.Path(thing)
	if path == "" {
		return DevelopmentLink{}, false
	}
	if now := view.read[thing]; now.Title != "" {
		title, state = storedTitle(now.Title), now.State
	}
	return DevelopmentLink{Host: view.ID.String(), RepositoryID: repositoryID, Repository: path, Number: number, Kind: kind, Title: title, State: state,
		URL: view.Host.SubjectURL(path, kind, number)}, true
}
