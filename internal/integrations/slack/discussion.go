package slack

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"kam/internal/contracts/commands"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const slackDiscussionMessages = 200

// pilotThread travels in a draft's buttons. The messages are read again on the click, so kam stores nothing from a
// discussion until someone creates the work item. Hash shows whether they are still the messages behind the draft.
type pilotThread struct {
	Bot   string   `json:"b,omitempty"`
	Until string   `json:"u"`
	Hash  string   `json:"h"`
	More  bool     `json:"-"`
	Files []string `json:"-"`
}

type DiscussionError string

func (err DiscussionError) Error() string { return string(err) }

// readDiscussion returns what people wrote in a thread before thread.Until. The bot's own messages and instructions to
// the bot are left out. The people they mention stay Slack members, whose names it gives as well.
func (chat PilotChat) readDiscussion(ctx context.Context, source ThreadSource, thread *pilotThread) ([]commands.Message, map[string]string, error) {
	var result struct {
		Messages []struct {
			TS         string `json:"ts"`
			User       string `json:"user"`
			BotID      string `json:"bot_id"`
			Username   string `json:"username"`
			Subtype    string `json:"subtype"`
			Text       string `json:"text"`
			BotProfile struct {
				Name string `json:"name"`
			} `json:"bot_profile"`
			Files []struct {
				slackFile
				Name string `json:"name"`
			} `json:"files"`
		} `json:"messages"`
		HasMore bool `json:"has_more"`
	}
	query := url.Values{"channel": {source.Channel}, "ts": {source.Thread}, "latest": {thread.Until}, "limit": {strconv.Itoa(slackDiscussionMessages)}}
	if err := kit.Call(ctx, kit.Client, chat.Token, http.MethodGet, "conversations.replies?"+query.Encode(), nil, &result); err != nil {
		return nil, nil, err
	}
	connection, err := chat.q().GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return nil, nil, err
	}
	thread.More = result.HasMore
	hash := sha256.New()
	var messages []commands.Message
	var authors, members []string
	var files []slackFile
	add := func(member string) {
		if kit.MemberID.MatchString(member) {
			members = append(members, member)
		}
	}
	for _, message := range result.Messages {
		switch message.Subtype {
		case "", "thread_broadcast", "file_share", "bot_message", "me_message":
		default:
			continue
		}
		// Slack timestamps have a fixed width, so they compare as text.
		if !MessageTS.MatchString(message.TS) || message.TS >= thread.Until || message.BotID != "" && message.BotID == connection.BotID || thread.Bot != "" && message.User == thread.Bot {
			continue
		}
		text := plainText(message.Text, thread.Bot)
		if thread.Bot != "" && strings.Contains(message.Text, "<@"+thread.Bot) && commands.Parse(text, commands.Context{Service: serviceName}).Action != commands.Report {
			continue
		}
		fmt.Fprintf(hash, "%s %s %q", message.TS, message.User, message.Text)
		seconds, _, _ := strings.Cut(message.TS, ".")
		at, _ := strconv.ParseInt(seconds, 10, 64)
		entry := commands.Message{Text: text, At: time.Unix(at, 0)}
		if message.User == "" || message.BotID != "" {
			if entry.Author = message.Username; entry.Author == "" {
				entry.Author = message.BotProfile.Name
			}
		}
		for _, file := range message.Files {
			fmt.Fprintf(hash, " %q", file.Name)
			files = append(files, file.slackFile)
			if file.Name != "" {
				entry.Files = append(entry.Files, support.Cut(support.ScrubSecrets(kit.OneLine(file.Name)), 100))
			}
		}
		add(message.User)
		for _, member := range commands.People(text) {
			add(member)
		}
		messages, authors = append(messages, entry), append(authors, message.User)
	}
	names, err := chat.peopleNames(ctx, uniqueStrings(members), 8)
	if err != nil {
		return nil, nil, err
	}
	for i := range messages {
		if messages[i].Author == "" {
			messages[i].Author = names[authors[i]]
		}
		if messages[i].Author = strings.TrimSpace(support.Cut(messages[i].Author, 80)); messages[i].Author == "" {
			messages[i].Author = "Someone"
		}
		// Discuss leaves out whole messages that look like credentials. This also catches the patterns it does not know.
		messages[i].Text = support.ScrubSecrets(support.LeaveOutSecrets(messages[i].Text))
	}
	thread.Files = chat.FileIDs(files)
	thread.Hash = hex.EncodeToString(hash.Sum(nil)[:8])
	return messages, names, nil
}

func discussionProblem(err error) string {
	var refused kit.APIError
	if !errors.As(err, &refused) {
		return ""
	}
	switch refused {
	case "missing_scope":
		return "I'm not allowed to read threads yet. An " + product.Name + " admin can allow it under Workspace Settings → Integrations → Slack: choose Update Slack app, then Reinstall."
	case "not_in_channel", "channel_not_found":
		return "I can't read this channel. Invite me with /invite and my name, then ask again."
	case "thread_not_found":
		return "I can't find this discussion any more."
	case "ratelimited":
		return "Slack asked me to slow down. Try again in a minute."
	}
	return ""
}

