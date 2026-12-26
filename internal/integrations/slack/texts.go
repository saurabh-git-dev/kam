package slack

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	point "kam/internal/contracts/chat"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The comments and descriptions that people write in Slack, on their way to kam's Markdown and back.

const (
	commentLimit     = 2000
	descriptionLimit = 3000
	memberLookups    = 8 // How many names one text may ask Slack for.
)

// What a line of the bot's says, at its start.
const (
	signalLooking = "🔎"
	signalProblem = "⚠️"
)

var errTooLong = errors.New("the text is too long")

func plainMarks(names map[string]string) map[string]string {
	marks := make(map[string]string, len(names))
	for member, name := range names {
		if name != "" {
			marks[member] = "@" + name
		}
	}
	return marks
}

func (chat PilotChat) botToken(ctx context.Context) (string, error) {
	connection, err := chat.q().GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return "", err
	}
	token, err := chat.open(connection.EncryptedToken, TokenScope)
	return string(token), err
}

// mentionMarks is what stands for each Slack member in a text of the project: a mention of the person of kam who linked
// the account, or a plain @Name for anyone else and for whoever may not open the project.
func (chat PilotChat) mentionMarks(ctx context.Context, key string, members []string) (map[string]string, error) {
	if len(members) == 0 {
		return nil, nil
	}
	names, err := chat.peopleNames(ctx, members, memberLookups)
	if err != nil {
		return nil, err
	}
	marks := plainMarks(names)
	linked, err := chat.linkedPeople(ctx, members)
	if err != nil || len(linked) == 0 {
		return marks, err
	}
	people := make([]uuid.UUID, len(linked))
	for i, person := range linked {
		people[i] = person.ID
	}
	mentions, err := chat.core.Mentions(ctx, chat.tx, key, people)
	for _, person := range linked {
		if mention := mentions[person.ID]; mention != "" {
			marks[person.SlackUserID] = mention
		}
	}
	return marks, err
}

// kamText is a message as a comment or description of the project: its people are mentioned, and its items linked.
func (chat PilotChat) kamText(ctx context.Context, key, text string) (string, error) {
	marks, err := chat.mentionMarks(ctx, key, chat.core.People(text))
	if err != nil {
		return "", err
	}
	return chat.linkItems(ctx, chat.core.NamePeople(text, marks))
}

func (chat PilotChat) linkItems(ctx context.Context, text string) (string, error) {
	return chat.core.Refer(ctx, chat.tx, chat.actor.ID, text)
}

func slackRichInput(id, label, prompt, project string) support.H {
	if project == "" {
		project = "ATL"
	}
	return support.H{"type": "input", "block_id": id, "label": kit.Plain(label), "element": support.H{"type": "rich_text_input", "action_id": id,
		"placeholder": kit.Plain(prompt + " Type @ to mention someone. Write #" + project + "-12 to link a work item.")}}
}

// fillText starts a rich text box of a form with a message.
func (chat PilotChat) fillText(ctx context.Context, blocks []support.H, field, text string) error {
	if text == "" {
		return nil
	}
	members := chat.core.People(text)
	names, err := chat.peopleNames(ctx, members, memberLookups)
	if err != nil {
		return err
	}
	// Only members that exist stay: Slack refuses a form that mentions anyone else.
	known := map[string]string{}
	for member, name := range names {
		if name != "" {
			known[member] = "@" + member
		}
	}
	value := kit.RichValue(chat.core.NamePeople(text, known))
	for _, block := range blocks {
		if block["block_id"] == field && value != nil {
			block["element"].(support.H)["initial_value"] = value
		}
	}
	return nil
}

// writtenText is what a rich text box of a form holds, as a text of the project.
func (h Hub) writtenText(ctx context.Context, account slackAccount, key, field string, limit int, payload InteractionPayload) (string, error) {
	written := payload.View.State.Values[field][field].Rich
	if written == nil {
		return "", nil
	}
	// A mention counts as the few characters it is in the box.
	if utf8.RuneCountInString(written.Markdown(func(member string) string { return "@" + member })) > limit {
		return "", errTooLong
	}
	chat := PilotChat{Hub: h, Account: account}
	var err error
	if chat.actor.ID, err = h.actor(ctx, nil, account.TeamID, account.SlackUserID); err != nil {
		return "", err
	}
	text, err := chat.richText(ctx, key, *written)
	if err == nil && utf8.RuneCountInString(text) > point.TextLimit {
		err = errTooLong
	}
	return text, err
}

func (chat PilotChat) richText(ctx context.Context, key string, written kit.RichText) (string, error) {
	marks, err := chat.mentionMarks(ctx, key, uniqueStrings(written.Members()))
	if err != nil {
		return "", err
	}
	return chat.linkItems(ctx, written.Markdown(func(member string) string {
		if mark := marks[member]; mark != "" {
			return mark
		}
		return "@someone"
	}))
}

