package slack

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/icon"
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

// noteBlockLength is about as much text as Slack takes in one block.
const noteBlockLength = 2900

// noteBlocks is the note's linked title and, below it, its whole text, in as many rich_text blocks as it needs: Slack
// takes rich text elements only inside one, and only so much text in each.
func noteBlocks(origin string, note notify.Note) []support.H {
	title := slackEscape(support.Cut(note.Title, 150))
	blocks := []support.H{{"type": "section", "text": support.H{"type": "mrkdwn", "text": icon.Reminder.Emoji + " *<" + origin + note.Path + "|" + title + ">*"}}}
	for _, part := range noteParts(note.Markdown) {
		if elements := kit.Markdown(part); len(elements) > 0 {
			blocks = append(blocks, kit.RichBlock(elements...))
		}
	}
	return blocks
}

// noteParts splits the text at lines into parts that each fit a block. Only a single line longer than a block is cut.
func noteParts(text string) []string {
	var parts []string
	var part strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if part.Len() > 0 && utf8.RuneCountInString(part.String())+utf8.RuneCountInString(line)+1 > noteBlockLength {
			parts = append(parts, part.String())
			part.Reset()
		}
		if part.Len() > 0 {
			part.WriteString("\n")
		}
		line, _ = kit.CutMarkdown(line, noteBlockLength)
		part.WriteString(line)
	}
	return append(parts, part.String())
}
