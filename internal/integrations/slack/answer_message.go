package slack

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/chat"
	"kam/internal/contracts/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// One answer of Pilot is one message in Slack. Its parts come in a fixed order, with a divider between those it has:
// the answer in words with the choices Pilot offered, what changes in kam, and the reminders Pilot made, each with
// its own buttons. Slack sends no blocks with a press on a message only the person sees, so a press draws the whole
// message again from kam: the blocks of its buttons name the answer, and kam keeps what only Slack knows of it.

// answerKept is what kam keeps of an answer's message for Slack, as what it delivered: the reminders Pilot made and
// the choices it offered, which kam's answer does not keep, and where it was asked.
type answerKept struct {
	Reminders []keptReminder `json:"r,omitempty"`
	Choices   []string       `json:"c,omitempty"`
	Items     []string       `json:"i,omitempty"`
	Total     int            `json:"t,omitempty"`
	Private   bool           `json:"p,omitempty"`
	Here      *threadPlace   `json:"h,omitempty"`
}

// keptReminder is a reminder Pilot made, with the other work items it considered when it guessed the item.
type keptReminder struct {
	ID     uuid.UUID `json:"id"`
	Others []string  `json:"o,omitempty"`
}

// answerView is an answer's message as it is now.
type answerView struct {
	Answer    assistant.Answer
	Kept      answerKept
	Reminders map[uuid.UUID]chat.Reminder
	// Cards are the work items the answer named, and States the statuses of one alone.
	Cards  []chat.Card
	States []chat.State
	// Done is a line under a reminder that a button just changed.
	Done map[uuid.UUID]string
	// Backlog are the work items the plan made that are still in a backlog status, which can move on to a to-do one,
	// and PlanNote says what a button under the plan just did.
	Backlog  []string
	PlanNote string
	// Problem and Offer say why the last press on the plan did nothing, and Pressed is its step.
	Problem, Offer string
	Pressed        uuid.UUID
	// ConfirmShare asks whether to share an answer that holds private context, in place of its Share button.
	ConfirmShare bool
}

// keptOf is what kam keeps of an answer's message. A reminder that Pilot changed twice in one answer is one part.
func keptOf(answer assistant.Answer, private bool, here *threadPlace) answerKept {
	kept := answerKept{Choices: answer.Choices, Items: answer.Items, Total: answer.Total, Private: private, Here: here}
	if here != nil {
		kept.Here = &threadPlace{Channel: here.Channel, Name: here.Name, Thread: here.Thread}
	}
	seen := map[uuid.UUID]int{}
	for _, action := range answer.Actions {
		if i, ok := seen[action.Reminder]; ok {
			kept.Reminders[i].Others = action.Others
			continue
		}
		seen[action.Reminder] = len(kept.Reminders)
		kept.Reminders = append(kept.Reminders, keptReminder{ID: action.Reminder, Others: action.Others})
	}
	return kept
}

// answerKey names an answer in the block ID of its buttons: its session and number, then the block's own place.
func answerKey(session uuid.UUID, number int64, i int) string {
	return "pa:" + session.String() + ":" + strconv.FormatInt(number, 10) + ":" + strconv.Itoa(i)
}

// answerOfBlock is the answer whose buttons a block holds, when the block names one.
func answerOfBlock(block string) (uuid.UUID, int64, bool) {
	parts := strings.Split(block, ":")
	if len(parts) != 4 || parts[0] != "pa" {
		return uuid.Nil, 0, false
	}
	session, err := uuid.Parse(parts[1])
	number, nerr := strconv.ParseInt(parts[2], 10, 64)
	return session, number, err == nil && nerr == nil && number > 0
}

