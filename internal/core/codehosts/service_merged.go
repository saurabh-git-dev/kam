package codehosts

import (
	"context"
	"errors"
	"slices"

	"kam/internal/contracts/codehost"
	"kam/internal/core/codehosts/queries"
	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// saveSubject keeps what a host says about an issue or pull request and links it to the items it names. An item that
// waits for this pull request is completed when it is merged now. Later news about it does not do that again.
// tx is the transaction of the change, which the rules for merged pull requests take part in.
func saveSubject(ctx context.Context, tx pgx.Tx, one queries.LinkGitHubMentionsParams, kind, state string, save func() (int64, error)) ([]string, error) {
	q := queries.New(tx)
	before, err := q.CodeSubjectState(ctx, queries.CodeSubjectStateParams{Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if saved, err := save(); err != nil || saved == 0 {
		return nil, err
	}
	rows, err := q.LinkGitHubMentions(ctx, one)
	if err != nil {
		return nil, err
	}
	projects, err := noteMentionLinks(ctx, tx, one.Host, rows)
	if err != nil || kind != codehost.PullRequest || state != "merged" || before == "merged" {
		return projects, err
	}
	return projects, completeMerged(ctx, tx, one)
}

// noteMentionLinks writes the history of the links that the text of the host made or took away, done by the host's
// bot, and returns the projects whose items changed.
func noteMentionLinks(ctx context.Context, tx pgx.Tx, host string, rows []queries.LinkGitHubMentionsRow) ([]string, error) {
	var projects []string
	change := items.CodeChange{Via: "mention"}
	for _, row := range rows {
		if !slices.Contains(projects, row.Key) {
			projects = append(projects, row.Key)
		}
		if row.Change != "" {
			change.ObjectID = row.ObjectID
			change.Items, change.Changes = append(change.Items, row.ItemID), append(change.Changes, row.Change)
		}
	}
	if len(change.Items) == 0 {
		return projects, nil
	}
	bot, err := queries.New(tx).HostBot(ctx, host)
	if err != nil {
		return nil, err
	}
	change.Actor = bot
	return projects, items.NoteCodeChanges(ctx, tx, change)
}

func completeMerged(ctx context.Context, tx pgx.Tx, one queries.LinkGitHubMentionsParams) error {
	q := queries.New(tx)
	ids, err := q.HoldMergeRules(ctx, queries.HoldMergeRulesParams{Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number})
	if err != nil || len(ids) == 0 {
		return err
	}
	waiting, err := q.ItemsToComplete(ctx, ids)
	if err != nil || len(waiting) == 0 {
		return err
	}
	if err := q.MarkMergeSource(ctx); err != nil {
		return err
	}
	// The bot of the host does it. The person who switched the rule on only lends their rights.
	bot, err := q.HostBot(ctx, one.Host)
	if err != nil {
		return err
	}
	object, err := q.CodeSubjectID(ctx, queries.CodeSubjectIDParams{Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number})
	if err != nil {
		return err
	}
	comments, err := q.HostBotMayComment(ctx, bot)
	if err != nil {
		return err
	}
	// One of them may block another, so those that are refused get another try after the rest.
	for moved := true; moved; {
		moved = false
		var refused []queries.ItemsToCompleteRow
		for _, item := range waiting {
			count, err := items.MoveItems(ctx, tx, items.MoveItemsParams{Key: item.Key, Actor: item.SetBy, ItemIds: []uuid.UUID{item.ID}, StateID: item.StateID,
				ShownAs: pgtype.UUID{Bytes: bot, Valid: true}}, false)
			if _, ok := errors.AsType[*items.BlockedWork](err); ok {
				refused = append(refused, item)
				continue
			}
			if err != nil {
				return err
			}
			if count == 0 {
				continue
			}
			moved = true
			if err := items.NoteCodeChanges(ctx, tx, items.CodeChange{Actor: bot, ObjectID: object, Items: []uuid.UUID{item.ID}, Changes: []string{"completed"}}); err != nil {
				return err
			}
			// The comment names no repository, because not everyone who reads the item may open it.
			if comments {
				if _, err := items.AddComment(ctx, tx, items.AddCommentParams{ItemID: item.ID, Author: bot, Body: "Done: " + mergedWord(one.Number) + ".",
					OnBehalfOf: pgtype.UUID{Bytes: item.SetBy, Valid: true}}); err != nil {
					return err
				}
			}
		}
		waiting = refused
	}
	for _, item := range waiting {
		if err := q.NoteMergeHeld(ctx, queries.NoteMergeHeldParams{ItemID: item.ID, Actor: item.SetBy, Bot: bot}); err != nil {
			return err
		}
	}
	return nil
}

// mergedWord is how a merge is said, short: GitLab's merge requests have negative numbers here.
func mergedWord(number int64) string {
	if number < 0 {
		return "MR merged"
	}
	return "PR merged"
}

// linkByHand links an issue or a pull request to an item, and writes the history when that changed it.
func linkByHand(ctx context.Context, tx pgx.Tx, arg queries.SaveItemGitHubLinkParams) error {
	row, err := queries.New(tx).SaveItemGitHubLink(ctx, arg)
	if err != nil || !row.Changed {
		return err
	}
	return items.NoteCodeChanges(ctx, tx, items.CodeChange{Actor: arg.Actor, ObjectID: row.ObjectID, Items: []uuid.UUID{row.ItemID}, Changes: []string{"linked"}})
}

func unlinkByHand(ctx context.Context, tx pgx.Tx, arg queries.DismissItemGitHubLinkParams) error {
	row, err := queries.New(tx).DismissItemGitHubLink(ctx, arg)
	if err != nil || !row.Changed {
		return err
	}
	return items.NoteCodeChanges(ctx, tx, items.CodeChange{Actor: arg.Actor, ObjectID: row.ObjectID, Items: []uuid.UUID{row.ItemID}, Changes: []string{"unlinked"}})
}
