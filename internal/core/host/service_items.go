package host

import (
	"context"
	"errors"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/board"
	"kam/internal/core/host/queries"
	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// What a provider's cards, forms and bot replies ask of core about people and work items. The rights of the person are
// checked in SQL. A tx is the provider's.

func (c hostCore) db(tx pgx.Tx) queries.DBTX {
	if tx == nil {
		return c.s.DB
	}
	return tx
}

func (c hostCore) queries(tx pgx.Tx) *queries.Queries {
	if tx == nil {
		return c.s.Queries
	}
	return c.s.Queries.WithTx(tx)
}

func (c hostCore) StoresFiles() bool { return c.s.Attachments != nil }

// people answers host.People for the provider of kind, in tx when it is a unit of work's.
type people struct {
	hostCore
	tx pgx.Tx
}

func (c people) Sender(ctx context.Context, sender uuid.UUID) (host.Sender, error) {
	if c.tx == nil {
		actor, err := c.s.Queries.Sender(ctx, sender)
		return host.Sender{ID: actor.ID, MayAsk: actor.MayAsk}, err
	}
	actor, err := c.s.Queries.WithTx(c.tx).LockSender(ctx, sender)
	return host.Sender{ID: actor.ID, MayAsk: actor.MayAsk}, err
}

func (c people) ActivePeople(ctx context.Context, people []uuid.UUID) ([]host.PersonName, error) {
	rows, err := c.queries(c.tx).ActivePeople(ctx, people)
	names := make([]host.PersonName, len(rows))
	for i, row := range rows {
		names[i] = host.PersonName{ID: row.ID, Name: row.Name}
	}
	return names, err
}

func (c people) Mentions(ctx context.Context, key string, people []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := c.queries(c.tx).Mentionable(ctx, queries.MentionableParams{ProjectKey: key, Ids: people})
	mentions := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		mentions[row.ID] = items.Mention(row.Name, row.ID)
	}
	return mentions, err
}

func (c actingCore) Refer(ctx context.Context, text string) (string, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return "", nobody
	}
	return items.Refer(ctx, c.db(c.tx), person, text)
}

func (c people) Names(ctx context.Context, people []uuid.UUID) ([]host.PersonName, error) {
	rows, err := c.queries(c.tx).PeopleNames(ctx, people)
	names := make([]host.PersonName, len(rows))
	for i, row := range rows {
		names[i] = host.PersonName{ID: row.ID, Name: row.Name}
	}
	return names, err
}

func (c actingCore) Item(ctx context.Context, key string, number int64) (host.Item, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return host.Item{}, nobody
	}
	row, err := c.queries(c.tx).ItemContext(ctx, queries.ItemContextParams{ProjectKey: key, ItemNumber: number, Actor: person})
	return host.Item{ID: row.ID, CreatedAt: row.CreatedAt.Time, Title: row.Title, Description: row.Description, Labels: row.Labels, Priority: row.Priority, StateID: row.StateID,
		ModuleID: row.ModuleID, CycleID: row.CycleID, State: row.State, StateGroup: row.StateGroup, StateIcon: row.StateIcon, Assignee: row.Assignee, DueDate: row.DueDate,
		Archived: row.Archived, Module: row.Module, Cycle: row.Cycle, ParentNumber: row.ParentNumber, ParentID: row.ParentID, CanEdit: row.CanEdit}, err
}

func (c actingCore) ItemNumber(ctx context.Context, key string, item uuid.UUID) (int64, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return 0, nobody
	}
	row, err := items.ItemDetails(ctx, c.db(c.tx), items.ItemDetailsParams{Key: key, ItemID: item, Actor: person})
	return row.Number, err
}

func (c actingCore) ReadableItems(ctx context.Context, items []uuid.UUID) ([]host.Found, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.queries(c.tx).ReadableItems(ctx, queries.ReadableItemsParams{ItemIds: items, Actor: person})
	found := make([]host.Found, len(rows))
	for i, row := range rows {
		found[i] = host.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number}
	}
	return found, err
}

