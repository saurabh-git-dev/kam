package chat

import (
	"context"
	"errors"

	"kam/internal/contracts/chat"
	"kam/internal/core/board"
	"kam/internal/core/chat/queries"
	"kam/internal/core/items"
	"kam/internal/core/pilot"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// What a chat provider's cards, forms and bot replies ask of core about people and work items. The rights of the person are
// checked in SQL. A tx is the provider's.

func (c chatCore) db(tx pgx.Tx) queries.DBTX {
	if tx == nil {
		return c.s.DB
	}
	return tx
}

func (c chatCore) queries(tx pgx.Tx) *queries.Queries {
	if tx == nil {
		return c.s.Queries
	}
	return c.s.Queries.WithTx(tx)
}

func (c chatCore) StoresFiles() bool { return c.s.Attachments != nil }

func (c chatCore) Sender(ctx context.Context, tx pgx.Tx, person uuid.UUID) (chat.Sender, error) {
	actor, err := c.queries(tx).ChatSender(ctx, person)
	return chat.Sender{ID: actor.ID, MayAsk: actor.MayAsk}, err
}

func (c chatCore) ActivePeople(ctx context.Context, tx pgx.Tx, people []uuid.UUID) ([]chat.PersonName, error) {
	rows, err := c.queries(tx).ChatActivePeople(ctx, people)
	names := make([]chat.PersonName, len(rows))
	for i, row := range rows {
		names[i] = chat.PersonName{ID: row.ID, Name: row.Name}
	}
	return names, err
}

func (c chatCore) Mentions(ctx context.Context, tx pgx.Tx, key string, people []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := c.queries(tx).ChatMentionable(ctx, queries.ChatMentionableParams{ProjectKey: key, Ids: people})
	mentions := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		mentions[row.ID] = items.Mention(row.Name, row.ID)
	}
	return mentions, err
}

func (c chatCore) Refer(ctx context.Context, tx pgx.Tx, person uuid.UUID, text string) (string, error) {
	return items.Refer(ctx, c.db(tx), person, text)
}

func (c chatCore) Names(ctx context.Context, people []uuid.UUID) ([]chat.PersonName, error) {
	rows, err := c.s.Queries.ChatPeopleNames(ctx, people)
	names := make([]chat.PersonName, len(rows))
	for i, row := range rows {
		names[i] = chat.PersonName{ID: row.ID, Name: row.Name}
	}
	return names, err
}

func (c chatCore) Item(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (chat.Item, error) {
	row, err := c.queries(tx).ItemContext(ctx, queries.ItemContextParams{ProjectKey: key, ItemNumber: number, Actor: person})
	return chat.Item{ID: row.ID, CreatedAt: row.CreatedAt.Time, Title: row.Title, Description: row.Description, Labels: row.Labels, Priority: row.Priority, StateID: row.StateID,
		ModuleID: row.ModuleID, CycleID: row.CycleID, State: row.State, StateGroup: row.StateGroup, StateIcon: row.StateIcon, Assignee: row.Assignee, DueDate: row.DueDate,
		Archived: row.Archived, Module: row.Module, Cycle: row.Cycle, ParentNumber: row.ParentNumber, ParentID: row.ParentID, CanEdit: row.CanEdit}, err
}

func (c chatCore) ItemNumber(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID) (int64, error) {
	row, err := items.ItemDetails(ctx, c.db(tx), items.ItemDetailsParams{Key: key, ItemID: item, Actor: person})
	return row.Number, err
}

func (c chatCore) ReadableItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, items []uuid.UUID) ([]chat.Found, error) {
	rows, err := c.queries(tx).ChatReadableItems(ctx, queries.ChatReadableItemsParams{ItemIds: items, Actor: person})
	found := make([]chat.Found, len(rows))
	for i, row := range rows {
		found[i] = chat.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number}
	}
	return found, err
}

func (c chatCore) ItemsByNumber(ctx context.Context, tx pgx.Tx, person uuid.UUID, number int64) ([]chat.Found, error) {
	rows, err := c.queries(tx).ItemsByNumber(ctx, queries.ItemsByNumberParams{ItemNumber: number, Actor: person})
	found := make([]chat.Found, len(rows))
	for i, row := range rows {
		found[i] = chat.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State, StateIcon: row.StateIcon}
	}
	return found, err
}

