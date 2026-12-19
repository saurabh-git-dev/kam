package slack

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/icon"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	// NotificationAttempts is how often a notification or a thread post is tried.
	NotificationAttempts = 5

	slackNotificationChanges = 5
	// A message older than this is not edited any more; the next change starts a new one.
	slackMessageAge = 7 * 24 * time.Hour
	// How many changes a message remembers, to show them again when it is edited.
	slackMessageMemory = 50
)

// SendNotifications delivers a single work item batch, and reports whether there was anything to do.
func (h Hub) SendNotifications(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	leased, err := h.core.LeaseNotifications(ctx)
	if err != nil || len(leased) == 0 {
		return false, err
	}
	person := leased[0].Person
	ids := make([]int64, 0, len(leased))
	var attempts int32
	for _, row := range leased {
		ids = append(ids, row.Activity)
		attempts = max(attempts, row.Attempts)
	}
	err = h.deliverSlackNotifications(ctx, person, ids)
	if kit.RateLimited(err) {
		// Slack asked to slow down: this item waits a little, and nothing more is sent this round.
		return false, h.core.NotificationsLater(ctx, person, ids)
	}
	if err != nil && attempts < NotificationAttempts && !kit.RecipientGone(err) {
		// The lease has already set the next attempt.
		return true, err
	}
	return true, errors.Join(err, h.core.FinishNotifications(ctx, person, ids))
}

// deliverSlackNotifications tells someone of changes to one item. Each item has one message in their direct messages:
// later changes edit it, and mentions and new comments also get a short reply in its thread, so Slack still notifies.
// A message that is gone, can no longer be edited or is older than a week is followed by a new one.
func (h Hub) deliverSlackNotifications(ctx context.Context, person uuid.UUID, ids []int64) error {
	// Access, the seen check and the recipient's setting are checked now, not when the change was made.
	member, err := h.store.SlackRecipient(ctx, person)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	details := func(ids []int64, pending bool) ([]chat.Change, error) {
		return h.core.Notification(ctx, person, ids, pending)
	}
	changes, err := details(ids, true)
	if err != nil || len(changes) == 0 {
		return err
	}
	connection, err := h.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return err
	}
	raw, err := h.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		return err
	}
	token, item := string(raw), changes[0]
	sent := make([]int64, len(changes))
	for i, c := range changes {
		sent[i] = c.ActivityID
	}
	save := func(channel, ts string, shown []int64) {
		// The message is in Slack now. Failing here would only post it again.
		if err := h.store.SaveSlackItemMessage(ctx, queries.SaveSlackItemMessageParams{PersonID: person, ItemID: item.ItemID,
			SlackUserID: member, Channel: channel, Ts: ts, ActivityIds: shown}); err != nil {
			log.Printf("Could not remember a Slack message: %v", err)
		}
	}
	prior, err := h.store.SlackItemMessage(ctx, queries.SlackItemMessageParams{PersonID: person, ItemID: item.ItemID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil && prior.SlackUserID == member && prior.PostedAt.Valid && time.Since(prior.PostedAt.Time) < slackMessageAge {
		shown := slices.DeleteFunc(slices.Clone(prior.ActivityIds), func(id int64) bool { return slices.Contains(sent, id) })
		shown = append(shown, sent...)
		shown = shown[max(0, len(shown)-slackMessageMemory):]
		all, err := details(shown, false)
		if err != nil {
			return err
		}
		_, _, err = h.sendItemMessage(ctx, token, "", &prior, all)
		if err == nil {
			save(prior.Channel, prior.Ts, shown)
			return h.replyInThread(ctx, token, prior.Channel, prior.Ts, changes)
		}
		if kit.RateLimited(err) {
			return err
		}
		log.Printf("Could not edit a Slack message, posting a new one: %v", err)
	}
	channel, ts, err := h.sendItemMessage(ctx, token, member, nil, changes)
	if err == nil && ts != "" {
		save(channel, ts, sent)
	}
	return err
}

// sendItemMessage posts the message of an item to a member's direct messages, or edits the one it posted before.
func (h Hub) sendItemMessage(ctx context.Context, token, member string, edit *queries.SlackItemMessageRow,
	changes []chat.Change) (channel, ts string, err error) {
	send := func(table bool) error {
		text, blocks := h.slackItemNotification(changes, table)
		message := support.H{"text": text, "blocks": blocks, "unfurl_links": false, "unfurl_media": false}
		if edit != nil {
			message["channel"], message["ts"] = edit.Channel, edit.Ts
			return kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.update", message, nil)
		}
		var err error
		channel, ts, err = kit.PostDM(ctx, kit.Client, token, member, message)
		return err
	}
	err = send(true)
	var refused kit.APIError
	if errors.As(err, &refused) && strings.HasPrefix(string(refused), "invalid_blocks") {
		// Slack did not take the table. The same message with a list is better than none.
		err = send(false)
	}
	return channel, ts, err
}

// replyInThread tells of mentions and new comments under the item's message, because an edit makes no sound.
func (h Hub) replyInThread(ctx context.Context, token, channel, ts string, changes []chat.Change) error {
	var lines []string
	for _, c := range changes {
		if c.Field != "comment" && !c.Mentioned {
			continue
		}
		line := slackNotificationText(c)
		if c.Comment != "" {
			line += ": " + support.Cut(strings.Join(strings.Fields(c.Comment), " "), 300)
		}
		lines = append(lines, slackEscape(line))
	}
	if len(lines) == 0 {
		return nil
	}
	return kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.postMessage",
		support.H{"channel": channel, "thread_ts": ts, "text": strings.Join(lines, "\n"), "unfurl_links": false, "unfurl_media": false}, nil)
}

