package slack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const slackButtonLimit = 2000 // How much a Slack button can carry.

// botChange holds IDs and fixed values that were already matched. An assignee or due date of "none" clears the field.
// The bot accepts older story and epic intents as synonyms for feature requests (classificationKey).
type botChange struct {
	Status   string `json:"s,omitempty"`
	Priority string `json:"p,omitempty"`
	Type     string `json:"t,omitempty"`
	Assignee string `json:"a,omitempty"`
	Due      string `json:"u,omitempty"`
}

// BotChoice travels in the button, so kam keeps no copy of messages that were never saved. Slack signs the click,
// and every value is checked again with the clicker's own access.
type BotChoice struct {
	Item     string     `json:"i,omitempty"`
	Activity []int64    `json:"a,omitempty"`
	Change   *botChange `json:"c,omitempty"`
	Text     string     `json:"t,omitempty"`
	Details  string     `json:"d,omitempty"`
	Type     string     `json:"y,omitempty"`
	Priority string     `json:"q,omitempty"`
	Due      string     `json:"u,omitempty"`
	Group    string     `json:"g,omitempty"`
	Project  string     `json:"p,omitempty"`
	Channel  string     `json:"h,omitempty"`
	Thread   string     `json:"r,omitempty"`
	Cut      bool       `json:"z,omitempty"`
	Message  string     `json:"m,omitempty"`
	Files    []string   `json:"f,omitempty"`
	// New work from a thread names the messages to read again, because they do not fit in a button.
	Discussion *botThread `json:"k,omitempty"`
	// New work can start in a status, with labels and an assignee that were matched by name. All are IDs.
	Status   string   `json:"s,omitempty"`
	Labels   []string `json:"l,omitempty"`
	Assignee string   `json:"o,omitempty"`
	// Names to show on the card only.
	labelNames   []string
	assigneeName string
	guesses      string      // Which names were read as a close match, said in the reply.
	picks        []support.H // Menus for what didn't match, shown on the card.
}

// BotPickAction marks the menus on a create card. Choosing in one saves nothing: the card's state carries the choice
// to Create or Edit first, where every value is checked again with the clicker's access.
// Pick takes what the person chose in the card's menus. A menu they never saw changes nothing.
func (choice *BotChoice) Pick(state FormState) {
	if menu, ok := state.Values[pickBlockPrefix+"status"][BotPickAction+"status"]; ok && menu.Selected.Value != "" {
		choice.Status = menu.Selected.Value
	}
	// Each label menu adds to the labels that already matched.
	for i := range 5 {
		kind := fmt.Sprintf("label_%d", i)
		if menu := state.Values[pickBlockPrefix+kind][BotPickAction+kind]; menu.Selected.Value != "" && !slices.Contains(choice.Labels, menu.Selected.Value) {
			choice.Labels = append(choice.Labels, menu.Selected.Value)
		}
	}
	if menu, ok := state.Values[pickBlockPrefix+"assignee"][BotPickAction+"assignee"]; ok && menu.Selected.Value != "" {
		choice.Assignee = menu.Selected.Value
	}
}

// pickMenu offers the close candidates first, then the rest, within Slack's 100 options. A message takes single
// choices only.
func pickMenu(kind, label string, first, rest []support.H, chosen []string) support.H {
	var options []support.H
	seen := map[string]bool{}
	for _, option := range append(first, rest...) {
		value := option["value"].(string)
		if !seen[value] && len(options) < 100 {
			seen[value], options = true, append(options, option)
		}
	}
	element := support.H{"type": "static_select", "action_id": BotPickAction + kind, "placeholder": kit.Plain("Choose " + label), "options": options}
	var initial []support.H
	for _, option := range options {
		if slices.Contains(chosen, option["value"].(string)) {
			initial = append(initial, option)
		}
	}
	if len(initial) > 0 {
		element["initial_option"] = initial[0]
	}
	return support.H{"type": "actions", "block_id": pickBlockPrefix + kind, "elements": []support.H{element}}
}

func (choice BotChoice) origin() slackOrigin {
	return slackOrigin{ThreadSource{Channel: choice.Channel, Thread: choice.Thread}, choice.Message}
}