func (c chatCore) SimilarItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, search string, limit int32, recent bool) ([]chat.Found, error) {
	rows, err := c.queries(tx).SimilarWorkItems(ctx, queries.SimilarWorkItemsParams{Actor: person, Search: search, MaxItems: limit, Recent: recent})
	found := make([]chat.Found, len(rows))
	for i, row := range rows {
		found[i] = chat.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State, StateIcon: row.StateIcon, CanEdit: row.CanEdit}
	}
	return found, err
}

func (c chatCore) WritableItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (uuid.UUID, error) {
	return c.queries(tx).WritableItem(ctx, queries.WritableItemParams{ProjectKey: key, ItemNumber: number, Actor: person})
}

func (c chatCore) CanEdit(ctx context.Context, tx pgx.Tx, person, item uuid.UUID) (bool, error) {
	can, err := c.queries(tx).ChatItemWritable(ctx, queries.ChatItemWritableParams{ItemID: item, Actor: person})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return can, err
}

func (c chatCore) ItemAccess(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (chat.ItemAccess, error) {
	row, err := c.s.Queries.ChatItemAccess(ctx, queries.ChatItemAccessParams{Actor: person, ProjectKey: key, ItemID: item})
	return chat.ItemAccess{Read: row.CanRead, Edit: row.CanEdit, Active: row.Active}, err
}

func (c chatCore) ItemActivities(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]int64, error) {
	return c.s.Queries.ChatItemActivities(ctx, queries.ChatItemActivitiesParams{Actor: person, ProjectKey: key, ItemID: item})
}

func (c chatCore) IsComment(ctx context.Context, item uuid.UUID, activity int64) (bool, error) {
	return c.s.Queries.ChatItemComment(ctx, queries.ChatItemCommentParams{ItemID: item, ActivityID: activity})
}

func (c chatCore) WritableItems(ctx context.Context, person uuid.UUID, search string, filter bool, limit int32) ([]chat.ItemChoice, error) {
	rows, err := c.s.Queries.SearchWritableItems(ctx, queries.SearchWritableItemsParams{Actor: person, Search: search, Filter: filter, MaxItems: limit})
	found := make([]chat.ItemChoice, len(rows))
	for i, row := range rows {
		found[i] = chat.ItemChoice{ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State}
	}
	return found, err
}

func (c chatCore) SearchItems(ctx context.Context, person uuid.UUID, search string) ([]chat.Card, error) {
	rows, err := c.s.Queries.SearchChatWorkItems(ctx, queries.SearchChatWorkItemsParams{Actor: person, Search: search})
	found := make([]chat.Card, len(rows))
	for i, row := range rows {
		found[i] = chat.Card{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, Description: row.Description,
			State: row.State, StateGroup: row.StateGroup, StateIcon: row.StateIcon, Priority: row.Priority, Labels: row.Labels, CanEdit: row.CanEdit, Assignee: row.Assignee,
			DueDate: row.DueDate, Archived: row.Archived, Module: row.Module, Cycle: row.Cycle, ActivityField: row.ActivityField,
			ActivityAuthor: row.ActivityAuthor, ActivityAt: row.ActivityAt, ActivityExcerpt: row.ActivityExcerpt}
	}
	return found, err
}

func (c chatCore) Details(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (chat.Details, error) {
	var details chat.Details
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
		details.Links = append(details.Links, chat.Link{URL: link.Url, Title: title})
	}
	for _, relation := range relations {
		details.Relations = append(details.Relations, chat.Relation{Kind: relation.Kind, Outgoing: relation.Outgoing, OtherID: relation.OtherID,
			OtherKey: relation.OtherKey, Number: relation.Number, Title: relation.Title})
	}
	for _, attachment := range attachments {
		details.Files = append(details.Files, chat.File{ID: attachment.ID, Name: attachment.FileName})
	}
	for _, child := range children {
		details.Children = append(details.Children, chat.Child{ID: child.ID, Number: child.Number, Title: child.Title, State: child.State,
			StateGroup: child.StateGroup, StateIcon: child.StateIcon, Total: child.Total})
	}
	for _, entry := range history {
		details.Activity = append(details.Activity, chat.Activity{Field: entry.Field, At: entry.At, Name: entry.Name, Comment: entry.Comment,
			ChangedState: entry.ChangedState, ChangedIcon: entry.ChangedIcon, Total: entry.Total})
	}
	return details, nil
}