func (c actingCore) ItemsByNumber(ctx context.Context, number int64) ([]host.Found, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.queries(c.tx).ItemsByNumber(ctx, queries.ItemsByNumberParams{ItemNumber: number, Actor: person})
	found := make([]host.Found, len(rows))
	for i, row := range rows {
		found[i] = host.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State, StateIcon: row.StateIcon}
	}
	return found, err
}

func (c actingCore) SimilarItems(ctx context.Context, search string, limit int32, recent bool) ([]host.Found, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.queries(c.tx).SimilarWorkItems(ctx, queries.SimilarWorkItemsParams{Actor: person, Search: search, MaxItems: limit, Recent: recent})
	found := make([]host.Found, len(rows))
	for i, row := range rows {
		found[i] = host.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State, StateIcon: row.StateIcon, CanEdit: row.CanEdit}
	}
	return found, err
}

func (c actingCore) WritableItem(ctx context.Context, key string, number int64) (uuid.UUID, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return uuid.Nil, nobody
	}
	return c.queries(c.tx).WritableItem(ctx, queries.WritableItemParams{ProjectKey: key, ItemNumber: number, Actor: person})
}

func (c actingCore) CanEdit(ctx context.Context, item uuid.UUID) (bool, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return false, nobody
	}
	can, err := c.queries(c.tx).ItemWritable(ctx, queries.ItemWritableParams{ItemID: item, Actor: person})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return can, err
}

func (c actingCore) ItemActivities(ctx context.Context, key string, item uuid.UUID) ([]int64, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	return c.s.Queries.ItemActivities(ctx, queries.ItemActivitiesParams{Actor: person, ProjectKey: key, ItemID: item})
}

func (c actingCore) WritableItems(ctx context.Context, search string, filter bool, limit int32) ([]host.ItemChoice, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.s.Queries.SearchWritableItems(ctx, queries.SearchWritableItemsParams{Actor: person, Search: search, Filter: filter, MaxItems: limit})
	found := make([]host.ItemChoice, len(rows))
	for i, row := range rows {
		found[i] = host.ItemChoice{ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State}
	}
	return found, err
}

func (c actingCore) SearchItems(ctx context.Context, search string) ([]host.Card, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.s.Queries.SearchItems(ctx, queries.SearchItemsParams{Actor: person, Search: search})
	found := make([]host.Card, len(rows))
	for i, row := range rows {
		found[i] = host.Card{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, Description: row.Description,
			State: row.State, StateGroup: row.StateGroup, StateIcon: row.StateIcon, Priority: row.Priority, Labels: row.Labels, CanEdit: row.CanEdit, Assignee: row.Assignee,
			DueDate: row.DueDate, Archived: row.Archived, Module: row.Module, Cycle: row.Cycle, ActivityField: row.ActivityField,
			ActivityAuthor: row.ActivityAuthor, ActivityAt: row.ActivityAt, ActivityExcerpt: row.ActivityExcerpt}
	}
	return found, err
}

