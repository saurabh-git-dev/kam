package codehosts

import (
	"context"
	"errors"
	"slices"

	"kam/internal/contracts/points/codehost"
	"kam/internal/core/codehosts/queries"
	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// saveSubject keeps what a host says about an issue or pull request and links it to the items it names. An item that
// waits for this pull request is completed when it is merged now. Later news about it does not do that again.
// tx is the transaction of the change, which the rules for merged pull requests take part in.
func saveSubject(ctx context.Context, tx pgx.Tx, one queries.LinkCodeMentionsParams, kind, state string, save func() (int64, error)) ([]string, error) {
	q := queries.New(tx)
	before, err := q.CodeSubjectState(ctx, queries.CodeSubjectStateParams{Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if saved, err := save(); err != nil || saved == 0 {
		return nil, err
	}
	rows, err := q.LinkCodeMentions(ctx, one)
	if err != nil {
		return nil, err
	}
	projects, err := noteMentionLinks(ctx, tx, one.Host, rows)
	if err != nil || kind != codehost.PullRequest || state != "merged" || before == "merged" {
		return projects, err
	}
	return projects, completeMerged(ctx, tx, one)
}

func noteMentionLinks(ctx context.Context, tx pgx.Tx, host string, rows []queries.LinkCodeMentionsRow) ([]string, error) {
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
	return projects, items.AddCodeActivities(ctx, tx, change)
}

// completeMerged says on every item linked to the merged pull request that it was merged, where the host's bot may
// comment, and then completes those whose person asked for it: when no other pull request of theirs is still open and
// the move is allowed. Otherwise their status stays.
func completeMerged(ctx context.Context, tx pgx.Tx, one queries.LinkCodeMentionsParams) error {
	q := queries.New(tx)
	bot, err := q.HostBot(ctx, one.Host)
	if err != nil {
		return err
	}
	// Two pull requests of one item merged at the same moment must not both see the other one open.
	ids, err := q.HoldMergeRules(ctx, queries.HoldMergeRulesParams{Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number})
	if err != nil {
		return err
	}
	if err := q.MarkMergeSource(ctx); err != nil {
		return err
	}
	if err := commentMerged(ctx, tx, one, bot); err != nil || len(ids) == 0 {
		return err
	}
	waiting, err := q.ItemsToComplete(ctx, queries.ItemsToCompleteParams{ItemIds: ids, Bot: bot})
	if err != nil || len(waiting) == 0 {
		return err
	}
	object, err := q.CodeSubjectID(ctx, queries.CodeSubjectIDParams{Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number})
	if err != nil {
		return err
	}
	// One of them may block another, so those that are refused get another try after the rest.
	for moved := true; moved; {
		moved = false
		var refused []queries.ItemsToCompleteRow
		for _, item := range waiting {
			count, err := items.MoveItems(ctx, tx, items.MoveItemsParams{Key: item.Key, Actor: bot, ItemIds: []uuid.UUID{item.ID}, StateID: item.StateID}, false)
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
			if err := items.AddCodeActivities(ctx, tx, items.CodeChange{Actor: bot, ObjectID: object, Items: []uuid.UUID{item.ID}, Changes: []string{"completed"}}); err != nil {
				return err
			}
		}
		waiting = refused
	}
	return nil
}

// commentMerged says on each item linked to the pull request, as the host's bot, that it was merged, with a link to it
// when the host gives its address. Everyone who reads the item sees the link, and so which repository it is in.
func commentMerged(ctx context.Context, tx pgx.Tx, one queries.LinkCodeMentionsParams, bot uuid.UUID) error {
	q := queries.New(tx)
	linked, err := q.MergedItems(ctx, queries.MergedItemsParams{Host: one.Host, RepositoryID: one.RepositoryID, Number: one.Number, Bot: bot})
	if err != nil || !slices.ContainsFunc(linked, func(r queries.MergedItemsRow) bool { return r.Comments }) {
		return err
	}
	address := ""
	repository, err := q.MergedRepository(ctx, queries.MergedRepositoryParams{Host: one.Host, RepositoryID: one.RepositoryID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if repository.Path != "" {
		if host, err := codehost.Open(repository.Kind, repository.Address, ""); err == nil {
			address = host.SubjectURL(repository.Path, codehost.PullRequest, one.Number)
		}
	}
	body := mergedText(repository.Kind, one.Number, address)
	for _, item := range linked {
		if !item.Comments {
			continue
		}
		if _, err := items.AddComment(ctx, tx, items.AddCommentParams{ItemID: item.ID, Author: bot, Body: body}); err != nil {
			return err
		}
	}
	return nil
}

// mergedText is the comment on a merge, as the family of the host writes it: "PR merged: [#12](address)" by default.
// Without an address the number has no link.
func mergedText(hostKind string, number int64, address string) string {
	word, ref := codehost.Reference(hostKind, codehost.PullRequest, number)
	words := word + " merged"
	if address == "" {
		return words + ": " + ref
	}
	return words + ": [" + ref + "](" + address + ")"
}

func linkByHand(ctx context.Context, tx pgx.Tx, arg queries.SaveItemCodeLinkParams) error {
	row, err := queries.New(tx).SaveItemCodeLink(ctx, arg)
	if err != nil || !row.Changed {
		return err
	}
	return items.AddCodeActivities(ctx, tx, items.CodeChange{Actor: arg.Actor, ObjectID: row.ObjectID, Items: []uuid.UUID{row.ItemID}, Changes: []string{"linked"}})
}

// linkRefByHand links a branch or a commit. pgx.ErrNoRows when its repository is not linked to the item's project.
func linkRefByHand(ctx context.Context, tx pgx.Tx, arg queries.LinkCodeRefParams) error {
	row, err := queries.New(tx).LinkCodeRef(ctx, arg)
	if err != nil || !row.Changed {
		return err
	}
	return items.AddCodeActivities(ctx, tx, items.CodeChange{Actor: arg.Actor, ObjectID: row.ObjectID, Items: []uuid.UUID{row.ItemID}, Changes: []string{"linked"}})
}

func unlinkByHand(ctx context.Context, tx pgx.Tx, arg queries.DismissItemCodeLinkParams) error {
	row, err := queries.New(tx).DismissItemCodeLink(ctx, arg)
	if err != nil || !row.Changed {
		return err
	}
	return items.AddCodeActivities(ctx, tx, items.CodeChange{Actor: arg.Actor, ObjectID: row.ObjectID, Items: []uuid.UUID{row.ItemID}, Changes: []string{"unlinked"}})
}

func unlinkRefByHand(ctx context.Context, tx pgx.Tx, arg queries.DismissCodeRefParams) error {
	row, err := queries.New(tx).DismissCodeRef(ctx, arg)
	if err != nil || !row.Changed {
		return err
	}
	return items.AddCodeActivities(ctx, tx, items.CodeChange{Actor: arg.Actor, ObjectID: row.ObjectID, Items: []uuid.UUID{row.ItemID}, Changes: []string{"unlinked"}})
}