func (choice BotChoice) encode() string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(choice) // Strings and numbers always encode.
	return strings.TrimSpace(out.String())
}

// BotButton shortens text that does not fit. The click then opens a form, instead of saving part of a message unseen.
func BotButton(action, label string, choice BotChoice) support.H {
	value := choice.encode()
	if utf8.RuneCountInString(value) > slackButtonLimit {
		choice.Cut = true
		if choice.Details == "" {
			choice.Text = ""
		}
		for choice.Details != "" && utf8.RuneCountInString(choice.encode()) > slackButtonLimit {
			choice.Details = support.Cut(choice.Details, max(utf8.RuneCountInString(choice.Details)-100, 1))
			if utf8.RuneCountInString(choice.Details) == 1 {
				choice.Details = ""
			}
		}
		value = choice.encode()
	}
	return Button(BotActionPrefix+action, value, label)
}

func botPrimary(action, label string, choice BotChoice) support.H {
	button := BotButton(action, label, choice)
	button["style"] = "primary"
	return button
}

func botPriority(priority string) string {
	if label := slackPriorityLabels[priority]; label != "" {
		return label
	}
	return "No priority"
}

// part runs fn in a part of the message's unit of work, with the bot in it, so a refused change leaves nothing half
// saved while the reply is still recorded.
func (chat Bot) part(ctx context.Context, fn func(saving Bot) error) error {
	return chat.work.InTx(ctx, func(part host.Tx) error {
		saving := chat.NewBot(part, chat.Account)
		saving.actor = chat.actor
		return fn(saving)
	})
}

func (chat Bot) lock(ctx context.Context, selection string) (string, uuid.UUID, error) {
	key, number := chat.ParseWorkKey(selection)
	if key == "" {
		return "", uuid.Nil, pgx.ErrNoRows
	}
	id, err := chat.inTx(chat.actor.ID).Items.WritableItem(ctx, key, number)
	return key, id, err
}

func (chat Bot) save(ctx context.Context, key string, id uuid.UUID, change botChange) ([]host.OwnChange, error) {
	actor := chat.actor
	if change.Status != "" {
		state, err := uuid.Parse(change.Status)
		if err != nil {
			return nil, pgx.ErrNoRows
		}
		count, err := chat.inTx(actor.ID).Edits.MoveItem(ctx, key, id, state, false)
		if blocked, ok := errors.AsType[*host.BlockedWork](err); ok {
			return nil, ItemFieldError{"status", blocked.Error()}
		}
		if err != nil {
			return nil, err
		}
		if count != 1 {
			return nil, ItemFieldError{"status", "That status is no longer available in this project."}
		}
	}
	if change.Type != "" {
		keyName := classificationKey(change.Type)
		if keyName == "" {
			return nil, pgx.ErrNoRows
		}
		labels, err := chat.itemsAs(actor.ID).Labels(ctx, key)
		if err != nil {
			return nil, err
		}
		var labelID uuid.UUID
		for _, l := range labels {
			if l.DefaultKey == keyName {
				labelID = l.ID
				break
			}
		}
		if labelID == uuid.Nil {
			return nil, ItemFieldError{"labels", "That label is unavailable in this project."}
		}
		if err = chat.inTx(actor.ID).Edits.AddLabel(ctx, key, id, labelID); err != nil {
			return nil, err
		}
	}
	if change.Priority != "" || change.Assignee != "" || change.Due != "" {
		if change.Priority != "" && !chat.items.ValidPriority(change.Priority) {
			return nil, pgx.ErrNoRows
		}
		var due *string
		if change.Due == "none" {
			due = new(string)
		} else if change.Due != "" {
			due = &change.Due
		}
		if !chat.items.ValidDay(due) {
			return nil, pgx.ErrNoRows
		}
		var assignee pgtype.UUID
		if change.Assignee != "" && change.Assignee != "none" {
			person, err := uuid.Parse(change.Assignee)
			if err != nil {
				return nil, pgx.ErrNoRows
			}
			assignee = pgtype.UUID{Bytes: person, Valid: true}
			if err := slackAssignable(ctx, chat.inTx(actor.ID).People, key, assignee); err != nil {
				return nil, err
			}
		}
		count, err := chat.inTx(actor.ID).Edits.BulkEdit(ctx, key, id, change.Priority, change.Assignee != "", assignee, due)
		if chat.items.WrongDates(err) {
			return nil, ItemFieldError{"due", "The due date can't be before the start date."}
		}
		if err != nil {
			return nil, err
		}
		if count != 1 {
			return nil, pgx.ErrNoRows
		}
	}
	return chat.recorded(ctx, key, id)
}