func (c actingCore) Details(ctx context.Context, key string, item uuid.UUID) (host.Details, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return host.Details{}, nobody
	}
	var details host.Details
	scope := items.ListItemLinksParams{Key: key, ItemID: item, Actor: person}
	links, err := items.ListItemLinks(ctx, c.s.DB, items.ListItemLinksParams(scope))
	if err != nil {
		return details, err
	}
	relations, err := items.ListItemRelations(ctx, c.s.DB, items.ListItemRelationsParams{Key: key, ItemID: item, Actor: person})
	if err != nil {
		return details, err
	}
	attachments, err := items.ListAttachments(ctx, c.s.DB, items.ListAttachmentsParams(scope))
	if err != nil {
		return details, err
	}
	children, err := c.s.Queries.ChildItems(ctx, queries.ChildItemsParams{ProjectKey: key, ItemID: item, Actor: person})
	if err != nil {
		return details, err
	}
	history, err := c.s.Queries.RecentItemActivity(ctx, queries.RecentItemActivityParams{ProjectKey: key, ItemID: item, Actor: person})
	if err != nil {
		return details, err
	}
	for _, link := range links {
		title := link.Url
		if link.Title != nil {
			title = *link.Title
		}
		details.Links = append(details.Links, host.Link{URL: link.Url, Title: title})
	}
	for _, relation := range relations {
		details.Relations = append(details.Relations, host.Relation{Kind: relation.Kind, Outgoing: relation.Outgoing, OtherID: relation.OtherID,
			OtherKey: relation.OtherKey, Number: relation.Number, Title: relation.Title})
	}
	for _, attachment := range attachments {
		details.Files = append(details.Files, host.File{ID: attachment.ID, Name: attachment.FileName})
	}
	for _, child := range children {
		details.Children = append(details.Children, host.Child{ID: child.ID, Number: child.Number, Title: child.Title, State: child.State,
			StateGroup: child.StateGroup, StateIcon: child.StateIcon, Total: child.Total})
	}
	for _, entry := range history {
		details.Activity = append(details.Activity, host.Activity{Field: entry.Field, At: entry.At, Name: entry.Name, Comment: entry.Comment,
			ChangedState: entry.ChangedState, ChangedIcon: entry.ChangedIcon, Total: entry.Total})
	}
	return details, nil
}

func (c actingCore) BoardStates(ctx context.Context, key string) ([]host.State, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := board.BoardStates(ctx, c.db(c.tx), board.BoardStatesParams{Key: key, Actor: person})
	states := make([]host.State, len(rows))
	for i, row := range rows {
		states[i] = host.State{ID: row.ID, Name: row.Name, Group: row.StateGroup, Icon: row.Icon, Aliases: row.Aliases, CanEdit: row.CanEdit}
	}
	return states, err
}

func (c actingCore) Labels(ctx context.Context, key string) ([]host.Label, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := board.ProjectLabels(ctx, c.db(c.tx), board.ProjectLabelsParams{Key: key, Actor: person})
	labels := make([]host.Label, len(rows))
	for i, row := range rows {
		labels[i] = host.Label{ID: row.ID, Name: row.Name, DefaultKey: row.DefaultKey, Icon: row.Icon}
	}
	return labels, err
}

func (c actingCore) WritableProjects(ctx context.Context, key string) ([]host.Project, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.queries(c.tx).WritableProjects(ctx, queries.WritableProjectsParams{Actor: person, ProjectKey: key})
	projects := make([]host.Project, len(rows))
	for i, row := range rows {
		projects[i] = host.Project{Key: row.Key, Name: row.Name, StateID: row.StateID}
	}
	return projects, err
}

func (c actingCore) Choices(ctx context.Context, key, field, search string, limit int32) ([]host.Choice, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.queries(c.tx).CreateChoices(ctx, queries.CreateChoicesParams{ProjectKey: key, Actor: person, Field: field, Search: search, MaxOptions: limit})
	choices := make([]host.Choice, len(rows))
	for i, row := range rows {
		choices[i] = host.Choice{Field: row.Field, ID: row.ID, Name: row.Name}
	}
	return choices, err
}

func (c actingCore) Assignable(ctx context.Context, key string, assignee uuid.UUID) error {
	person, nobody := c.acting()
	if nobody != nil {
		return nobody
	}
	_, err := c.queries(c.tx).CreateAssignable(ctx, queries.CreateAssignableParams{ProjectKey: key, Actor: person, Assignee: assignee})
	return err
}

func (c actingCore) ListNames(ctx context.Context, candidates []string) ([]host.Name, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.s.Queries.ListFilterNames(ctx, queries.ListFilterNamesParams{Actor: person, Candidates: candidates})
	names := make([]host.Name, len(rows))
	for i, row := range rows {
		names[i] = host.Name{Kind: row.Kind, Name: row.Name}
	}
	return names, err
}

