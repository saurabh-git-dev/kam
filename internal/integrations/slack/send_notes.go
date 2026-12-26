package slack

import (
	"context"
	"errors"
	"log"
	"time"

	"kam/internal/contracts/notify"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SendNote sends a person's own note, such as a reminder they set, as a direct message with a link back to kam.
func (h Hub) SendNote(ctx context.Context, person uuid.UUID, note notify.Note) notify.Outcome {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err := h.deliverNote(ctx, person, note)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// No linked Slack account any more.
		return notify.Failed(nil)
	case err == nil:
		return notify.Sent()
	case kit.RateLimited(err):
		return notify.Later(30*time.Second, nil)
	case kit.RecipientGone(err):
		log.Printf("Slack note not sent: %v", err)
		return notify.Failed(nil)
	}
	h.plug.Note(ctx, "Sending a reminder", err)
	if note.Attempts < NotificationAttempts {
		return notify.Later(0, err)
	}
	return notify.Failed(err)
}

func (h Hub) deliverNote(ctx context.Context, person uuid.UUID, note notify.Note) error {
	member, err := h.store.SlackRecipient(ctx, person)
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
	_, _, err = kit.PostDM(ctx, kit.Client, string(token), member,
		support.H{"text": note.Title, "blocks": noteBlocks(h.plug.Origin, note), "unfurl_links": false, "unfurl_media": false})
	return err
}

// noteBlocks is the note's linked title and, below it, its text, whose rich text elements Slack takes only inside a
// rich_text block.
func noteBlocks(origin string, note notify.Note) []support.H {
	title := slackEscape(support.Cut(note.Title, 150))
	blocks := []support.H{{"type": "section", "text": support.H{"type": "mrkdwn", "text": "*<" + origin + note.Path + "|" + title + ">*"}}}
	text, _ := kit.CutMarkdown(note.Markdown, 2900)
	if elements := kit.Markdown(text); len(elements) > 0 {
		blocks = append(blocks, kit.RichBlock(elements...))
	}
	return blocks
}