func (c chatCore) BoardStates(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]chat.State, error) {
	rows, err := board.BoardStates(ctx, c.db(tx), board.BoardStatesParams{Key: key, Actor: person})
	states := make([]chat.State, len(rows))
	for i, row := range rows {
		states[i] = chat.State{ID: row.ID, Name: row.Name, Group: row.StateGroup, Icon: row.Icon, Aliases: row.Aliases, CanEdit: row.CanEdit}
	}
	return states, err
}

func (c chatCore) Labels(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]chat.Label, error) {
	rows, err := board.ProjectLabels(ctx, c.db(tx), board.ProjectLabelsParams{Key: key, Actor: person})
	labels := make([]chat.Label, len(rows))
	for i, row := range rows {
		labels[i] = chat.Label{ID: row.ID, Name: row.Name, DefaultKey: row.DefaultKey, Icon: row.Icon}
	}
	return labels, err
}

func (c chatCore) WritableProjects(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]chat.Project, error) {
	rows, err := c.queries(tx).WritableProjects(ctx, queries.WritableProjectsParams{Actor: person, ProjectKey: key})
	projects := make([]chat.Project, len(rows))
	for i, row := range rows {
		projects[i] = chat.Project{Key: row.Key, Name: row.Name, StateID: row.StateID}
	}
	return projects, err
}

func (c chatCore) Choices(ctx context.Context, tx pgx.Tx, person uuid.UUID, key, field, search string, limit int32) ([]chat.Choice, error) {
	rows, err := c.queries(tx).CreateChoices(ctx, queries.CreateChoicesParams{ProjectKey: key, Actor: person, Field: field, Search: search, MaxOptions: limit})
	choices := make([]chat.Choice, len(rows))
	for i, row := range rows {
		choices[i] = chat.Choice{Field: row.Field, ID: row.ID, Name: row.Name}
	}
	return choices, err
}

func (c chatCore) Assignable(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, assignee uuid.UUID) error {
	_, err := c.queries(tx).CreateAssignable(ctx, queries.CreateAssignableParams{ProjectKey: key, Actor: person, Assignee: assignee})
	return err
}

func (c chatCore) ListNames(ctx context.Context, person uuid.UUID, candidates []string) ([]chat.Name, error) {
	rows, err := c.s.Queries.ListFilterNames(ctx, queries.ListFilterNamesParams{Actor: person, Candidates: candidates})
	names := make([]chat.Name, len(rows))
	for i, row := range rows {
		names[i] = chat.Name{Kind: row.Kind, Name: row.Name}
	}
	return names, err
}

func (c chatCore) ListItems(ctx context.Context, person uuid.UUID, query chat.ListQuery) ([]chat.ListItem, error) {
	rows, err := c.s.Queries.ListWorkItems(ctx, queries.ListWorkItemsParams{Actor: person, Status: query.Status,
		Module: query.Module, Cycle: query.Cycle, Hints: query.Hints, PageOffset: query.Offset})
	found := make([]chat.ListItem, len(rows))
	for i, row := range rows {
		found[i] = chat.ListItem{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, Status: row.Status,
			StateGroup: row.StateGroup, StateIcon: row.StateIcon, Module: row.Module, Cycle: row.Cycle, CanEdit: row.CanEdit}
	}
	return found, err
}

func (c chatCore) MarkChange(ctx context.Context, tx pgx.Tx) error {
	return c.queries(tx).MarkChatSource(ctx, c.kind)
}

func (c chatCore) AddItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, item chat.NewItem) (uuid.UUID, int64, error) {
	row, err := items.AddItem(ctx, c.db(tx), items.AddItemParams{Actor: person, Key: item.Key, StateID: item.State, Title: item.Title,
		ClassificationKey: item.Classification, Parent: item.Parent})
	return row.ID, row.Number, err
}

func (c chatCore) EditItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, edit chat.ItemEdit) error {
	_, err := items.EditItem(ctx, c.db(tx), items.EditItemParams{Key: key, Actor: person, ItemID: item,
		Title: edit.Title, Description: edit.Description, Priority: edit.Priority, Assignee: edit.Assignee, DueDate: edit.Due})
	return err
}

func (c chatCore) BulkEdit(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, priority string, setAssignee bool, assignee pgtype.UUID, due *string) (int32, error) {
	return items.BulkEditItemProperties(ctx, c.db(tx), items.BulkEditItemPropertiesParams{Key: key, Actor: person,
		ItemIds: []uuid.UUID{item}, Priority: priority, SetAssignee: setAssignee, Assignee: assignee, DueDate: due})
}