func (c actingCore) ListItems(ctx context.Context, query host.ListQuery) ([]host.ListItem, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.s.Queries.ListWorkItems(ctx, queries.ListWorkItemsParams{Actor: person, Status: query.Status,
		Module: query.Module, Cycle: query.Cycle, Hints: query.Hints, PageOffset: query.Offset})
	found := make([]host.ListItem, len(rows))
	for i, row := range rows {
		found[i] = host.ListItem{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, Status: row.Status,
			StateGroup: row.StateGroup, StateIcon: row.StateIcon, Module: row.Module, Cycle: row.Cycle, CanEdit: row.CanEdit}
	}
	return found, err
}

func (c hostCore) MarkChange(ctx context.Context, tx pgx.Tx) error {
	return c.queries(tx).MarkProviderSource(ctx, c.kind)
}

func (c actingCore) AddItem(ctx context.Context, item host.NewItem) (uuid.UUID, int64, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return uuid.Nil, 0, nobody
	}
	row, err := items.AddItem(ctx, c.db(c.tx), items.AddItemParams{Actor: person, Key: item.Key, StateID: item.State, Title: item.Title,
		ClassificationKey: item.Classification, Parent: item.Parent})
	return row.ID, row.Number, err
}

func (c actingCore) EditItem(ctx context.Context, key string, item uuid.UUID, edit host.ItemEdit) error {
	person, nobody := c.acting()
	if nobody != nil {
		return nobody
	}
	_, err := items.EditItem(ctx, c.db(c.tx), items.EditItemParams{Key: key, Actor: person, ItemID: item,
		Title: edit.Title, Description: edit.Description, Priority: edit.Priority, Assignee: edit.Assignee, DueDate: edit.Due})
	return err
}

func (c actingCore) BulkEdit(ctx context.Context, key string, item uuid.UUID, priority string, setAssignee bool, assignee pgtype.UUID, due *string) (int32, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return 0, nobody
	}
	return items.BulkEditItemProperties(ctx, c.db(c.tx), items.BulkEditItemPropertiesParams{Key: key, Actor: person,
		ItemIds: []uuid.UUID{item}, Priority: priority, SetAssignee: setAssignee, Assignee: assignee, DueDate: due})
}

func (c actingCore) PlanItem(ctx context.Context, key string, item uuid.UUID, module, cycle pgtype.UUID) error {
	person, nobody := c.acting()
	if nobody != nil {
		return nobody
	}
	_, err := items.PlanItem(ctx, c.db(c.tx), items.PlanItemParams{Key: key, Actor: person, ItemID: item, ModuleID: module, CycleID: cycle})
	return err
}

func (c actingCore) AddLabel(ctx context.Context, key string, item, label uuid.UUID) error {
	person, nobody := c.acting()
	if nobody != nil {
		return nobody
	}
	_, err := items.ToggleItemLabel(ctx, c.db(c.tx), items.ToggleItemLabelParams{Key: key, Actor: person, ItemID: item, LabelID: label, Selected: true})
	return err
}

func (c actingCore) MoveItem(ctx context.Context, key string, item, state uuid.UUID, anyway bool) (int32, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return 0, nobody
	}
	count, err := items.MoveItems(ctx, c.db(c.tx), items.MoveItemsParams{Key: key, Actor: person, ItemIds: []uuid.UUID{item}, StateID: state}, anyway)
	return count, blockedWork(err)
}

// blockedWork gives an item's *items.BlockedWork as the host's, and any other error as it is.
func blockedWork(err error) error {
	blocked, ok := errors.AsType[*items.BlockedWork](err)
	if !ok {
		return err
	}
	refused := &host.BlockedWork{Rule: blocked.Rule, Message: blocked.Error()}
	if len(blocked.Items) > 0 {
		for _, one := range blocked.Items[0].Blockers {
			refused.Blockers = append(refused.Blockers, host.Blocker{Key: one.Key, Title: one.Title})
		}
	}
	return refused
}

