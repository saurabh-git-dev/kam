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

// The action and callback IDs that start with pilot_ keep that name: messages already sent in Slack carry them.
const (
	PilotActionPrefix = "pilot_do:"
	slackButtonLimit  = 2000 // How much a Slack button can carry.
)

// pilotChange holds IDs and fixed values that were already matched. An assignee or due date of "none" clears the field.
// The bot accepts older story and epic intents as synonyms for feature requests (classificationKey).
type pilotChange struct {
	Status   string `json:"s,omitempty"`
	Priority string `json:"p,omitempty"`
	Type     string `json:"t,omitempty"`
	Assignee string `json:"a,omitempty"`
	Due      string `json:"u,omitempty"`
}

// PilotChoice travels in the button, so kam keeps no copy of messages that were never saved. Slack signs the click,
// and every value is checked again with the clicker's own access.
type PilotChoice struct {
	Item     string       `json:"i,omitempty"`
	Activity []int64      `json:"a,omitempty"`
	Change   *pilotChange `json:"c,omitempty"`
	Text     string       `json:"t,omitempty"`
	Details  string       `json:"d,omitempty"`
	Type     string       `json:"y,omitempty"`
	Priority string       `json:"q,omitempty"`
	Due      string       `json:"u,omitempty"`
	Group    string       `json:"g,omitempty"`
	Project  string       `json:"p,omitempty"`
	Channel  string       `json:"h,omitempty"`
	Thread   string       `json:"r,omitempty"`
	Cut      bool         `json:"z,omitempty"`
	Message  string       `json:"m,omitempty"`
	Files    []string     `json:"f,omitempty"`
	// New work from a thread names the messages to read again, because they do not fit in a button.
	Discussion *pilotThread `json:"k,omitempty"`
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

// PilotPickAction marks the menus on a create card. Choosing in one saves nothing: the card's state carries the choice
// to Create or Edit first, where every value is checked again with the clicker's access.
const PilotPickAction = PilotActionPrefix + "pick:"

// Pick takes what the person chose in the card's menus. A menu they never saw changes nothing.
func (choice *PilotChoice) Pick(state FormState) {
	if menu, ok := state.Values["pilot_pick_status"][PilotPickAction+"status"]; ok && menu.Selected.Value != "" {
		choice.Status = menu.Selected.Value
	}
	// Each label menu adds to the labels that already matched.
	for i := range 5 {
		kind := fmt.Sprintf("label_%d", i)
		if menu := state.Values["pilot_pick_"+kind][PilotPickAction+kind]; menu.Selected.Value != "" && !slices.Contains(choice.Labels, menu.Selected.Value) {
			choice.Labels = append(choice.Labels, menu.Selected.Value)
		}
	}
	if menu, ok := state.Values["pilot_pick_assignee"][PilotPickAction+"assignee"]; ok && menu.Selected.Value != "" {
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
	element := support.H{"type": "static_select", "action_id": PilotPickAction + kind, "placeholder": kit.Plain("Choose " + label), "options": options}
	var initial []support.H
	for _, option := range options {
		if slices.Contains(chosen, option["value"].(string)) {
			initial = append(initial, option)
		}
	}
	if len(initial) > 0 {
		element["initial_option"] = initial[0]
	}
	return support.H{"type": "actions", "block_id": "pilot_pick_" + kind, "elements": []support.H{element}}
}

func (choice PilotChoice) origin() slackOrigin {
	return slackOrigin{ThreadSource{Channel: choice.Channel, Thread: choice.Thread}, choice.Message}
}

func (choice PilotChoice) encode() string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(choice) // Strings and numbers always encode.
	return strings.TrimSpace(out.String())
}

// PilotButton shortens text that does not fit. The click then opens a form, instead of saving part of a message unseen.
func PilotButton(action, label string, choice PilotChoice) support.H {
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
	return Button(PilotActionPrefix+action, value, label)
}

func pilotPrimary(action, label string, choice PilotChoice) support.H {
	button := PilotButton(action, label, choice)
	button["style"] = "primary"
	return button
}

func pilotPriority(priority string) string {
	if label := slackPriorityLabels[priority]; label != "" {
		return label
	}
	return "No priority"
}

// begin opens a savepoint, so a refused change leaves nothing half saved while the reply is still recorded.
func (chat PilotChat) begin(ctx context.Context) (PilotChat, pgx.Tx, error) {
	tx, err := chat.tx.Begin(ctx)
	if err != nil {
		return chat, nil, err
	}
	saving := chat.NewPilotChat(tx, chat.Account)
	saving.actor = chat.actor
	return saving, tx, nil
}

func (chat PilotChat) lock(ctx context.Context, selection string) (string, uuid.UUID, error) {
	key, number := chat.ParseWorkKey(selection)
	if key == "" {
		return "", uuid.Nil, pgx.ErrNoRows
	}
	id, err := chat.items.WritableItem(ctx, chat.tx, chat.actor.ID, key, number)
	return key, id, err
}

func (chat PilotChat) save(ctx context.Context, key string, id uuid.UUID, change pilotChange) ([]host.OwnChange, error) {
	actor := chat.actor
	if change.Status != "" {
		state, err := uuid.Parse(change.Status)
		if err != nil {
			return nil, pgx.ErrNoRows
		}
		count, err := chat.edits.MoveItem(ctx, chat.tx, actor.ID, key, id, state, false)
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
		labels, err := chat.items.Labels(ctx, chat.tx, actor.ID, key)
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
		if err = chat.edits.AddLabel(ctx, chat.tx, actor.ID, key, id, labelID); err != nil {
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
			if err := chat.slackAssignable(ctx, chat.tx, key, actor.ID, assignee); err != nil {
				return nil, err
			}
		}
		count, err := chat.edits.BulkEdit(ctx, chat.tx, actor.ID, key, id, change.Priority, change.Assignee != "", assignee, due)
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
	return chat.recorded(ctx, key, id, []int64{})
}

func (chat PilotChat) recorded(ctx context.Context, key string, id uuid.UUID, activity []int64) ([]host.OwnChange, error) {
	return chat.edits.OwnChanges(ctx, chat.tx, chat.actor.ID, key, id, activity)
}

// refused turns an expected failure into a reply. Anything else is a real error and rolls everything back.
func refused(err error) (pilotReply, error) {
	var field ItemFieldError
	switch {
	case errors.As(err, &field):
		return pilotReply{Text: field.Message + " Nothing was changed."}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return pilotReply{Text: ErrItemNotAvailable.Error()}, nil
	}
	return pilotReply{}, err
}

func (chat PilotChat) applyChange(ctx context.Context, selection string, change pilotChange) (pilotReply, error) {
	key, id, err := chat.lock(ctx, selection)
	if err != nil {
		return refused(err)
	}
	saving, tx, err := chat.begin(ctx)
	if err != nil {
		return pilotReply{}, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	changes, err := saving.save(ctx, key, id, change)
	if err != nil {
		return refused(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return pilotReply{}, err
	}
	if len(changes) == 0 {
		return chat.savedReply(ctx, selection, selection+" is already up to date.", "", nil)
	}
	lines, ids := pilotLines(changes, false)
	return chat.savedReply(ctx, selection, "Updated "+selection, strings.Join(lines, "\n"), ids)
}

// pilotLines shows each change as "Status: In Progress → Done", reversed for an undo.
func pilotLines(changes []host.OwnChange, reversed bool) ([]string, []int64) {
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
				*label = pilotPriority(*label)
			case change.Field == "label" && *label == "":
				*label = "None"
			}
		}
		lines, ids = append(lines, names[change.Field]+": "+from+" → "+to), append(ids, change.ID)
	}
	return lines, ids
}

func (chat PilotChat) applyComment(ctx context.Context, choice PilotChoice) (pilotReply, error) {
	selection, text, files := choice.Item, choice.Text, choice.Files
	if text = strings.TrimSpace(text); text == "" || utf8.RuneCountInString(text) > 2000 {
		return pilotReply{Text: "Use up to 2,000 characters for a comment."}, nil
	}
	key, id, err := chat.lock(ctx, selection)
	if err != nil {
		return refused(err)
	}
	body, err := chat.kamText(ctx, key, text)
	if err != nil {
		return pilotReply{}, err
	}
	comment, err := chat.edits.Comment(ctx, chat.tx, chat.actor.ID, key, id, body)
	if err != nil {
		return refused(err)
	}
	if err := choice.origin().save(ctx, chat.q(), comment); err != nil {
		return pilotReply{}, err
	}
	if err := chat.queueSlackFiles(ctx, chat.tx, chat.actor.ID, id, comment, files); err != nil {
		return pilotReply{}, err
	}
	if text, err = chat.namePeople(ctx, text); err != nil {
		return pilotReply{}, err
	}
	text = support.Cut(text, 300)
	if len(files) > 0 {
		return chat.savedCard(ctx, selection, "Added your comment to "+selection+"."+FilesNote(files), "“"+text+"”", []int64{comment}, editCommentButton(selection, comment))
	}
	return chat.savedCard(ctx, selection, "Added your comment to "+selection, "“"+text+"”", []int64{comment}, editCommentButton(selection, comment))
}

func (chat PilotChat) savedReply(ctx context.Context, selection, text, detail string, activity []int64, extra ...support.H) (pilotReply, error) {
	return chat.savedCard(ctx, selection, text, detail, activity, Button("pilot_update", selection, "Edit"), extra...)
}

// savedCard is the reply to a saved change: the item, with Undo while it may be undone, edit to change what was saved
// and Details.
func (chat PilotChat) savedCard(ctx context.Context, selection, text, detail string, activity []int64, edit support.H, extra ...support.H) (pilotReply, error) {
	item, err := chat.item(ctx, selection)
	if err != nil {
		return refused(err)
	}
	buttons := append(extra, edit, Button("pilot_details", selection, "Details"))
	if len(activity) > 0 {
		buttons = append([]support.H{PilotButton("undo", "Undo", PilotChoice{Item: selection, Activity: activity})}, buttons...)
	}
	reply := pilotReply{Text: text, Saved: true, Blocks: []support.H{pilotText(text), chat.itemRow(selection, item.ID, item.Title, detail), chat.buttons(buttons...)}}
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

func (chat PilotChat) undo(ctx context.Context, choice PilotChoice) (pilotReply, error) {
	if len(choice.Activity) == 0 || len(choice.Activity) > 5 {
		return refused(pgx.ErrNoRows)
	}
	key, id, err := chat.lock(ctx, choice.Item)
	if err != nil {
		return refused(err)
	}
	changes, err := chat.recorded(ctx, key, id, choice.Activity)
	if err != nil {
		return pilotReply{}, err
	}
	if len(changes) != len(choice.Activity) {
		return chat.savedReply(ctx, choice.Item, "This was already undone.", "", nil)
	}
	if tooLateToUndo(changes[0].At) {
		return chat.savedReply(ctx, choice.Item, undoTooLate, "", nil)
	}
	if slices.ContainsFunc(changes, func(saved host.OwnChange) bool { return saved.ChangedSince || !saved.IsCurrent }) {
		return chat.savedReply(ctx, choice.Item, choice.Item+" has changed since then, so this can no longer be undone.", "", nil)
	}
	if changes[0].Field == "comment" {
		if err := chat.edits.DeleteOwnComment(ctx, chat.tx, chat.actor.ID, key, id, changes[0].ID); err != nil {
			return pilotReply{}, err
		}
		return chat.savedReply(ctx, choice.Item, "Removed your comment from "+choice.Item+".", "", nil)
	}
	var change pilotChange
	for _, saved := range changes {
		switch saved.Field {
		case "state":
			change.Status = saved.OldValue
		case "priority":
			change.Priority = saved.OldValue

		case "due date":
			if change.Due = saved.OldValue; change.Due == "" {
				change.Due = "none"
			}
		}
	}
	saving, tx, err := chat.begin(ctx)
	if err != nil {
		return pilotReply{}, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	// Undo only the memberships changed by this command. Other assignees stay intact.
	for _, saved := range changes {
		if saved.Field == "label" {
			labels, err := saving.items.Labels(ctx, saving.tx, chat.actor.ID, key)
			if err != nil {
				return pilotReply{}, err
			}
			for _, l := range labels {
				if l.Name == saved.NewValue {
					err = saving.edits.RemoveLabel(ctx, saving.tx, chat.actor.ID, key, id, l.ID)
					if err != nil {
						return refused(err)
					}
					break
				}
			}
			continue
		}
		if saved.Field != "assignee" {
			continue
		}
		for _, entry := range []struct {
			person   string
			selected bool
		}{{saved.NewValue, false}, {saved.OldValue, true}} {
			if entry.person == "" {
				continue
			}
			person, err := uuid.Parse(entry.person)
			if err != nil {
				return pilotReply{}, err
			}
			err = saving.edits.SetAssignee(ctx, saving.tx, chat.actor.ID, key, id, person, entry.selected)
			if err != nil {
				return refused(err)
			}
		}
	}
	recorded, err := saving.save(ctx, key, id, change)
	if err != nil {
		return refused(err)
	}
	reverted := []int64{}
	for _, row := range recorded {
		if !slices.Contains(choice.Activity, row.ID) {
			reverted = append(reverted, row.ID)
		}
	}
	if err := saving.edits.CancelUndone(ctx, saving.tx, choice.Activity, reverted); err != nil {
		return pilotReply{}, err
	}
	if err := saving.q().CancelUndoneThreadPosts(ctx, queries.CancelUndoneThreadPostsParams{Undone: choice.Activity, Reverted: reverted}); err != nil {
		return pilotReply{}, err
	}
	if err := saving.core.CountUse(ctx, saving.tx, "undone", ""); err != nil {
		return pilotReply{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return pilotReply{}, err
	}
	lines, _ := pilotLines(changes, true)
	return chat.savedReply(ctx, choice.Item, "Undone", strings.Join(lines, "\n"), nil)
}

func (chat PilotChat) create(ctx context.Context, choice PilotChoice) (pilotReply, error) {
	actor := chat.actor
	if choice.Priority == "" {
		choice.Priority = "none"
	}
	if !chat.items.ValidProjectKey(choice.Project) || utf8.RuneCountInString(choice.Text) > 250 || utf8.RuneCountInString(choice.Details) > 3000 || slackTypeLabels[choice.Type] == "" || !chat.items.ValidPriority(choice.Priority) || !chat.items.ValidDay(&choice.Due) {
		return refused(pgx.ErrNoRows)
	}
	projects, err := chat.items.WritableProjects(ctx, chat.tx, actor.ID, choice.Project)
	if err != nil {
		return pilotReply{}, err
	}
	if len(projects) != 1 {
		return pilotReply{Text: ErrNoWritableProject.Error()}, nil
	}
	if len(choice.Labels) > 10 {
		return refused(pgx.ErrNoRows)
	}
	state, err := chat.choiceState(ctx, choice)
	if err != nil {
		return refused(err)
	}
	// A label or person that is no longer available leaves nothing half made.
	saving, tx, err := chat.begin(ctx)
	if err != nil {
		return pilotReply{}, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	item, number, err := saving.edits.AddItem(ctx, saving.tx, actor.ID, host.NewItem{Key: choice.Project, State: state.ID, Title: choice.Text, Classification: classificationKey(choice.Type)})
	if err != nil {
		return pilotReply{}, err
	}
	if choice.Details != "" || choice.Priority != "none" || choice.Due != "" {
		description, err := saving.kamText(ctx, choice.Project, choice.Details)
		if err != nil {
			return pilotReply{}, err
		}
		if err := saving.edits.EditItem(ctx, saving.tx, actor.ID, choice.Project, item,
			host.ItemEdit{Title: choice.Text, Description: &description, Priority: choice.Priority, Due: &choice.Due}); err != nil {
			return pilotReply{}, err
		}
	}
	for _, label := range choice.Labels {
		id, err := uuid.Parse(label)
		if err != nil {
			return refused(pgx.ErrNoRows)
		}
		if err := saving.edits.AddLabel(ctx, saving.tx, actor.ID, choice.Project, item, id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return pilotReply{Text: "One of those labels is no longer available. Nothing was created."}, nil
			}
			return pilotReply{}, err
		}
	}
	if choice.Assignee != "" {
		if _, err := saving.save(ctx, choice.Project, item, pilotChange{Assignee: choice.Assignee}); err != nil {
			return refused(err)
		}
	}
	if err := saving.linkThread(ctx, item, choice); err != nil {
		return pilotReply{}, err
	}
	if err := saving.queueSlackFiles(ctx, saving.tx, actor.ID, item, 0, choice.Files); err != nil {
		return pilotReply{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return pilotReply{}, err
	}
	selection := fmt.Sprintf("%s-%d", choice.Project, number)
	text := "Created " + selection + "." + FilesNote(choice.Files)
	if choice.guesses != "" {
		text += " " + choice.guesses
	}
	return chat.createdReply(ctx, selection, text)
}

// createdReply shows new work as it was saved, so the card that offered it can't create it twice. Undo deletes it
// while nothing else has touched it.
func (chat PilotChat) createdReply(ctx context.Context, selection, text string) (pilotReply, error) {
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
	reply, err := chat.savedReply(ctx, selection, text, detail, nil, PilotButton("delete", "Undo", PilotChoice{Item: selection}))
	if err != nil {
		return reply, err
	}
	reply.Text, reply.Blocks = text, append(reply.Blocks, undoNote)
	return reply, nil
}

func (chat PilotChat) deleteCreated(ctx context.Context, selection string) (pilotReply, error) {
	key, number := chat.ParseWorkKey(selection)
	if key == "" {
		return refused(pgx.ErrNoRows)
	}
	item, err := chat.item(ctx, selection)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return pilotReply{}, err
	}
	if err == nil && tooLateToUndo(item.CreatedAt) {
		return chat.savedReply(ctx, selection, undoTooLate, "", nil)
	}
	deleted, err := chat.edits.DeleteUntouched(ctx, chat.tx, chat.actor.ID, key, number)
	if err != nil {
		return pilotReply{}, err
	}
	if deleted == 0 {
		if _, err := chat.item(ctx, selection); errors.Is(err, pgx.ErrNoRows) {
			return pilotReply{Text: selection + " was already removed, or you no longer have access to it."}, nil
		}
		return chat.savedReply(ctx, selection, "I left "+selection+" as it is. Only the person who created it can undo that, and only until something else changes it.", "", nil)
	}
	if err := chat.core.CountUse(ctx, chat.tx, "undone", ""); err != nil {
		return pilotReply{}, err
	}
	text := "Undone. " + selection + " was deleted."
	return pilotReply{Text: text, Saved: true, Blocks: []support.H{pilotText(text)}}, nil
}

func (chat PilotChat) linkThread(ctx context.Context, item uuid.UUID, choice PilotChoice) error {
	source := ThreadSource{Channel: choice.Channel, Thread: choice.Thread}
	if !source.Valid() {
		return nil
	}
	// The thread is linked only for who may edit the item.
	if can, err := chat.items.CanEdit(ctx, chat.tx, chat.actor.ID, item); err != nil || !can {
		return err
	}
	return chat.q().LinkSlackItemThread(ctx, queries.LinkSlackItemThreadParams{TeamID: chat.Account.TeamID, Actor: chat.actor.ID, ItemID: item, ChannelID: source.Channel, ThreadTs: source.Thread})
}

func (chat PilotChat) unlink(ctx context.Context, selection string, choice PilotChoice) (pilotReply, error) {
	_, id, err := chat.lock(ctx, selection)
	if err != nil {
		return refused(err)
	}
	removed, err := chat.q().UnlinkSlackItemThread(ctx, queries.UnlinkSlackItemThreadParams{ItemID: id, ChannelID: choice.Channel, ThreadTs: choice.Thread})
	if err != nil {
		return pilotReply{}, err
	}
	if removed == 0 {
		return chat.savedReply(ctx, selection, "This thread isn't linked to "+selection+".", "", nil)
	}
	return chat.savedReply(ctx, selection, "Unlinked this thread from "+selection+". "+product.Name+" won't post updates here.", "", nil,
		PilotButton("link", "Link again", PilotChoice{Item: selection, Channel: choice.Channel, Thread: choice.Thread}))
}

func (chat PilotChat) click(ctx context.Context, action string, choice PilotChoice) (pilotReply, error) {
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
		if err := chat.linkThread(ctx, id, choice); err != nil {
			return pilotReply{}, err
		}
		return chat.savedReply(ctx, choice.Item, "Linked this thread to "+choice.Item+".", "", nil, PilotButton("unlink", "Unlink", PilotChoice{Item: choice.Item, Channel: choice.Channel, Thread: choice.Thread}))
	case action == "unlink":
		return chat.unlink(ctx, choice.Item, choice)
	}
	return refused(pgx.ErrNoRows)
}

// moveToDone moves an item to its project's first completed status, as one tap under a reminder about it.
func (chat PilotChat) moveToDone(ctx context.Context, selection string) (pilotReply, error) {
	key, _ := chat.ParseWorkKey(selection)
	if key == "" {
		return refused(pgx.ErrNoRows)
	}
	states, err := chat.items.BoardStates(ctx, chat.tx, chat.actor.ID, key)
	if err != nil {
		return refused(err)
	}
	for _, state := range states {
		if state.Group == "completed" {
			return chat.applyChange(ctx, selection, pilotChange{Status: state.ID.String()})
		}
	}
	return pilotReply{Text: key + " has no completed status. Choose one with Edit."}, nil
}

func (h Hub) SavePilotClick(ctx context.Context, account slackAccount, timestamp, action string, choice PilotChoice) (pilotReply, bool, error) {
	tx, err := h.BeginChange(ctx)
	if err != nil {
		return pilotReply{}, false, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	chat := h.NewPilotChat(tx, account)
	chat.actor, err = h.sender(ctx, tx, account.TeamID, account.SlackUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return pilotReply{Text: ErrLinkedActor.Error()}, false, nil
	}
	if err != nil {
		return pilotReply{}, false, err
	}
	claimed, err := chat.q().ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: "pilot:" + account.SlackUserID + ":" + timestamp})
	if err != nil || claimed == 0 {
		return pilotReply{}, err == nil, err
	}
	reply, err := chat.click(ctx, action, choice)
	if err != nil {
		return pilotReply{}, false, err
	}
	return reply, false, tx.Commit(ctx)
}

func (h Hub) OpenPilotForm(ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, trigger, action string, choice PilotChoice) error {
	if action == "comment" {
		return h.OpenItemModalWith(ctx, settings, account, trigger, "comment", choice.Item, ThreadSource{}, FormStart{values: map[string]string{"comment": support.Cut(choice.Text, 2000)}, Files: choice.Files, origin: choice.origin()})
	}
	source := ThreadSource{Channel: choice.Channel, Thread: choice.Thread}
	if !source.Valid() {
		source = ThreadSource{}
	}
	values := map[string]string{"project": choice.Project, "priority": choice.Priority, "due": choice.Due, "description": support.Cut(choice.Details, 3000)}
	if keyName := classificationKey(choice.Type); choice.Project != "" && keyName != "" {
		actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
		if err != nil {
			return err
		}
		labels, err := h.items.Labels(ctx, nil, actor, choice.Project)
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
		actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLinkedActor
		}
		if err != nil {
			return err
		}
		state, err := h.startingState(ctx, nil, choice.Project, choice.Group, actor)
		if err != nil {
			return err
		}
		values["status_"+choice.Project] = state.ID.String()
	}
	return h.OpenItemModalWith(ctx, settings, account, trigger, "create", choice.Text, source, FormStart{values: values, Files: choice.Files})
}
