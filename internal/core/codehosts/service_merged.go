package codehosts

import (
	"context"
	"errors"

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
	projects, err := q.LinkGitHubMentions(ctx, one)
	if err != nil || kind != codehost.PullRequest || state != "merged" || before == "merged" {
		return projects, err
	}
	return projects, completeMerged(ctx, tx, one)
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
			if err := q.NoteCompletedByMerge(ctx, queries.NoteCompletedByMergeParams{ItemID: item.ID, Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number}); err != nil {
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