func (chat Bot) recorded(ctx context.Context, key string, id uuid.UUID) ([]host.OwnChange, error) {
	return chat.inTx(chat.actor.ID).Edits.OwnChanges(ctx, key, id)
}

// refused turns an expected failure into a reply. Anything else is a real error and rolls everything back.
func refused(err error) (botReply, error) {
	var field ItemFieldError
	switch {
	case errors.As(err, &field):
		return botReply{Text: field.Message + " Nothing was changed."}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return botReply{Text: ErrItemNotAvailable.Error()}, nil
	}
	return botReply{}, err
}

func (chat Bot) applyChange(ctx context.Context, selection string, change botChange) (botReply, error) {
	key, id, err := chat.lock(ctx, selection)
	if err != nil {
		return refused(err)
	}
	var changes []host.OwnChange
	var refusal error
	err = chat.part(ctx, func(saving Bot) error {
		changes, refusal = saving.save(ctx, key, id, change)
		return refusal
	})
	if refusal != nil {
		return refused(refusal)
	}
	if err != nil {
		return botReply{}, err
	}
	if len(changes) == 0 {
		return chat.savedReply(ctx, selection, selection+" is already up to date.", "", nil)
	}
	lines, ids := botLines(changes, false)
	return chat.savedReply(ctx, selection, "Updated "+selection, strings.Join(lines, "\n"), ids)
}

// botLines shows each change as "Status: In Progress → Done", reversed for an undo.
func botLines(changes []host.OwnChange, reversed bool) ([]string, []int64) {
	var lines []string
	var ids []int64
	names := map[string]string{"state": "Status", "priority": "Priority", "label": "Label", "assignee": "Assignee", "due date": "Due date"}
	for _, change := range changes {
		from, to := change.OldLabel, change.NewLabel
		if reversed {
			from, to = to, from
		}
		for _, label := range []*string{&from, &to} {
			switch {
			case change.Field == "assignee" && *label == "":
				*label = "Unassigned"
			case change.Field == "due date":
				*label = Day(*label)
			case change.Field == "priority":
				*label = botPriority(*label)
			case change.Field == "label" && *label == "":
				*label = "None"
			}
		}
		lines, ids = append(lines, names[change.Field]+": "+from+" → "+to), append(ids, change.ID)
	}
	return lines, ids
}

func (chat Bot) applyComment(ctx context.Context, choice BotChoice) (botReply, error) {
	selection, text, files := choice.Item, choice.Text, choice.Files
	if text = strings.TrimSpace(text); text == "" || utf8.RuneCountInString(text) > 2000 {
		return botReply{Text: "Use up to 2,000 characters for a comment."}, nil
	}
	key, id, err := chat.lock(ctx, selection)
	if err != nil {
		return refused(err)
	}
	body, err := chat.kamText(ctx, key, text)
	if err != nil {
		return botReply{}, err
	}
	comment, err := chat.inTx(chat.actor.ID).Edits.Comment(ctx, key, id, body)
	if err != nil {
		return refused(err)
	}
	if err := choice.origin().save(ctx, chat.q(), comment); err != nil {
		return botReply{}, err
	}
	if err := chat.queueSlackFiles(ctx, chat.work, chat.actor.ID, id, comment, files); err != nil {
		return botReply{}, err
	}
	if text, err = chat.namePeople(ctx, text); err != nil {
		return botReply{}, err
	}
	text = support.Cut(text, 300)
	if len(files) > 0 {
		return chat.savedCard(ctx, selection, "Added your comment to "+selection+"."+FilesNote(files), "“"+text+"”", []int64{comment}, editCommentButton(selection, comment))
	}
	return chat.savedCard(ctx, selection, "Added your comment to "+selection, "“"+text+"”", []int64{comment}, editCommentButton(selection, comment))
}

