package slack

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"kam/internal/contracts/points/notification"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

const (
	// How much of a comment a reply shows, and of all the comments of one reply together. Slack refuses messages with
	// much more than that in their blocks.
	replyComment  = 2500
	replyComments = 10000
	replyExcerpt  = 300 // The start of a comment where only plain text fits, such as in Slack's own alert.
	messageBlocks = 50  // The most that Slack takes.
)

// replyInThread tells of mentions, new comments and reactions to the person's comments under the item's message, which
// only names them. The reply names the person: Slack is silent about replies in a thread that someone does not follow,
// and nobody follows the thread of a message from the app until they are named in it.
func (h Service) replyInThread(ctx context.Context, token, member, channel, ts string, changes []notification.Notice) error {
	told := slices.DeleteFunc(slices.Clone(changes), func(c notification.Notice) bool {
		return c.Field != "comment" && c.Field != "reaction" && !c.Mentioned
	})
	if len(told) == 0 {
		return nil
	}
	message := support.H{"channel": channel, "thread_ts": ts, "text": replyText(member, told), "unfurl_links": false, "unfurl_media": false}
	send := func(blocks []support.H) error {
		delete(message, "blocks")
		if len(blocks) > 0 && len(blocks) <= messageBlocks {
			message["blocks"] = blocks
		}
		return kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.postMessage", message, nil)
	}
	err := send(h.replyBlocks(member, told, true))
	if blocksRefused(err) {
		// Slack did not take the table. The same comment with a list is better than none, and so is its start.
		if err = send(h.replyBlocks(member, told, false)); blocksRefused(err) {
			err = send(nil)
		}
	}
	return err
}

func blocksRefused(err error) bool {
	refused, ok := errors.AsType[kit.APIError](err)
	return ok && (strings.HasPrefix(string(refused), "invalid_blocks") || refused == "msg_blocks_too_long" || refused == "msg_too_long")
}

// replyText has each change in bold and the start of its comment on the next line. A star in someone's name would end
// the bold early, so it becomes one that Slack takes as a letter.
func replyText(member string, changes []notification.Notice) string {
	var lines []string
	for i, change := range changes {
		mention := ""
		if i == 0 {
			mention = "<@" + member + "> "
		}
		lines = append(lines, "*"+mention+strings.ReplaceAll(slackEscape(slackNotificationText(change)), "*", "∗")+"*")
		if excerpt := kit.Preview(change.Comment, replyExcerpt); excerpt != "" {
			lines = append(lines, slackEscape(excerpt))
		}
	}
	return strings.Join(lines, "\n")
}

func (h Service) replyBlocks(member string, changes []notification.Notice, table bool) []support.H {
	comments := 0
	for _, change := range changes {
		if change.Field == "comment" {
			comments++
		}
	}
	var blocks []support.H
	for i, change := range changes {
		var line []support.H
		if i == 0 {
			line = append(line, support.H{"type": "user", "user_id": member, "style": support.H{"bold": true}}, kit.CardText(" "))
		}
		rows := []support.H{kit.Row(append(line, kit.Bold(slackNotificationText(change)))...)}
		if excerpt := kit.Preview(change.Comment, replyExcerpt); change.Field == "reaction" && excerpt != "" {
			rows = append(rows, kit.Row(kit.CardText(excerpt))) // The person's own comment, so its start tells which.
		}
		blocks = append(blocks, kit.RichBlock(rows...))
		if change.Field != "comment" {
			continue
		}
		comment, cut := kit.CutMarkdown(change.Comment, min(replyComment, replyComments/comments))
		blocks = append(blocks, kit.WholeComment(comment, &table)...)
		if cut {
			link := "<" + h.slackWorkItemURL(change.ProjectKey, change.ItemID) + "|Read the rest in " + product.Name + ">"
			blocks = append(blocks, support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": link, "verbatim": true}}})
		}
	}
	return blocks
}
