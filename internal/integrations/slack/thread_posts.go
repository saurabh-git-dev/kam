package slack

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/icon"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// SendThreadPosts posts everything due for one thread, and reports whether there was anything to do.
func (h Hub) SendThreadPosts(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	leased, err := h.store.LeaseSlackThreadPosts(ctx)
	if err != nil || len(leased) == 0 {
		return false, err
	}
	thread := leased[0].ThreadID
	ids := make([]int64, 0, len(leased))
	var attempts int32
	for _, row := range leased {
		ids = append(ids, row.ActivityID)
		attempts = max(attempts, row.Attempts)
	}
	delivered, err := h.postSlackThread(ctx, thread, ids)
	if err != nil && slackThreadGone(err) {
		// Pilot can no longer post here, so show updates as off instead of failing on every change.
		err = errors.Join(err, h.store.SetSlackThreadUpdates(ctx, queries.SetSlackThreadUpdatesParams{ThreadID: thread}))
	} else if err != nil && attempts < NotificationAttempts {
		// The lease has already set the next attempt.
		return true, err
	}
	return true, errors.Join(err, h.store.FinishSlackThreadPosts(ctx, queries.FinishSlackThreadPostsParams{ThreadID: thread, ActivityIds: ids, Delivered: delivered}))
}

func slackThreadGone(err error) bool {
	var apiErr kit.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr {
	case "not_in_channel", "channel_not_found", "is_archived", "thread_not_found", "message_not_found", "cannot_reply_to_message", "restricted_action":
		return true
	}
	return false
}

func (h Hub) postSlackThread(ctx context.Context, thread uuid.UUID, ids []int64) (bool, error) {
	posts, err := h.store.SlackThreadPosts(ctx, queries.SlackThreadPostsParams{ThreadID: thread, ActivityIds: ids})
	if err != nil || len(posts) == 0 {
		return false, err
	}
	first := posts[0]
	// Whoever turned updates on, or shared the comment, must still have access; otherwise the post is dropped.
	wanted := make([]chat.ThreadPost, len(posts))
	for i, post := range posts {
		wanted[i] = chat.ThreadPost{Activity: post.ActivityID, Sharer: post.SharerID}
	}
	changes, err := h.core.ThreadChanges(ctx, first.ItemID, wanted)
	if err != nil || len(changes) == 0 {
		return false, err
	}
	token, err := h.open(first.EncryptedToken, TokenScope)
	if err != nil {
		return false, err
	}
	text, blocks := h.slackThreadMessage(changes, true)
	message := support.H{"channel": first.ChannelID, "thread_ts": first.ThreadTs, "text": text, "blocks": blocks, "unfurl_links": false, "unfurl_media": false}
	var posted struct {
		TS string `json:"ts"`
	}
	err = kit.Call(ctx, kit.Client, string(token), http.MethodPost, "chat.postMessage", message, &posted)
	var refused kit.APIError
	if errors.As(err, &refused) && strings.HasPrefix(string(refused), "invalid_blocks") {
		// Slack may not take the table. Then it becomes a list.
		_, message["blocks"] = h.slackThreadMessage(changes, false)
		err = kit.Call(ctx, kit.Client, string(token), http.MethodPost, "chat.postMessage", message, &posted)
	}
	if refused = ""; errors.As(err, &refused) && strings.HasPrefix(string(refused), "invalid_blocks") {
		// A plain update is better than none if Slack stops accepting the layout.
		delete(message, "blocks")
		err = kit.Call(ctx, kit.Client, string(token), http.MethodPost, "chat.postMessage", message, &posted)
	}
	if err != nil {
		return false, err
	}
	origin := slackOrigin{ThreadSource{Channel: first.ChannelID, Thread: first.ThreadTs}, posted.TS}
	for _, change := range changes {
		if change.Field != "comment" {
			continue
		}
		// The message is in Slack now. Failing here would only post it again.
		if err := origin.save(ctx, h.store, change.ActivityID); err != nil {
			log.Printf("Could not remember a shared comment's Slack message: %v", err)
		}
	}
	return true, nil
}

