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

	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/notification"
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
var Channel = notification.Channel{Name: "Slack", Words: []string{"DM", "Slack message"}, NeedsAccount: true,
	// Slack shows a message to one person alone in a channel, but drops it when the app reloads: no OnlyMeKept.
	Can:              []notification.Capability{notification.Notes, notification.Place, notification.Thread, notification.Mention, notification.OnlyMe, notification.Actions, notification.Update, notification.RichText},
	Timing:           notification.Timing{Gather: 30 * time.Second, Bundle: notification.Item, Digests: []string{notification.EveryDay, notification.EveryWeek}},
	DefaultReminders: true,
	Defaults:         []notification.Rule{{Events: []string{"assignment", "comment", "mention unwatched", "mention watched", "due_reminder", "overdue_reminder", "state", "unblocked", "reply"}}},
	Ready:            connected,
	Send: func(p *provider.Plug) func(context.Context, notification.Batch) notification.Outcome {
		return NewService(p).SendNotifications
	},
	SendNote: func(p *provider.Plug) func(context.Context, uuid.UUID, notification.Note) notification.Outcome {
		return NewService(p).SendNote
	},
	PlaceName: placeName,
}

// SendNotifications sends one batch of core's: the changes of one item. Retries are Slack's to decide.
func (h Service) SendNotifications(ctx context.Context, batch notification.Batch) notification.Outcome {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	deliver := h.deliverSlackNotifications
	if batch.Bundled {
		deliver = h.deliverBundle
	}
	err := deliver(ctx, batch.Person, batch.Notices)
	switch {
	case err == nil:
		return notification.Sent()
	case kit.RateLimited(err):
		// Slack asked to slow down: this item waits a little, and nothing more is sent this round.
		return notification.Later(30*time.Second, nil)
	case kit.RecipientGone(err):
		log.Printf("Slack notification not sent: %v", err)
		return notification.Failed(nil)
	}
	h.plug.SaveError(ctx, "Sending a message", err)
	if batch.Attempts < NotificationAttempts {
		return notification.Later(0, err)
	}
	return notification.Failed(err)
}

// deliverSlackNotifications tells someone of changes to one item. Each item has one message in their direct messages:
// later changes edit it, and mentions and new comments also get a short reply in its thread, so Slack still notifies.
// A message that is gone, can no longer be edited or is older than a week is followed by a new one.
func (h Service) deliverSlackNotifications(ctx context.Context, person uuid.UUID, changes []notification.Notice) error {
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
	raw, err := h.open(connection.SealedToken, TokenScope)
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
		all, err := provider.CoreOf[notification.Core](h.plug).Notices(ctx, person, shown)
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
	if err != nil || ts == "" {
		return err
	}
	save(channel, ts, sent)
	return h.replyInThread(ctx, token, member, channel, ts, changes)
}

func (h Service) sendItemMessage(ctx context.Context, token, member string, edit *queries.SlackItemMessageRow,
	changes []notification.Notice) (channel, ts string, err error) {
	text, blocks := h.slackItemNotification(changes)
	message := support.H{"text": text, "blocks": blocks, "unfurl_links": false, "unfurl_media": false}
	if edit != nil {
		message["channel"], message["ts"] = edit.Channel, edit.Ts
		return "", "", kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.update", message, nil)
	}
	return kit.PostDM(ctx, kit.Client, token, member, message)
}

func (h Service) slackItemNotification(changes []notification.Notice) (string, []support.H) {
	item := changes[len(changes)-1]
	key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
	blocks := slackItemSummary{Key: key, Title: item.Title, State: item.State, StateGroup: item.StateGroup, StateIcon: item.StateIcon, Priority: item.Priority,
		Labels: item.Labels, Module: item.Module, Cycle: item.Cycle, Assignee: item.Assignee, Due: item.DueDate}.blocks()
	if earlier := len(changes) - slackNotificationChanges; earlier > 0 {
		blocks = append(blocks, kit.Note(fmt.Sprintf("%d earlier changes", earlier)))
		changes = changes[earlier:]
	}
	for _, change := range changes {
		blocks = append(blocks, slackActivityBlocks("", change.ActorName, slackNotificationText(change), change.At, "", new(bool))...)
	}
	if strings.HasPrefix(h.interactionURL(), "https://") {
		buttons := []support.H{Button(detailsAction, key, "Details")}
		if item.CanEdit {
			buttons = append(buttons, Button(commentAction, key, "Comment"), Button(updateAction, key, "Edit"))
		}
		blocks = append(blocks, support.H{"type": "actions", "elements": buttons})
	}
	return slackEscape(slackNotificationText(item) + " · " + key + " · " + support.Cut(kit.Title(item.Title), 150)), append(blocks, h.slackOpenLink(item.ProjectKey, item.ItemID))
}

func slackNotificationText(change notification.Notice) string {
	if change.Mentioned {
		if change.Field == "comment" {
			return support.Cut(change.ActorName, 100) + " commented and mentioned you"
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
func (h Service) deliverBundle(ctx context.Context, person uuid.UUID, changes []notification.Notice) error {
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
	token, err := h.open(connection.SealedToken, TokenScope)
	if err != nil {
		return err
	}
	text, blocks := h.slackBundle(changes)
	_, _, err = kit.PostDM(ctx, kit.Client, string(token), member,
		support.H{"text": text, "blocks": blocks, "unfurl_links": false, "unfurl_media": false})
	return err
}

func (h Service) slackBundle(changes []notification.Notice) (string, []support.H) {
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
