package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/notification"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SendNote sends a person's own note, such as a reminder they set: as a direct message with a link back to kam, or in
// the thread it was asked in, for everyone there or for them alone.
func (h Service) SendNote(ctx context.Context, person uuid.UUID, note notification.Note) notification.Outcome {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	moved, err := h.deliverNote(ctx, person, note)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// No linked Slack account any more.
		return notification.Failed(nil)
	case err == nil && moved:
		return notification.Sent().Noting("posted to the person's direct message, not the thread")
	case err == nil:
		return notification.Sent()
	case kit.RateLimited(err):
		return notification.Later(30*time.Second, nil)
	case kit.RecipientGone(err):
		log.Printf("Slack note not sent: %v", err)
		return notification.Failed(nil)
	}
	h.plug.SaveError(ctx, "Sending a reminder", err)
	if note.Attempts < NotificationAttempts {
		return notification.Later(0, err)
	}
	return notification.Failed(err)
}

// placeGone are Slack's answers when the bot can't post in a thread any more, or the person is not in its channel
// to see a note for them alone. The note then goes to the person.
var placeGone = []kit.APIError{"not_in_channel", "channel_not_found", "is_archived", "user_not_in_channel"}

// deliverNote posts the note in its thread, or else sends it to the person. moved says it was meant for a thread the
// bot can't post in any more.
func (h Service) deliverNote(ctx context.Context, person uuid.UUID, note notification.Note) (moved bool, err error) {
	connection, err := h.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return false, err
	}
	token, err := h.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		return false, err
	}
	member, err := h.store.SlackRecipient(ctx, person)
	var place threadPlace
	if len(note.Place) > 0 && json.Unmarshal(note.Place, &place) == nil && ChannelID.MatchString(place.Channel) {
		if errors.Is(err, pgx.ErrNoRows) {
			member, err = "", nil
		}
		if err != nil {
			return false, err
		}
		message := support.H{"channel": place.Channel, "text": note.Title, "blocks": threadNoteBlocks(h.plug.Origin, note, place, member, time.Now()),
			"unfurl_links": false, "unfurl_media": false}
		method := "chat.postMessage"
		if note.OnlyMe {
			// Only the person sees it there, so it is their own message, with its links and buttons.
			if member == "" {
				return false, pgx.ErrNoRows
			}
			method, message["user"], message["blocks"] = "chat.postEphemeral", member, noteBlocks(h.plug.Origin, note, time.Now())
		}
		if note.Thread && MessageTS.MatchString(place.Thread) {
			message["thread_ts"] = place.Thread
		}
		err := kit.Call(ctx, kit.Client, string(token), http.MethodPost, method, message, nil)
		if answer, ok := errors.AsType[kit.APIError](err); !ok || !slices.Contains(placeGone, answer) || member == "" {
			return false, err
		}
		moved = true
	}
	if err != nil {
		return false, err
	}
	_, _, err = kit.PostDM(ctx, kit.Client, string(token), member,
		support.H{"text": note.Title, "blocks": noteBlocks(h.plug.Origin, note, time.Now()), "unfurl_links": false, "unfurl_media": false})
	return moved, err
}

// noteBlockLength is about as much text as Slack takes in one block.
const noteBlockLength = 2900