func (chat Bot) savedReply(ctx context.Context, selection, text, detail string, activity []int64, extra ...support.H) (botReply, error) {
	return chat.savedCard(ctx, selection, text, detail, activity, Button(updateAction, selection, "Edit"), extra...)
}

// savedCard is the reply to a saved change: the item, with Undo while it may be undone, edit to change what was saved
// and Details.
func (chat Bot) savedCard(ctx context.Context, selection, text, detail string, activity []int64, edit support.H, extra ...support.H) (botReply, error) {
	item, err := chat.item(ctx, selection)
	if err != nil {
		return refused(err)
	}
	buttons := append(extra, edit, Button(detailsAction, selection, "Details"))
	if len(activity) > 0 {
		buttons = append([]support.H{BotButton("undo", "Undo", BotChoice{Item: selection, Activity: activity})}, buttons...)
	}
	reply := botReply{Text: text, Saved: true, Blocks: []support.H{textSection(text), chat.itemRow(selection, item.ID, item.Title, detail), chat.buttons(buttons...)}}
	if len(activity) > 0 {
		reply.Blocks = append(reply.Blocks, undoNote)
	}
	if detail != "" {
		reply.Text += ": " + strings.ReplaceAll(detail, "\n", ", ")
	}
	return reply, nil
}

// undoLimit is how long an Undo button works. Slack can't take the button away by itself, so a later press does.
const undoLimit = 5 * time.Minute

// Now is the time that undoLimit is measured by. Tests set it.
var Now = time.Now

var undoNote = kit.Note(fmt.Sprintf("Undo is available for %d minutes.", int(undoLimit.Minutes())))

func tooLateToUndo(at time.Time) bool { return Now().Sub(at) > undoLimit }

const undoTooLate = "This can no longer be undone. Edit the item instead."

func (chat Bot) undo(ctx context.Context, choice BotChoice) (botReply, error) {
	if len(choice.Activity) == 0 || len(choice.Activity) > 5 {
		return refused(pgx.ErrNoRows)
	}
	key, id, err := chat.lock(ctx, choice.Item)
	if err != nil {
		return refused(err)
	}
	var changes []host.OwnChange
	var reply botReply
	var replyErr error
	err = chat.part(ctx, func(saving Bot) error {
		var err error
		changes, err = saving.inTx(chat.actor.ID).Edits.Undo(ctx, key, id, choice.Activity, Now().Add(-undoLimit))
		if text, ok := undoRefusals[err]; ok {
			reply, replyErr = chat.savedReply(ctx, choice.Item, strings.ReplaceAll(text, "{item}", choice.Item), "", nil)
			return errAnswered
		}
		if blocked, ok := errors.AsType[*host.BlockedWork](err); ok {
			reply, replyErr = refused(ItemFieldError{"status", blocked.Error()})
			return errAnswered
		}
		switch {
		case errors.Is(err, host.ErrStatusGone):
			reply, replyErr = refused(ItemFieldError{"status", "That status is no longer available in this project."})
			return errAnswered
		case chat.items.WrongDates(err):
			reply, replyErr = refused(ItemFieldError{"due", "The due date can't be before the start date."})
			return errAnswered
		case err != nil:
			reply, replyErr = refused(err)
			return errAnswered
		}
		if changes[0].Field == "comment" {
			return nil
		}
		return saving.pilot.CountUse(ctx, saving.tx, "undone", "")
	})
	if errors.Is(err, errAnswered) {
		return reply, replyErr
	}
	if err != nil {
		return botReply{}, err
	}
	if changes[0].Field == "comment" {
		return chat.savedReply(ctx, choice.Item, "Removed your comment from "+choice.Item+".", "", nil)
	}
	lines, _ := botLines(changes, true)
	return chat.savedReply(ctx, choice.Item, "Undone", strings.Join(lines, "\n"), nil)
}

// undoRefusals are the replies to an undo that core refuses. {item} is the item's key.
var undoRefusals = map[error]string{
	host.ErrUndoneAlready: "This was already undone.",
	host.ErrNotTheirs:     "Only the person who made this change can undo it.",
	host.ErrNotUndoable:   "This can't be undone. Edit the item instead.",
	host.ErrUndoTooLate:   undoTooLate,
	host.ErrChangedSince:  "{item} has changed since then, so this can no longer be undone.",
}

