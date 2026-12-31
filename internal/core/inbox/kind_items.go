package inbox

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"kam/internal/core/inbox/queries"
	"kam/internal/core/notifications/decide"

	"github.com/google/uuid"
)

// ItemEntryDetail is what an entry about a change to work adds: the change, and the start of the run of changes it
// ends.
type ItemEntryDetail struct {
	ActivityID  int64     `json:"activityId"`
	ItemID      uuid.UUID `json:"itemId"`
	ProjectKey  string    `json:"projectKey"`
	ProjectName string    `json:"projectName"`
	Number      int64     `json:"number"`
	Title       string    `json:"title"`
	Field       string    `json:"field"`
	CommentID   int64     `json:"commentId"`
	ActorID     uuid.UUID `json:"actorId"`
	ActorName   string    `json:"actorName"`
	ChangedAt   time.Time `json:"changedAt" doc:"When the change was made; the entry's at is when it came into the inbox."`
	OldValue    string    `json:"oldValue"`
	NewValue    string    `json:"newValue"`
	Mentioned   bool      `json:"mentioned"`
	Reply       bool      `json:"reply"`
	OldColor    string    `json:"oldColor"`
	NewColor    string    `json:"newColor"`
	OldIcon     string    `json:"oldIcon"`
	NewIcon     string    `json:"newIcon"`
	Reaction    string    `json:"reaction"`
	RunOldValue string    `json:"runOldValue" doc:"The old value of the first unread change of the run this one ends."`
	RunOldColor string    `json:"runOldColor"`
	RunOldIcon  string    `json:"runOldIcon"`
}

// itemKind is the inbox's own kind: changes to work that the person follows.
type itemKind struct{}

func (itemKind) Name() string  { return "item" }
func (itemKind) Right() string { return "project.read" }
func (itemKind) Detail() any   { return ItemEntryDetail{} }

func (itemKind) Show(ctx context.Context, db DB, person uuid.UUID, ids []int64) (map[int64]Shown, error) {
	rows, err := queries.New(db).ItemEntries(ctx, queries.ItemEntriesParams{Actor: person, Ids: ids, Alerts: []int64{}})
	if err != nil {
		return nil, err
	}
	details := itemDetails(rows, person)
	shown := make(map[int64]Shown, len(rows))
	for i, row := range rows {
		one := details[i]
		shown[row.EntryID] = Shown{Title: one.ProjectKey + "-" + fmt.Sprint(one.Number) + " " + one.Title, Text: ChangeText(one),
			Link: itemLink(one), Project: one.ProjectKey, Group: one.ItemID.String(), Detail: one}
	}
	return shown, nil
}

func (itemKind) Unread(ctx context.Context, db DB, person uuid.UUID) (int64, error) {
	return queries.New(db).UnreadItemEntries(ctx, person)
}

func (itemKind) Marked(ctx context.Context, db DB, person uuid.UUID, ids []int64, seen bool) error {
	return queries.New(db).MarkItemEntries(ctx, queries.MarkItemEntriesParams{Actor: person, Ids: ids, Seen: seen})
}

// ItemAlerts are the person's unread entries about these changes, for an alert in their browser; db is the transaction
// that claims them.
func ItemAlerts(ctx context.Context, db DB, person uuid.UUID, activities []int64) ([]ItemEntryDetail, error) {
	rows, err := queries.New(db).ItemEntries(ctx, queries.ItemEntriesParams{Actor: person, Ids: []int64{}, Alerts: activities})
	return itemDetails(rows, person), err
}

// itemDetails gives each entry the old value of the run of changes it ends: the unread changes of one field that one
// line tells of, from the old value of the first to the new value of the last. An entry read, or alone, starts its own.
func itemDetails(rows []queries.ItemEntriesRow, recipient uuid.UUID) []ItemEntryDetail {
	details := make([]ItemEntryDetail, len(rows))
	var unread []int
	for i, r := range rows {
		details[i] = ItemEntryDetail{ActivityID: r.ActivityID, ItemID: r.ItemID, ProjectKey: r.ProjectKey, ProjectName: r.ProjectName,
			Number: r.Number, Title: r.Title, Field: r.Field, CommentID: r.CommentID, ActorID: r.ActorID, ActorName: r.ActorName,
			ChangedAt: r.ChangedAt.Time, OldValue: r.OldValue, NewValue: r.NewValue, Mentioned: r.Mentioned, Reply: r.Reply,
			OldColor: r.OldColor, NewColor: r.NewColor, OldIcon: r.OldIcon, NewIcon: r.NewIcon, Reaction: r.Reaction,
			RunOldValue: r.OldValue, RunOldColor: r.OldColor, RunOldIcon: r.OldIcon}
		if !r.Seen {
			unread = append(unread, i)
		}
	}
	slices.SortFunc(unread, func(a, b int) int { return cmp.Compare(rows[a].ActivityID, rows[b].ActivityID) })
	changes := make([]decide.Change, len(unread))
	for j, i := range unread {
		r := rows[i]
		changes[j] = decide.Change{ID: r.ActivityID, Item: r.ItemID, Field: r.Field, Old: r.OldValue, New: r.NewValue}
		if r.Mentioned {
			changes[j].Mentions = []uuid.UUID{recipient}
		}
	}
	for j, start := range decide.Runs(changes, recipient) {
		first := details[unread[start]]
		details[unread[j]].RunOldValue, details[unread[j]].RunOldColor, details[unread[j]].RunOldIcon = first.OldValue, first.OldColor, first.OldIcon
	}
	return details
}

// itemLink opens the item, at the comment for a comment or a reaction to one.
func itemLink(d ItemEntryDetail) string {
	key := fmt.Sprintf("%s-%d", d.ProjectKey, d.Number)
	link := "/projects/" + url.PathEscape(d.ProjectKey) + "?item=" + url.QueryEscape(key)
	if d.Field == "comment" || d.Field == "reaction" {
		link += fmt.Sprintf("&tab=comments#comment-%d", d.CommentID)
	}
	return link
}

// ChangeText tells the change in one line: who did what.
func ChangeText(d ItemEntryDetail) string {
	var b strings.Builder
	b.WriteString(oneLine(d.ActorName) + " ")
	switch {
	case d.Reaction != "":
		fmt.Fprintf(&b, "reacted %s to your comment", d.Reaction)
	case d.Field == "comment":
		kind := "commented"
		if d.Reply {
			kind = "replied"
		}
		fmt.Fprintf(&b, "%s: %s", kind, oneLine(d.NewValue))
	case d.OldValue != "":
		fmt.Fprintf(&b, "changed %s from %s to %s", d.Field, oneLine(d.OldValue), oneLine(d.NewValue))
	default:
		fmt.Fprintf(&b, "set %s to %s", d.Field, oneLine(d.NewValue))
	}
	if d.Mentioned {
		b.WriteString(" (mentions them)")
	}
	return b.String()
}

// oneLine keeps text on one line.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