// submittedText is the comment of a comment form, or the description of a form for new work.
func (h Hub) submittedText(ctx context.Context, account slackAccount, key, action string, payload InteractionPayload) (string, error) {
	field, limit, problem := "comment", commentLimit, "Enter a comment of up to 2,000 characters."
	switch action {
	case "pilot_comment":
	case "pilot_create":
		field, limit, problem = "description", descriptionLimit, "Use up to 3,000 characters."
	default:
		return "", nil
	}
	text, err := h.writtenText(ctx, account, key, field, limit, payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ItemFieldError{field, ErrLinkedActor.Error()}
	}
	if errors.Is(err, errTooLong) || err == nil && text == "" && action == "pilot_comment" {
		return "", ItemFieldError{field, problem}
	}
	return text, err
}

// submittedDescription is the description of the edit form, or nil when the person left it as it was.
func (h Hub) submittedDescription(ctx context.Context, account slackAccount, metadata UpdateMetadata, payload InteractionPayload) (*string, error) {
	if _, ok := payload.View.State.Values["description"]["description"]; !ok {
		return nil, nil
	}
	text, err := h.writtenText(ctx, account, metadata.Project, "description", descriptionLimit, payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ItemFieldError{updateLastField, ErrItemNotAvailable.Error()}
	}
	if errors.Is(err, errTooLong) {
		return nil, ItemFieldError{"description", "Use up to 3,000 characters."}
	}
	if err != nil || textMark(text) == metadata.Shown {
		return nil, err
	}
	return &text, nil
}

// textMark tells two texts apart, in the little room that a form has for what it started with.
func textMark(text string) string {
	hash := sha256.Sum256([]byte(text))
	return hex.EncodeToString(hash[:8])
}

var (
	savedMention = regexp.MustCompile(`\[@[^\]\n]+\]\(person:([0-9a-f-]{36})\)`)
	savedItem    = regexp.MustCompile(`\[(#[A-Z][A-Z0-9]*-[0-9]+)\]\(item:[0-9a-f-]{36}\)`)
	starBullet   = regexp.MustCompile(`(?m)^(\s*)[*+] `)
	lineEnds     = regexp.MustCompile(`[ \t]*\n(?:[ \t]*\n)*`)
)

// descriptionInput is a box with the description, and the Markdown that saving it unchanged would give. Slack's text
// box has no headings, tables, files or code languages, so the box is nil for a description that would not come back
// the same.
func (h Hub) descriptionInput(ctx context.Context, account slackAccount, actor uuid.UUID, key, description string) (support.H, string, error) {
	box := slackRichInput("description", "Description", "Write a description.", key)
	box["optional"] = true
	if strings.TrimSpace(description) == "" {
		return box, "", nil
	}
	if utf8.RuneCountInString(description) > descriptionLimit {
		return nil, "", nil
	}
	chat := PilotChat{Hub: h, Account: account}
	chat.actor.ID = actor
	text, err := chat.withMembers(ctx, description)
	if err != nil {
		return nil, "", err
	}
	value := kit.RichValue(savedItem.ReplaceAllString(text, "$1"))
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, "", err
	}
	var read kit.RichText
	if err := json.Unmarshal(encoded, &read); err != nil {
		return nil, "", err
	}
	shown, err := chat.richText(ctx, key, read)
	if err != nil || value == nil || sameText(shown) != sameText(description) {
		return nil, "", err
	}
	box["element"].(support.H)["initial_value"] = value
	return box, shown, nil
}

// withMembers puts their Slack member in place of each mention of a person who linked an account.
func (chat PilotChat) withMembers(ctx context.Context, text string) (string, error) {
	var people []uuid.UUID
	for _, match := range savedMention.FindAllStringSubmatch(text, -1) {
		if id, err := uuid.Parse(match[1]); err == nil {
			people = append(people, id)
		}
	}
	if len(people) == 0 {
		return text, nil
	}
	rows, err := chat.q().SlackMembersOf(ctx, queries.SlackMembersOfParams{TeamID: chat.Account.TeamID, People: people})
	if err != nil {
		return "", err
	}
	members := map[string]string{}
	for _, row := range rows {
		members[row.PersonID.String()] = "@" + row.SlackUserID
	}
	return savedMention.ReplaceAllStringFunc(text, func(mention string) string {
		if member := members[savedMention.FindStringSubmatch(mention)[1]]; member != "" {
			return member
		}
		return mention
	}), nil
}

// sameText leaves out what Markdown writes in two ways: the sign of italics and bullets, blank lines, and the name in a
// mention, which can be an old one.
func sameText(text string) string {
	text = savedMention.ReplaceAllString(strings.ReplaceAll(text, "\r\n", "\n"), "(person:$1)")
	text = starBullet.ReplaceAllString(text, "$1- ")
	text = strings.ReplaceAll(strings.ReplaceAll(text, "**", "\x00"), "*", "_")
	return lineEnds.ReplaceAllString(strings.TrimSpace(text), "\n")
}