// startDiscussion reads the thread for a new draft. A problem is a reply for the sender, not a failure.
func (chat PilotChat) startDiscussion(ctx context.Context, intent commands.Intent) (*pilotThread, commands.Discussion, string, error) {
	kind := strings.ToLower(slackTypeLabels[intent.Type])
	if !chat.Source.Valid() {
		return nil, commands.Discussion{}, "I can read a discussion only in a channel thread. What should the " + kind + " be called?", nil
	}
	empty := "There's no discussion here yet. Mention me in the thread you want to use, or write the " + kind + " yourself."
	if chat.Source.Thread == chat.Until {
		return nil, commands.Discussion{}, empty, nil
	}
	thread := &pilotThread{Bot: chat.Bot, Until: chat.Until}
	messages, names, err := chat.readDiscussion(ctx, chat.Source, thread)
	if err != nil {
		if problem := discussionProblem(err); problem != "" {
			return nil, commands.Discussion{}, problem, nil
		}
		return nil, commands.Discussion{}, "", err
	}
	discussion := commands.Discuss(intent, messages, discussionRoom(intent.Details), serviceName)
	if discussion.Messages == 0 {
		return nil, commands.Discussion{}, empty, nil
	}
	marks := plainMarks(names)
	discussion.Intent.Text = commands.NamePeople(discussion.Intent.Text, marks)
	for _, quotes := range [][]commands.Quote{discussion.Points, discussion.Questions} {
		for i := range quotes {
			quotes[i].Text = commands.NamePeople(quotes[i].Text, marks)
		}
	}
	return thread, discussion, "", nil
}

func discussionRoom(note string) int {
	return max(kit.DescriptionLimit-utf8.RuneCountInString(note)-2, 500)
}

// AddDiscussion fills in the description when a draft's button is clicked. The sender could read these messages when
// they asked, and Create refuses anything that changed since.
func (h Hub) AddDiscussion(ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, action string, choice *PilotChoice) string {
	const failed = "I couldn't read the discussion, so nothing was created. Try again."
	source, thread := ThreadSource{Channel: choice.Channel, Thread: choice.Thread}, *choice.Discussion
	if !source.Valid() || !MessageTS.MatchString(thread.Until) {
		return failed
	}
	token, err := h.open(settings.EncryptedToken, TokenScope)
	if err != nil {
		return failed
	}
	chat := PilotChat{Hub: h, Token: string(token), Account: account}
	messages, _, err := chat.readDiscussion(ctx, source, &thread)
	if err != nil {
		log.Printf("The Slack bot could not read a discussion: %v", err)
		if problem := discussionProblem(err); problem != "" {
			return problem
		}
		return failed
	}
	if action == "create" && thread.Hash != choice.Discussion.Hash {
		return "Someone changed the discussion after this draft, so nothing was created. Check it before you create the work item."
	}
	discussion := commands.Discuss(commands.Intent{}, messages, discussionRoom(choice.Details), serviceName)
	choice.Details = strings.TrimSpace(choice.Details + "\n\n" + discussion.Details)
	choice.Discussion = nil
	choice.Files = ValidFiles(append(choice.Files, thread.Files...))
	return ""
}

// discussionPreview shows what the rules picked out, and warns when a private conversation would reach a wider audience.
func (chat PilotChat) discussionPreview(ctx context.Context, discussion commands.Discussion) []support.H {
	var blocks []support.H
	for _, part := range []struct {
		heading string
		quotes  []commands.Quote
	}{{"Key points", discussion.Points}, {"Open questions", discussion.Questions}} {
		if len(part.quotes) == 0 {
			continue
		}
		text := "*" + part.heading + "*"
		for _, quote := range part.quotes {
			line := "\n•  *" + slackEscape(quote.Author) + "*  " + slackEscape(kit.OneLine(quote.Text))
			if utf8.RuneCountInString(text+line) > 2900 {
				break
			}
			text += line
		}
		blocks = append(blocks, support.H{"type": "section", "text": support.H{"type": "mrkdwn", "verbatim": true, "text": text}})
	}
	if !chat.openConversation(ctx) {
		blocks = append(blocks, pilotText("This is a private channel. Everyone with access to the project will be able to read these messages."))
	}
	return blocks
}

func discussionNote(discussion commands.Discussion, more bool) string {
	note := fmt.Sprintf("%d messages go in the description", discussion.Messages)
	if discussion.Messages == 1 {
		note = "1 message goes in the description"
	}
	if discussion.Included < discussion.Messages {
		note = fmt.Sprintf("The first %d of %d messages go in the description", discussion.Included, discussion.Messages)
	}
	if more {
		note += fmt.Sprintf(" (I read only the first %d)", slackDiscussionMessages)
	}
	return note
}
