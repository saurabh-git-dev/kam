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

	"kam/internal/contracts/icon"
	"kam/internal/contracts/notify"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	NotificationAttempts = 5

	slackNotificationChanges = 5
	// A message older than this is not edited any more; the next change starts a new one.
	slackMessageAge = 7 * 24 * time.Hour
	// How many changes a message remembers, to show them again when it is edited.
	slackMessageMemory = 50
)

// Channel is Slack as a notification channel: a direct message per item, sent right away after changes settle for a
// while, to people who linked their Slack account and want its messages.
var Channel = notify.Channel{Name: "Slack", NeedsAccount: true,
	Timing:   notify.Timing{Gather: 30 * time.Second, Bundle: notify.Item, Digests: []string{notify.EveryDay, notify.EveryWeek}},
	Defaults: []notify.Rule{{Events: []string{"assignment", "comment", "mention unwatched", "mention watched", "reminder", "state", "unblocked", "reply"}}},
	Ready:    connected,
	Send: func(p *provider.Plug) func(context.Context, notify.Batch) notify.Outcome {
		return Bind(p).SendNotifications
	},
}

// SendNotifications sends one batch of core's: the changes of one item. Retries are Slack's to decide.
func (h Hub) SendNotifications(ctx context.Context, batch notify.Batch) notify.Outcome {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	deliver := h.deliverSlackNotifications
	if batch.Bundled {
		deliver = h.deliverBundle
	}
	err := deliver(ctx, batch.Person, batch.Notices)
	switch {
	case err == nil:
		return notify.Sent()
	case kit.RateLimited(err):
		// Slack asked to slow down: this item waits a little, and nothing more is sent this round.
		return notify.Later(30*time.Second, nil)
	case kit.RecipientGone(err):
		log.Printf("Slack notification not sent: %v", err)
		return notify.Failed(nil)
	}
	h.plug.Note(ctx, "Sending a message", err)
	if batch.Attempts < NotificationAttempts {
		return notify.Later(0, err)
	}
	return notify.Failed(err)
}

// deliverSlackNotifications tells someone of changes to one item. Each item has one message in their direct messages:
// later changes edit it, and mentions and new comments also get a short reply in its thread, so Slack still notifies.
// A message that is gone, can no longer be edited or is older than a week is followed by a new one.
func (h Hub) deliverSlackNotifications(ctx context.Context, person uuid.UUID, changes []notify.Notice) error {
	// Access, the seen check and the recipient's setting are checked now, not when the change was made.
	member, err := h.store.SlackRecipient(ctx, person)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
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
		all, err := provider.CoreOf[notify.Core](h.plug).Notices(ctx, person, shown)
		if err != nil {
			return err
		}
		_, _, err = h.sendItemMessage(ctx, token, "", &prior, all)
		if err == nil {
			save(prior.Channel, prior.Ts, shown)
			return h.replyInThread(ctx, token, member, prior.Channel, prior.Ts, changes)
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

func (h Hub) sendItemMessage(ctx context.Context, token, member string, edit *queries.SlackItemMessageRow,
	changes []notify.Notice) (channel, ts string, err error) {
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

// replyInThread tells of mentions, new comments and reactions to the person's comments under the item's message,
// because an edit makes no sound. The reply names the person: Slack is silent about replies in a thread that someone
// does not follow, and nobody follows the thread of a message from the app until they are named in it.
func (h Hub) replyInThread(ctx context.Context, token, member, channel, ts string, changes []notify.Notice) error {
	var lines []string
	for _, c := range changes {
		if c.Field != "comment" && c.Field != "reaction" && !c.Mentioned {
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
		support.H{"channel": channel, "thread_ts": ts, "text": "<@" + member + "> " + strings.Join(lines, "\n"), "unfurl_links": false, "unfurl_media": false}, nil)
}

func (h Hub) slackItemNotification(changes []notify.Notice, table bool) (string, []support.H) {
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

func slackNotificationText(change notify.Notice) string {
	if change.Mentioned {
		if change.Field == "comment" {
			return support.Cut(change.ActorName, 100) + " mentioned you"
		}
		return support.Cut(change.ActorName, 100) + " mentioned you in the description"
	}
	switch change.Field {
	case "reaction":
		return support.Cut(change.ActorName, 100) + " reacted " + change.Reaction + " to your comment"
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

// bundleLines is how many changes a bundle lists, within the 3000 letters of a section; the inbox has the rest.
const bundleLines = 10

// deliverBundle tells someone of the changes a rule of theirs gathered, of any number of items, in one message.
func (h Hub) deliverBundle(ctx context.Context, person uuid.UUID, changes []notify.Notice) error {
	member, err := h.store.SlackRecipient(ctx, person)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	connection, err := h.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return err
	}
	token, err := h.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		return err
	}
	text, blocks := h.slackBundle(changes)
	_, _, err = kit.PostDM(ctx, kit.Client, string(token), member,
		support.H{"text": text, "blocks": blocks, "unfurl_links": false, "unfurl_media": false})
	return err
}

func (h Hub) slackBundle(changes []notify.Notice) (string, []support.H) {
	summary := fmt.Sprintf("%d updates in %s", len(changes), product.Name)
	if len(changes) == 1 {
		summary = "1 update in " + product.Name
	}
	var lines []string
	for _, c := range changes[:min(bundleLines, len(changes))] {
		key := fmt.Sprintf("%s-%d", c.ProjectKey, c.Number)
		lines = append(lines, "• <"+h.slackWorkItemURL(c.ProjectKey, c.ItemID)+"|"+key+"> "+slackEscape(support.Cut(kit.Title(c.Title), 60))+
			" · "+slackEscape(support.Cut(slackNotificationText(c), 90)))
	}
	if more := len(changes) - bundleLines; more > 0 {
		lines = append(lines, fmt.Sprintf("_and %d more in your inbox_", more))
	}
	return summary, []support.H{{"type": "section", "text": support.H{"type": "mrkdwn", "text": "*" + summary + "*\n" + strings.Join(lines, "\n")}}}
}