func (chat Bot) create(ctx context.Context, choice BotChoice) (botReply, error) {
	actor := chat.actor
	if choice.Priority == "" {
		choice.Priority = "none"
	}
	if !chat.items.ValidProjectKey(choice.Project) || utf8.RuneCountInString(choice.Text) > 250 || utf8.RuneCountInString(choice.Details) > 3000 || slackTypeLabels[choice.Type] == "" || !chat.items.ValidPriority(choice.Priority) || !chat.items.ValidDay(&choice.Due) {
		return refused(pgx.ErrNoRows)
	}
	projects, err := chat.itemsAs(actor.ID).WritableProjects(ctx, choice.Project)
	if err != nil {
		return botReply{}, err
	}
	if len(projects) != 1 {
		return botReply{Text: ErrNoWritableProject.Error()}, nil
	}
	if len(choice.Labels) > 10 {
		return refused(pgx.ErrNoRows)
	}
	state, err := chat.choiceState(ctx, choice)
	if err != nil {
		return refused(err)
	}
	// A label or person that is no longer available leaves nothing half made.
	var number int64
	var reply botReply
	var replyErr error
	var synced *syncedThread
	err = chat.part(ctx, func(saving Bot) error {
		item, created, err := saving.inTx(actor.ID).Edits.AddItem(ctx, host.NewItem{Key: choice.Project, State: state.ID, Title: choice.Text, Classification: classificationKey(choice.Type)})
		if err != nil {
			return err
		}
		number = created
		if choice.Details != "" || choice.Priority != "none" || choice.Due != "" {
			description, err := saving.kamText(ctx, choice.Project, choice.Details)
			if err != nil {
				return err
			}
			if err := saving.inTx(actor.ID).Edits.EditItem(ctx, choice.Project, item,
				host.ItemEdit{Title: choice.Text, Description: &description, Priority: choice.Priority, Due: &choice.Due}); err != nil {
				return err
			}
		}
		for _, label := range choice.Labels {
			id, err := uuid.Parse(label)
			if err != nil {
				reply, replyErr = refused(pgx.ErrNoRows)
				return errAnswered
			}
			if err := saving.inTx(actor.ID).Edits.AddLabel(ctx, choice.Project, item, id); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					reply = botReply{Text: "One of those labels is no longer available. Nothing was created."}
					return errAnswered
				}
				return err
			}
		}
		if choice.Assignee != "" {
			if _, err := saving.save(ctx, choice.Project, item, botChange{Assignee: choice.Assignee}); err != nil {
				reply, replyErr = refused(err)
				return errAnswered
			}
		}
		if synced, err = saving.linkThread(ctx, item, fmt.Sprintf("%s-%d", choice.Project, created), choice); err != nil {
			return err
		}
		return saving.queueSlackFiles(ctx, saving.work, actor.ID, item, 0, choice.Files)
	})
	if errors.Is(err, errAnswered) {
		return reply, replyErr
	}
	if err != nil {
		return botReply{}, err
	}
	selection := fmt.Sprintf("%s-%d", choice.Project, number)
	text := "Created " + selection + "." + FilesNote(choice.Files)
	if choice.guesses != "" {
		text += " " + choice.guesses
	}
	reply, err = chat.createdReply(ctx, selection, text)
	reply.Synced = synced
	return reply, err
}

// createdReply shows new work as it was saved, so the card that offered it can't create it twice. Undo deletes it
// while nothing else has touched it.
func (chat Bot) createdReply(ctx context.Context, selection, text string) (botReply, error) {
	item, err := chat.item(ctx, selection)
	if err != nil {
		return refused(err)
	}
	key, number := chat.ParseWorkKey(selection)
	summary := slackContextSummary(key, number, item)
	detail := summary.fields()
	if item.Assignee != "" {
		detail = strings.TrimSpace(detail + "\nAssignee: " + item.Assignee)
	}
	reply, err := chat.savedReply(ctx, selection, text, detail, nil, BotButton("delete", "Undo", BotChoice{Item: selection}))
	if err != nil {
		return reply, err
	}
	reply.Text, reply.Blocks = text, append(reply.Blocks, undoNote)
	return reply, nil
}