// slackThreadMessage shows only the title and the changes themselves, because the whole channel can read it.
func (h Hub) slackThreadMessage(changes []chat.ThreadChange, table bool) (string, []support.H) {
	item := changes[0]
	label := support.Cut(fmt.Sprintf("%s-%d · %s", item.ProjectKey, item.Number, kit.Title(item.Title)), 150)
	// Quick back-and-forth changes end up as one line, from where they started to the result.
	first, latest := map[string]int{}, map[string]int{}
	for i, change := range changes {
		if _, seen := first[change.Field]; !seen {
			first[change.Field] = i
		}
		latest[change.Field] = i
	}
	var blocks, lines []support.H
	var text []string
	flush := func() {
		if len(lines) > 0 {
			blocks, lines = append(blocks, kit.RichBlock(lines...)), nil
		}
	}
	for i, change := range changes {
		if change.Field != "comment" && latest[change.Field] != i {
			continue
		}
		line, plain := slackThreadLine(change, changes[first[change.Field]])
		lines, text = append(lines, kit.Row(line...)), append(text, plain)
		if _, _, rows := kit.NextTable(strings.Split(change.Comment, "\n"), 0); table && len(rows) > 1 {
			flush()
			blocks = append(blocks, kit.CommentBlocks(change.Comment, kit.CommentRead, &table)...)
		} else if quote := kit.Quoted(change.Comment, kit.CommentRead); len(quote) > 0 {
			lines = append(lines, support.H{"type": "rich_text_quote", "elements": quote})
		}
	}
	flush()
	title := support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": "*<" + h.slackWorkItemURL(item.ProjectKey, item.ItemID) + "|" + slackEscape(label) + ">*"}}
	return slackEscape(label + ": " + strings.Join(text, "; ")), append([]support.H{title}, blocks...)
}

// slackThreadLine puts names in bold and statuses in colored chips, and gives the same line as plain text.
func slackThreadLine(change, first chat.ThreadChange) ([]support.H, string) {
	actor := support.Cut(strings.TrimSpace(change.ActorName), 100)
	if actor == "" {
		actor = "An " + product.Name + " member"
	}
	say := func(text string) ([]support.H, string) {
		return []support.H{slackBold(actor), kit.CardText(" " + text)}, actor + " " + text
	}
	switch {
	case change.Field == "comment":
		return say("commented")
	case change.Field == "state" && change.ChangedState != "":
		line, text := say("changed the status")
		if first.OldState != "" && first.OldState != change.ChangedState {
			line = append(line, kit.CardText("  "), kit.Tag(icon.Prefixed(first.OldIcon, first.OldState), slackStateColors[first.OldGroup]), kit.CardText("  →"))
			text += " from " + first.OldState
		} else {
			line = append(line, kit.CardText(" to"))
		}
		return append(line, kit.CardText("  "), kit.Tag(icon.Prefixed(change.ChangedIcon, change.ChangedState), slackStateColors[change.ChangedGroup])), text + " to " + change.ChangedState
	case change.Field == "assignee" && change.SelfAssigned:
		return say("took this on")
	case change.Field == "assignee" && change.ChangedAssignee == "":
		return say("removed the assignee")
	case change.Field == "assignee":
		line, text := say("assigned this to")
		name := support.Cut(change.ChangedAssignee, 100)
		return append(line, kit.CardText(" "), slackBold(name)), text + " " + name
	}
	return say("updated this work item")
}

// slackOrigin is the message somebody turned into a comment. It stays empty for direct messages, which nobody else
// could open.
type slackOrigin struct {
	ThreadSource
	Message string `json:"message,omitempty"`
}

// save remembers the Slack message of a comment. The comment was just read from the thread's posts, so one that was
// deleted since is left out, as the join on it did before.
func (origin slackOrigin) save(ctx context.Context, q *queries.Queries, comment int64) error {
	if !origin.Valid() || !MessageTS.MatchString(origin.Message) {
		return nil
	}
	err := q.SaveSlackCommentMessage(ctx, queries.SaveSlackCommentMessageParams{CommentID: comment, ChannelID: origin.Channel, MessageTs: origin.Message, ThreadTs: origin.Thread})
	var failed *pgconn.PgError
	if errors.As(err, &failed) && failed.Code == "23503" {
		return nil
	}
	return err
}

func slackBold(text string) support.H {
	return support.H{"type": "text", "text": text, "style": support.H{"bold": true}}
}