func (h Hub) slackItemNotification(changes []chat.Change, table bool) (string, []support.H) {
	item := changes[len(changes)-1]
	key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
	blocks := slackItemSummary{Key: key, Title: item.Title, State: item.State, StateGroup: item.StateGroup, StateIcon: item.StateIcon, Priority: item.Priority,
		Labels: item.Labels, Module: item.Module, Cycle: item.Cycle, Assignee: item.Assignee, Due: item.DueDate}.blocks()
	if earlier := len(changes) - slackNotificationChanges; earlier > 0 {
		blocks = append(blocks, kit.Note(fmt.Sprintf("%d earlier changes", earlier)))
		changes = changes[earlier:]
	}
	for _, change := range changes {
		blocks = append(blocks, slackActivityBlocks("", change.ActorName, slackNotificationText(change), change.At, change.Comment, &table)...)
	}
	if strings.HasPrefix(h.interactionURL(), "https://") {
		buttons := []support.H{Button("pilot_details", key, "Details")}
		if item.CanEdit {
			buttons = append(buttons, Button("pilot_comment", key, "Comment"), Button("pilot_update", key, "Edit"))
		}
		blocks = append(blocks, support.H{"type": "actions", "elements": buttons})
	}
	return slackEscape(slackNotificationText(item) + " · " + key + " · " + support.Cut(kit.Title(item.Title), 150)), append(blocks, h.slackOpenLink(item.ProjectKey, item.ItemID))
}

func slackNotificationText(change chat.Change) string {
	if change.Mentioned {
		if change.Field == "comment" {
			return support.Cut(change.ActorName, 100) + " mentioned you"
		}
		return support.Cut(change.ActorName, 100) + " mentioned you in the description"
	}
	switch change.Field {
	case "merge":
		return "Merged, but other work still blocks this item"
	case "due soon":
		return "Reminder: this is due " + Day(change.DueDate)
	case "overdue":
		return "Reminder: this was due " + Day(change.DueDate) + " and is not done yet"
	case "priority":
		if change.PriorPriority != "" && change.NextPriority != "" {
			return support.Cut(change.ActorName, 100) + " changed priority from " + change.PriorPriority + " to " + change.NextPriority
		}
	case "assignees":
		return support.Cut(change.ActorName, 100) + " changed the assignees"
	case "snooze":
		return support.Cut(change.ActorName, 100) + " changed the snooze setting"
	case "assignee", "also assigned":
		return support.Cut(change.ActorName, 100) + " assigned this to you"
	case "created":
		return support.Cut(change.ActorName, 100) + " created this and assigned it to you"
	}
	return slackActivityText(change.Field, change.ActorName, icon.Prefixed(change.ChangedIcon, change.ChangedState))
}