func (chat Bot) deleteCreated(ctx context.Context, selection string) (botReply, error) {
	key, number := chat.ParseWorkKey(selection)
	if key == "" {
		return refused(pgx.ErrNoRows)
	}
	item, err := chat.item(ctx, selection)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return botReply{}, err
	}
	if err == nil && tooLateToUndo(item.CreatedAt) {
		return chat.savedReply(ctx, selection, undoTooLate, "", nil)
	}
	deleted, err := chat.inTx(chat.actor.ID).Edits.DeleteUntouched(ctx, key, number)
	if err != nil {
		return botReply{}, err
	}
	if deleted == 0 {
		if _, err := chat.item(ctx, selection); errors.Is(err, pgx.ErrNoRows) {
			return botReply{Text: selection + " was already removed, or you no longer have access to it."}, nil
		}
		return chat.savedReply(ctx, selection, "I left "+selection+" as it is. Only the person who created it can undo that, and only until something else changes it.", "", nil)
	}
	if err := chat.pilot.CountUse(ctx, chat.tx, "undone", ""); err != nil {
		return botReply{}, err
	}
	text := "Undone. " + selection + " was deleted."
	return botReply{Text: text, Saved: true, Blocks: []support.H{textSection(text)}}, nil
}

// linkThread syncs the thread of the choice to the item, and answers it when it was not synced to the item before:
// nil for a choice without a thread.
func (chat Bot) linkThread(ctx context.Context, item uuid.UUID, selection string, choice BotChoice) (*syncedThread, error) {
	source := ThreadSource{Channel: choice.Channel, Thread: choice.Thread}
	if !source.Valid() {
		return nil, nil
	}
	discussions := chat.inTx(chat.actor.ID).Discussions
	before, err := discussions.LinkedItems(ctx, source.place())
	if err != nil {
		return nil, err
	}
	// Core links the thread only for who may edit the item.
	if linked, err := discussions.Link(ctx, item, source.place(), false); err != nil || !linked {
		return nil, err
	}
	if slices.ContainsFunc(before, func(found host.Found) bool { return found.ID == item }) {
		return nil, nil
	}
	return &syncedThread{Item: selection, Source: source, Actor: chat.actor.ID}, nil
}

func (chat Bot) unlink(ctx context.Context, selection string, choice BotChoice) (botReply, error) {
	_, id, err := chat.lock(ctx, selection)
	if err != nil {
		return refused(err)
	}
	source := ThreadSource{Channel: choice.Channel, Thread: choice.Thread}
	removed, err := chat.inTx(chat.actor.ID).Discussions.Unlink(ctx, id, source.place())
	if err != nil {
		return botReply{}, err
	}
	if !removed {
		return chat.savedReply(ctx, selection, "This thread isn't synced to "+selection+".", "", nil)
	}
	return chat.savedReply(ctx, selection, "Stopped syncing this thread to "+selection+". "+product.Name+" won't post updates here.", "", nil,
		BotButton("link", "Sync again", BotChoice{Item: selection, Channel: choice.Channel, Thread: choice.Thread}))
}

func (chat Bot) click(ctx context.Context, action string, choice BotChoice) (botReply, error) {
	switch {
	case action == "apply" && choice.Change != nil:
		return chat.applyChange(ctx, choice.Item, *choice.Change)
	case action == "comment":
		return chat.applyComment(ctx, choice)
	case action == "undo":
		return chat.undo(ctx, choice)
	case action == "done":
		return chat.moveToDone(ctx, choice.Item)
	case action == "create":
		return chat.create(ctx, choice)
	case action == "delete":
		return chat.deleteCreated(ctx, choice.Item)
	case action == "link":
		_, id, err := chat.lock(ctx, choice.Item)
		if err != nil {
			return refused(err)
		}
		synced, err := chat.linkThread(ctx, id, choice.Item, choice)
		if err != nil {
			return botReply{}, err
		}
		reply, err := chat.savedReply(ctx, choice.Item, "Synced this thread to "+choice.Item+".", "", nil, BotButton("unlink", "Stop syncing", BotChoice{Item: choice.Item, Channel: choice.Channel, Thread: choice.Thread}))
		reply.Synced = synced
		return reply, err
	case action == "unlink":
		return chat.unlink(ctx, choice.Item, choice)
	}
	return refused(pgx.ErrNoRows)
}