// noteBlocks is the person's own message: what it is and when it was set, the linked title, the item it is about,
// its whole text, and a link to open it in kam.
func noteBlocks(origin string, note notification.Note, now time.Time) []support.H {
	about := icon.Reminder.Mark("*Reminder*")
	if !note.SetAt.IsZero() {
		about += " · set " + setWords(note.SetAt, now)
	}
	if note.Repeat != "" {
		about += " · " + slackEscape(note.Repeat)
	}
	late := writtenEarlier(note, now)
	if late {
		about += " · written " + setWords(note.WrittenAt, now)
	}
	blocks := []support.H{
		{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": about}}},
		{"type": "section", "text": support.H{"type": "mrkdwn", "text": "*<" + origin + note.Path + "|" + slackEscape(support.Cut(note.Title, 150)) + ">*"}},
	}
	if note.Item != nil {
		blocks = append(blocks, noteItemRow(origin, *note.Item, late))
	}
	blocks = append(blocks, noteTextBlocks(note.Markdown)...)
	open := "Open in " + product.Name
	if strings.HasPrefix(note.Path, "/pilot") {
		open = "Open chat"
	}
	if strings.HasPrefix(origin, "https://") {
		buttons := []support.H{{"type": "button", "action_id": openAction, "text": kit.Plain(open), "url": origin + note.Path}}
		if note.Run != 0 {
			buttons = append(buttons, snoozeButton(note.Run, note.Until))
		}
		blocks = append(blocks, support.H{"type": "actions", "elements": buttons})
		if note.Item != nil {
			blocks = append(blocks, support.H{"type": "actions", "elements": noteItemButtons(*note.Item)})
		}
	}
	return blocks
}

// threadNoteBlocks is the post for everyone in the thread: who it is for, its title and text, and the item it is
// about. It has no link to the person's own reminder or chat, which nobody else can open.
func threadNoteBlocks(origin string, note notification.Note, place threadPlace, owner string, now time.Time) []support.H {
	var who []string
	if owner != "" {
		who = append(who, "<@"+owner+">")
	}
	for _, name := range note.Mention {
		if member, ok := place.People[name]; ok && kit.MemberID.MatchString(member) {
			who = append(who, "<@"+member+">")
		} else {
			who = append(who, "@"+slackEscape(name))
		}
	}
	head := icon.Reminder.Mark("*" + slackEscape(support.Cut(note.Title, 150)) + "*")
	if len(who) > 0 {
		head = strings.Join(who, " ") + " " + head
	}
	late := writtenEarlier(note, now)
	if late {
		head += " · written " + setWords(note.WrittenAt, now)
	}
	blocks := []support.H{{"type": "section", "text": support.H{"type": "mrkdwn", "text": head}}}
	blocks = append(blocks, noteTextBlocks(note.Markdown)...)
	if note.Item != nil {
		blocks = append(blocks, noteItemRow(origin, *note.Item, late))
	}
	return blocks
}

// writtenEarlier is a note delivered well after its text was written, by a snooze or a retry: its text may say what
// was true then, while the item row says what is true now.
func writtenEarlier(note notification.Note, now time.Time) bool {
	return !note.WrittenAt.IsZero() && now.Sub(note.WrittenAt) > 5*time.Minute
}

// noteItemButtons act on the note's work item as the bot's other item buttons do, each checked again with the access
// of the person who presses it.
func noteItemButtons(item notification.NoteItem) []support.H {
	buttons := []support.H{Button(commentAction, item.Key, "Comment"), Button(updateAction, item.Key, "Edit"), Button(detailsAction, item.Key, "Details")}
	if !item.Completed {
		buttons = append(buttons, BotButton("done", "Move to "+icon.Done.Mark("Done"), BotChoice{Item: item.Key}))
	}
	return buttons
}

// noteItemRow is the work item a note is about, with its state. Next to text written earlier it says the state is the
// one it has now.
func noteItemRow(origin string, item notification.NoteItem, late bool) support.H {
	text := "<" + origin + item.Path + "|" + slackEscape(support.Cut(item.Key+" · "+kit.Title(item.Title), 110)) + ">"
	if item.State != "" {
		text += "  ·  " + slackEscape(icon.Prefixed(item.StateIcon, item.State))
		if late {
			text += " now"
		}
	}
	return support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": text}}
}

// noteTextBlocks is the note's whole text, in as many rich_text blocks as it needs: Slack takes rich text elements
// only inside one, and only so much text in each.
func noteTextBlocks(markdown string) []support.H {
	var blocks []support.H
	for _, part := range noteParts(markdown) {
		if elements := kit.Markdown(part); len(elements) > 0 {
			blocks = append(blocks, kit.RichBlock(elements...))
		}
	}
	return blocks
}

// setWords says when a reminder was set, as near words where they fit: "today at 12:51", "yesterday at 09:00",
// "on 2 Mar at 09:00". The moment is in the person's time zone.
func setWords(at, now time.Time) string {
	now = now.In(at.Location())
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	clock := " at " + at.Format("15:04")
	switch days := int(day(now).Sub(day(at)).Hours() / 24); {
	case days == 0:
		return "today" + clock
	case days == 1:
		return "yesterday" + clock
	case at.Year() != now.Year():
		return "on " + at.Format("2 Jan 2006") + clock
	}
	return "on " + at.Format("2 Jan") + clock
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

// placeName says a place in words, such as "#general", or "#general · thread" for its thread.
func placeName(raw json.RawMessage, thread bool) string {
	var place threadPlace
	if json.Unmarshal(raw, &place) != nil || place.Channel == "" {
		return ""
	}
	name := "a Slack channel"
	if place.Name != "" {
		name = "#" + place.Name
	}
	if thread && place.Thread != "" {
		name += " · thread"
	}
	return name
}