func (c chatCore) PlanItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, module, cycle pgtype.UUID) error {
	_, err := items.PlanItem(ctx, c.db(tx), items.PlanItemParams{Key: key, Actor: person, ItemID: item, ModuleID: module, CycleID: cycle})
	return err
}

func (c chatCore) AddLabel(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, label uuid.UUID) error {
	_, err := items.ToggleItemLabel(ctx, c.db(tx), items.ToggleItemLabelParams{Key: key, Actor: person, ItemID: item, LabelID: label, Selected: true})
	return err
}

func (c chatCore) RemoveLabel(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, label uuid.UUID) error {
	_, err := items.ToggleItemLabel(ctx, c.db(tx), items.ToggleItemLabelParams{Key: key, Actor: person, ItemID: item, LabelID: label, Selected: false})
	return err
}

func (c chatCore) SetAssignee(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, assignee uuid.UUID, assigned bool) error {
	_, err := items.ToggleItemAssignee(ctx, c.db(tx), items.ToggleItemAssigneeParams{Key: key, Actor: person, ItemID: item, PersonID: assignee, Selected: assigned})
	return err
}

func (c chatCore) MoveItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, state uuid.UUID, anyway bool) (int32, error) {
	count, err := items.MoveItems(ctx, c.db(tx), items.MoveItemsParams{Key: key, Actor: person, ItemIds: []uuid.UUID{item}, StateID: state}, anyway)
	if blocked, ok := errors.AsType[*items.BlockedWork](err); ok {
		refused := &chat.BlockedWork{Rule: blocked.Rule, Message: blocked.Error()}
		if len(blocked.Items) > 0 {
			for _, one := range blocked.Items[0].Blockers {
				refused.Blockers = append(refused.Blockers, chat.Blocker{Key: one.Key, Title: one.Title})
			}
		}
		return count, refused
	}
	return count, err
}

func (c chatCore) Comment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, body string) (int64, error) {
	return items.CommentItem(ctx, c.db(tx), items.CommentItemParams{Actor: person, Key: key, ItemID: item, Body: body})
}

func (chatCore) ValidProjectKey(key string) bool { return items.ProjectKey.MatchString(key) }

func (chatCore) ValidDay(day *string) bool { return items.ValidDay(day) }

func (chatCore) ValidPriority(priority string) bool { return items.ValidPriority(priority) }

func (chatCore) WrongDates(err error) bool { return items.WrongDates(err) }

func (c chatCore) OwnChanges(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, ids []int64) ([]chat.OwnChange, error) {
	rows, err := c.queries(tx).OwnItemActivity(ctx, queries.OwnItemActivityParams{ProjectKey: key, ItemID: item, Actor: person, Ids: ids})
	changes := make([]chat.OwnChange, len(rows))
	for i, row := range rows {
		changes[i] = chat.OwnChange{ID: row.ID, Field: row.Field, OldValue: row.OldValue, NewValue: row.NewValue, OldLabel: row.OldLabel, NewLabel: row.NewLabel,
			IsCurrent: row.IsCurrent, At: row.At.Time, ChangedSince: row.ChangedSince}
	}
	return changes, err
}

func (c chatCore) OwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64) (string, error) {
	return c.queries(tx).OwnCommentText(ctx, queries.OwnCommentTextParams{ID: comment, ItemID: item, Actor: person, ProjectKey: key})
}

func (c chatCore) EditOwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64, body string) error {
	if !items.ValidComment(body) {
		return pgx.ErrNoRows
	}
	if _, err := c.OwnComment(ctx, tx, person, key, item, comment); err != nil {
		return err
	}
	return items.EditComment(ctx, c.db(tx), item, items.EditCommentParams{ID: comment, Body: body}, person)
}

func (c chatCore) DeleteOwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64) error {
	_, err := pilot.DeleteOwnComment(ctx, c.db(tx), pilot.DeleteOwnCommentParams{ID: comment, ProjectKey: key, ItemID: item, Actor: person})
	return err
}

func (c chatCore) DeleteUntouched(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (int64, error) {
	return c.queries(tx).DeleteUntouchedItem(ctx, queries.DeleteUntouchedItemParams{ProjectKey: key, ItemNumber: number, Actor: person})
}

func (c chatCore) CancelUndone(ctx context.Context, tx pgx.Tx, undone, reverted []int64) error {
	return pilot.CancelUndoneMessages(ctx, c.db(tx), pilot.CancelUndoneMessagesParams{Undone: undone, Reverted: reverted})
}