// moveToDone moves an item to its project's first completed status, as one tap under a reminder about it.
func (chat Bot) moveToDone(ctx context.Context, selection string) (botReply, error) {
	key, _ := chat.ParseWorkKey(selection)
	if key == "" {
		return refused(pgx.ErrNoRows)
	}
	states, err := chat.itemsAs(chat.actor.ID).BoardStates(ctx, key)
	if err != nil {
		return refused(err)
	}
	for _, state := range states {
		if state.Group == "completed" {
			return chat.applyChange(ctx, selection, botChange{Status: state.ID.String()})
		}
	}
	return botReply{Text: key + " has no completed status. Choose one with Edit."}, nil
}

func (h Service) SaveBotClick(ctx context.Context, account slackAccount, timestamp, action string, choice BotChoice) (botReply, bool, error) {
	var reply botReply
	var taken, clicked bool
	err := h.plug.Host.InTx(ctx, func(work host.Tx) error {
		chat := h.NewBot(work, account)
		var err error
		chat.actor, err = h.senderInTx(ctx, work, account.TeamID, account.SlackUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			reply = botReply{Text: ErrLinkedActor.Error()}
			return errAnswered
		}
		if err != nil {
			return err
		}
		claimed, err := chat.q().ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: "pilot:" + account.SlackUserID + ":" + timestamp})
		if err != nil {
			return err
		}
		if claimed == 0 {
			taken = true
			return errAnswered
		}
		answer, err := chat.click(ctx, action, choice)
		if err != nil {
			return err
		}
		reply, clicked = answer, true
		return nil
	})
	switch {
	case errors.Is(err, errAnswered):
		return reply, taken, nil
	case err != nil && !clicked:
		return botReply{}, false, err
	}
	return reply, false, err
}

func (h Service) OpenBotForm(ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, trigger, action string, choice BotChoice) error {
	if action == "comment" {
		return h.OpenItemModalWith(ctx, settings, account, trigger, "comment", choice.Item, ThreadSource{}, FormStart{values: map[string]string{"comment": support.Cut(choice.Text, 2000)}, Files: choice.Files, origin: choice.origin()})
	}
	source := ThreadSource{Channel: choice.Channel, Thread: choice.Thread}
	if !source.Valid() {
		source = ThreadSource{}
	}
	values := map[string]string{"project": choice.Project, "priority": choice.Priority, "due": choice.Due, "description": support.Cut(choice.Details, 3000)}
	if keyName := classificationKey(choice.Type); choice.Project != "" && keyName != "" {
		actor, err := h.actor(ctx, account.TeamID, account.SlackUserID)
		if err != nil {
			return err
		}
		labels, err := h.as(actor).Items.Labels(ctx, choice.Project)
		if err != nil {
			return err
		}
		for _, l := range labels {
			if l.DefaultKey == keyName {
				values["labels_"+choice.Project] = l.ID.String()
			}
		}
	}
	if choice.Project != "" {
		for _, label := range choice.Labels {
			values["labels_"+choice.Project] = strings.Trim(values["labels_"+choice.Project]+","+label, ",")
		}
		values["assignee_"+choice.Project] = choice.Assignee
	}
	if choice.Project != "" && choice.Status != "" {
		values["status_"+choice.Project] = choice.Status
	} else if choice.Project != "" && choice.Group != "" {
		actor, err := h.actor(ctx, account.TeamID, account.SlackUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLinkedActor
		}
		if err != nil {
			return err
		}
		state, err := startingState(ctx, h.as(actor).Items, choice.Project, choice.Group)
		if err != nil {
			return err
		}
		values["status_"+choice.Project] = state.ID.String()
	}
	return h.OpenItemModalWith(ctx, settings, account, trigger, "create", choice.Text, source, FormStart{values: values, Files: choice.Files})
}