// answerMessage is the blocks of an answer's message and its text for notifications. Without buttons, where Slack
// can't send their presses, the open steps are plain lines and nothing has buttons.
func (h Hub) answerMessage(v answerView, buttons bool, now time.Time) (string, []support.H) {
	base, answer := h.plug.Origin, v.Answer
	link := base + "/pilot?chat=" + answer.Session.String()
	var parts [][]support.H
	words, shortened := answerWords(base, answer.Text)
	if len(v.Cards) > 0 {
		// Pilot's own line says how many there are; only without one does the count stand above them.
		if strings.TrimSpace(answer.Text) == "" && v.Kept.Total > 1 {
			words = append(words, pilotText(support.Plural(v.Kept.Total, "work item")))
		}
		words = append(words, h.itemBlocks(v.Cards, v.States, v.Kept.Total, answer.Session, buttons)...)
	}
	if buttons {
		words = append(words, choiceButtons(answer.Session, v.Kept.Choices, v.Kept.Here, now)...)
	}
	if len(words) > 0 {
		parts = append(parts, words)
	}
	suggests := ""
	if len(answer.Plan) > 0 {
		decided := assistant.Decided{Plan: answer.Plan, Problem: v.Problem, Offer: v.Offer}
		var follow []support.H
		if buttons {
			follow = todoButtons(v.Backlog, now)
		}
		plan := planBlocks(base, answer.Session, decided, v.Pressed, buttons, now, follow...)
		if v.PlanNote != "" {
			plan = append(plan, kit.Note(v.PlanNote))
		}
		parts = append(parts, plan)
		suggests = onlySuggests(answer.Plan)
	}
	for _, kept := range v.Kept.Reminders {
		r, known := v.Reminders[kept.ID]
		if known {
			parts = append(parts, reminderPart(r, kept, v.Done[kept.ID], v.Kept.Here, buttons, now))
		}
	}
	var blocks []support.H
	for i, part := range parts {
		if i > 0 {
			blocks = append(blocks, support.H{"type": "divider"})
		}
		blocks = append(blocks, part...)
	}
	var footer []string
	if suggests != "" {
		footer = append(footer, "Pilot only suggests in "+slackEscape(suggests)+".")
	}
	switch {
	case shortened:
		footer = append(footer, "This is shortened. <"+link+"|Read the rest in "+product.Name+">.")
	case len(answer.Plan) > 0 || len(v.Kept.Reminders) == 0 && len(v.Cards) == 0:
		footer = append(footer, "<"+link+"|Open in "+product.Name+">")
	}
	if len(footer) > 0 {
		blocks = append(blocks, support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": strings.Join(footer, " ")}}})
	}
	// Sharing the answer tells the channel something only when it is words alone.
	if buttons && v.Kept.Private && v.Kept.Here != nil && len(words) > 0 && len(answer.Plan) == 0 && len(v.Kept.Reminders) == 0 && len(v.Kept.Choices) == 0 {
		if v.ConfirmShare {
			blocks = append(blocks, shareAsks(answer.Session, *v.Kept.Here, now)...)
		} else {
			blocks = append(blocks, shareButton(answer.Session, *v.Kept.Here, now, answer.Private))
		}
	}
	if answer.Number > 0 {
		for i, block := range blocks {
			if _, named := block["block_id"]; block["type"] == "actions" && !named {
				block["block_id"] = answerKey(answer.Session, answer.Number, i)
			}
		}
	}
	return answerText(answer, v), blocks
}

// answerText is the message's text for notifications: the start of the answer, or of what it changed.
func answerText(answer assistant.Answer, v answerView) string {
	if strings.TrimSpace(answer.Text) != "" {
		return support.Cut(answer.Text, 300)
	}
	if len(answer.Plan) > 0 {
		return support.Cut(answer.Plan[0].Line, 300)
	}
	for _, kept := range v.Kept.Reminders {
		if r, ok := v.Reminders[kept.ID]; ok {
			return icon.Reminder.Mark(r.Title)
		}
	}
	return "Pilot's answer"
}

var wikiLinks = regexp.MustCompile(`\]\(wiki:([0-9a-f-]{36})\)`)

// keyLinks are Markdown links to a work item by its key, which Pilot writes as the item's address.
// commentLinks are the links Pilot writes to one comment of a work item.
var commentLinks = regexp.MustCompile(`\]\(comment:([A-Z][A-Z0-9]{0,19}-[0-9]+)/([0-9]+)\)`)

var keyLinks = regexp.MustCompile(`\]\((?:item:)?([A-Z][A-Z0-9]{0,19}-[0-9]+)\)`)

// bareKeys are work item keys written as they are, which become links too. One in a link or in code stays.
var bareKeys = regexp.MustCompile("(^|[^\\[(\\w/=`-])([A-Z][A-Z0-9]{0,19}-[0-9]+)\\b([^\\]`]|$)")

// answerWords is the answer's text as blocks, with links to kam for wiki pages and work items, cut where Slack would
// refuse it.
func answerWords(base, text string) ([]support.H, bool) {
	text = wikiLinks.ReplaceAllString(text, "]("+base+"/wiki?page=$1)")
	address := func(key string) string {
		project, _, _ := strings.Cut(key, "-")
		return base + "/projects/" + project + "?item=" + key
	}
	text = commentLinks.ReplaceAllStringFunc(text, func(match string) string {
		parts := commentLinks.FindStringSubmatch(match)
		return "](" + address(parts[1]) + "&tab=comments#comment-" + parts[2] + ")"
	})
	text = keyLinks.ReplaceAllStringFunc(text, func(match string) string { return "](" + address(keyLinks.FindStringSubmatch(match)[1]) + ")" })
	text = bareKeys.ReplaceAllStringFunc(text, func(match string) string {
		parts := bareKeys.FindStringSubmatch(match)
		return parts[1] + "[" + parts[2] + "](" + address(parts[2]) + ")" + parts[3]
	})
	shortened := false
	if utf8.RuneCountInString(text) > slackAnswerLimit {
		text, shortened = support.Cut(text, slackAnswerLimit), true
		// Stopping between lines keeps formatting marks in pairs.
		if end := strings.LastIndexByte(text, '\n'); end > len(text)/2 {
			text = text[:end] + "\n\n…"
		}
	}
	return kit.AnswerBlocks(text), shortened
}

// onlySuggests is the project whose mode alone keeps every open step waiting, or "".
func onlySuggests(plan []assistant.Step) string {
	project := ""
	for _, step := range plan {
		if step.State != "open" {
			continue
		}
		if step.OnlySuggests == "" || project != "" && step.OnlySuggests != project {
			return ""
		}
		project = step.OnlySuggests
	}
	return project
}

// reminderPart is a reminder Pilot made, in one line, when and what, with its buttons. Where it is sent follows the
// person's settings, and is not repeated.
func reminderPart(r chat.Reminder, kept keptReminder, done string, here *threadPlace, buttons bool, now time.Time) []support.H {
	title := slackEscape(support.Cut(r.Title, 150))
	if r.Removed {
		return []support.H{pilotText("✕ ~" + title + "~"), kit.Note(icon.Done.Mark("Cancelled. You can restore it on the Reminders page in " + product.Name + "."))}
	}
	when := r.Schedule
	if r.Once && r.When != "" {
		when = r.When
	}
	if when != "" {
		when = strings.ToUpper(when[:1]) + when[1:]
	}
	blocks := []support.H{pilotText(icon.Reminder.Mark("*" + slackEscape(when) + "* · " + title))}
	if done != "" {
		blocks = append(blocks, kit.Note(done))
	}
	if !buttons {
		return blocks
	}
	action := assistant.Action{Reminder: r.ID, Once: r.Once, Posted: r.Posted, OnlyMe: r.OnlyMe, Item: r.Item, Others: kept.Others}
	return append(blocks, reminderButtons([]assistant.Action{action}, here, now)...)
}

func (k answerKept) raw() json.RawMessage {
	raw, _ := json.Marshal(k) // Plain fields always marshal.
	return raw
}
