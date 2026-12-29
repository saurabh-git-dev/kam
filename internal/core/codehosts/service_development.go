package codehosts

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"kam/internal/contracts/points/codehost"
	"kam/internal/core/codehosts/queries"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const maxMentions = 50

var itemReference = regexp.MustCompile(`(?i)\b([a-z]{2,6})-([1-9][0-9]{0,8})\b`)

func subjectMentions(subject codehost.Subject) (refs []string, numbers []int64) {
	return itemMentions(subject.Title + "\n" + subject.Body + "\n" + strings.ReplaceAll(subject.Branch, "_", " "))
}

func itemMentions(text string) (refs []string, numbers []int64) {
	refs, numbers = []string{}, []int64{}
	seen := make(map[string]bool)
	for _, match := range itemReference.FindAllStringSubmatch(text, -1) {
		ref := strings.ToUpper(match[1]) + "-" + match[2]
		number, err := strconv.ParseInt(match[2], 10, 64)
		if err != nil || seen[ref] {
			continue
		}
		seen[ref] = true
		refs, numbers = append(refs, ref), append(numbers, number)
		if len(refs) == maxMentions {
			break
		}
	}
	return refs, numbers
}

func SaveAppSubject(ctx context.Context, tq *queries.Queries, host string, repositoryID int64, subject codehost.Subject) (int64, error) {
	return tq.SaveCodeObject(ctx, queries.SaveCodeObjectParams{
		Host: host, RepositoryID: repositoryID, Number: subject.Number, Kind: subject.Kind,
		Title: storedTitle(subject.Title), State: subject.State,
		SourceUpdatedAt: pgtype.Timestamptz{Time: subject.UpdatedAt, Valid: true},
	})
}

func recordAppSubject(ctx context.Context, tx pgx.Tx, host string, repositoryID int64, subject codehost.Subject, removed bool) ([]string, error) {
	if repositoryID <= 0 || subject.Number <= 0 {
		return nil, nil
	}
	tq := queries.New(tx)
	if removed {
		return nil, tq.DeleteCodeObject(ctx, queries.DeleteCodeObjectParams{
			Host: host, RepositoryID: repositoryID, Number: subject.Number,
		})
	}
	if subject.Title == "" || subject.UpdatedAt.IsZero() {
		return nil, nil
	}
	refs, numbers := subjectMentions(subject)
	return saveSubject(ctx, tx, queries.LinkCodeMentionsParams{
		Host: host, RepositoryID: repositoryID, Number: subject.Number, Refs: refs, Numbers: numbers,
	}, subject.Kind, subject.State, func() (int64, error) {
		return SaveAppSubject(ctx, tq, host, repositoryID, subject)
	})
}

type DevelopmentLink struct {
	// Host is the ID of the code host, and HostKind its kind.
	Host         string `json:"host"`
	HostKind     string `json:"hostKind" enum:"@codehost"`
	RepositoryID int64  `json:"repositoryId"`
	Repository   string `json:"repository"`
	Number       int64  `json:"number"`
	Kind         string `json:"kind" enum:"issue,pull_request,branch,commit"`
	Title        string `json:"title"`
	State        string `json:"state" enum:"open,draft,closed,merged"`
	URL          string `json:"url"`
	// Ref is the name of a branch or the hash of a commit, which have no number.
	Ref string `json:"ref,omitempty"`
	// Progress is for an open pull request: what reviewers said and how its checks went, as the account of the person
	// sees them. It is left out when the host did not tell.
	Progress *codehost.Progress `json:"progress,omitempty"`
}

// HiddenLink is a link that this person cannot open. Only that it exists, and its kind, are shown.
type HiddenLink struct {
	Kind string `json:"kind" enum:"issue,pull_request,branch,commit"`
	// Why is unlinked, reconnect, denied or unverified: no account, an account to connect again, an account that may
	// not open it, or a host that did not answer.
	Why string `json:"why" enum:"unlinked,reconnect,denied,unverified"`
}

// DevelopmentEvent is a change to the links of an item: linked, unlinked or completed by a merge.
type DevelopmentEvent struct {
	ID           int64              `json:"id"`
	At           pgtype.Timestamptz `json:"at"`
	Linked       bool               `json:"linked"`
	Automatic    bool               `json:"automatic"`
	Completed    bool               `json:"completed"`
	RepositoryID int64              `json:"repositoryId"`
	Number       int64              `json:"number"`
	Title        string             `json:"title"`
	// Name is who did it: a person, or the host for what it did by itself.
	Name       string `json:"name"`
	Person     string `json:"person"`
	Kind       string `json:"kind" enum:"issue,pull_request,branch,commit"`
	Repository string `json:"repository"`
	URL        string `json:"url"`
	Host       string `json:"host"`
	HostKind   string `json:"hostKind" enum:"@codehost"`
	Ref        string `json:"ref,omitempty"`
}