func (c actingCore) Comment(ctx context.Context, key string, item uuid.UUID, body string) (int64, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return 0, nobody
	}
	return items.CommentItem(ctx, c.db(c.tx), items.CommentItemParams{Actor: person, Key: key, ItemID: item, Body: body})
}

func (hostCore) ValidProjectKey(key string) bool { return items.ProjectKey.MatchString(key) }

func (hostCore) ValidDay(day *string) bool { return items.ValidDay(day) }

func (hostCore) ValidPriority(priority string) bool { return items.ValidPriority(priority) }

func (hostCore) WrongDates(err error) bool { return items.WrongDates(err) }

func (c actingCore) OwnChanges(ctx context.Context, key string, item uuid.UUID) ([]host.OwnChange, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := c.queries(c.tx).OwnItemActivity(ctx, queries.OwnItemActivityParams{ProjectKey: key, ItemID: item, Actor: person})
	changes := make([]host.OwnChange, len(rows))
	for i, row := range rows {
		changes[i] = host.OwnChange{ID: row.ID, Field: row.Field, OldValue: row.OldValue, NewValue: row.NewValue, OldLabel: row.OldLabel, NewLabel: row.NewLabel,
			IsCurrent: row.IsCurrent, At: row.At.Time, ChangedSince: row.ChangedSince}
	}
	return changes, err
}

func (c actingCore) OwnComment(ctx context.Context, key string, item uuid.UUID, comment int64) (string, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return "", nobody
	}
	return c.queries(c.tx).OwnCommentText(ctx, queries.OwnCommentTextParams{ID: comment, ItemID: item, Actor: person, ProjectKey: key})
}

func (c actingCore) EditOwnComment(ctx context.Context, key string, item uuid.UUID, comment int64, body string) error {
	person, nobody := c.acting()
	if nobody != nil {
		return nobody
	}
	if !items.ValidComment(body) {
		return pgx.ErrNoRows
	}
	if _, err := c.OwnComment(ctx, key, item, comment); err != nil {
		return err
	}
	return items.EditComment(ctx, c.db(c.tx), item, items.EditCommentParams{ID: comment, Body: body}, person)
}

func (c actingCore) DeleteUntouched(ctx context.Context, key string, number int64) (int64, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return 0, nobody
	}
	return c.queries(c.tx).DeleteUntouchedItem(ctx, queries.DeleteUntouchedItemParams{ProjectKey: key, ItemNumber: number, Actor: person})
}

// undoRefusals are the refusals of items.Undo as the host's.
var undoRefusals = map[error]error{items.ErrUndoneAlready: host.ErrUndoneAlready, items.ErrNotTheirs: host.ErrNotTheirs,
	items.ErrNotUndoable: host.ErrNotUndoable, items.ErrUndoTooLate: host.ErrUndoTooLate, items.ErrChangedSince: host.ErrChangedSince,
	items.ErrStatusGone: host.ErrStatusGone}

func (c actingCore) Undo(ctx context.Context, key string, item uuid.UUID, activity []int64, madeAfter time.Time) ([]host.OwnChange, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := items.Undo(ctx, c.tx, items.UndoParams{Key: key, Item: item, Actor: person, Activity: activity, MadeAfter: madeAfter})
	if refusal, ok := undoRefusals[err]; ok {
		return nil, refusal
	}
	if err != nil {
		return nil, blockedWork(err)
	}
	changes := make([]host.OwnChange, len(rows))
	for i, row := range rows {
		changes[i] = host.OwnChange{ID: row.ID, Field: row.Field, OldValue: row.OldValue, NewValue: row.NewValue, OldLabel: row.OldLabel, NewLabel: row.NewLabel,
			IsCurrent: row.IsCurrent, At: row.At.Time, ChangedSince: row.ChangedSince}
	}
	return changes, nil
}
