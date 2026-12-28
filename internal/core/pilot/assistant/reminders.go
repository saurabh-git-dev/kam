package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	asked "kam/internal/contracts/assistant"
	"kam/internal/core/reminders"
	"kam/internal/platform/product"

	"github.com/google/uuid"
)

const scheduleHelp = `The schedule as JSON. kind is once, day, week or month. at is the local time HH:MM, or for once a local date and time such as 2027-01-10T09:00. every repeats every N days, weeks or months and then needs start, a date that runs are counted from. days for week are 0-6, 0 being Sunday; for month 1 to 31, or -1 to -31 counted back from the month's end, so -1 is the last day and -6 five days before it. Examples:
{"kind":"week","days":[1,2,3,4,5],"at":"09:00"} weekdays at 09:00
{"kind":"day","every":5,"start":"2027-01-01","at":"09:00"} every 5 days
{"kind":"month","days":[10,-1],"at":"18:00"} on the 10th and the last day
{"kind":"month","every":3,"days":[-6],"start":"2027-01-01","at":"09:00"} every 3 months, 5 days before the end
{"kind":"once","at":"2027-01-10T09:00"} once`

const postHereHelp = `Post it in the chat channel where the person asked, for everyone there and mentioning them, instead of only to them directly. Set it when they say "remind us", "remind here" or "remind the team", when they name someone else ("remind @Alex"), and when they ask in a channel without saying "me". "Remind me" goes only to them directly: leave it out. To show it here to them alone, set only_me too. It works only when they asked in a chat channel or thread that ` + product.Name + `'s bot is in; in ` + product.Name + `, over MCP and in a direct message it is refused. In edit_reminder, false sends it only to them again`

const inThreadHelp = `Only with post_here: posts it as a reply in the thread where they asked instead of in the channel itself, which is the usual place. Set it only when their words ask for the thread, such as "in this thread", "reply here" or "under this message"; "remind us here" or "in this channel" means the channel`

const onlyMeHelp = `Only with post_here: shows it in the channel or thread where they asked to the person alone, instead of for everyone there. Set it when their words ask for it here but just for them, such as "here but only visible to me", "here, just for me" or "in this channel, only me". In edit_reminder, give post_here with it, as for a new place`

const mentionOthersHelp = "Only with post_here: the names of others the post mentions, as the message wrote them, such as Alex Guest. The person is always mentioned"

const channelsHelp = "Where it goes besides the inbox, by channel key only. In a chat, the context lists the keys under reminder channels, with the other words people use for each. Leave it out for the person's default reminder channels; the inbox is always included. When a channel can't reach the person, nothing is saved and the error says why and what can go instead: tell them in one sentence and ask which they want; never save it elsewhere unasked"

func reminderFields() map[string]any {
	return map[string]any{
		"title":       text("A short title, up to 120 characters. With item, leave it out to name it after the item"),
		"body":        text("For a note, its Markdown text. For pilot, what Pilot should do at each run, such as: list my overdue work items"),
		"projects":    texts("For pilot only: keys of the projects it looks at. Leave out for every project the person can open"),
		"schedule":    map[string]any{"type": "object", "description": scheduleHelp},
		"time_zone":   text("An IANA time zone such as Europe/Berlin. Leave out to follow the person's own"),
		"ends_on":     text("The last date it runs, such as 2027-06-30. Leave out for no end"),
		"channels":    texts(channelsHelp),
		"item":        text("The key of the work item it is about, such as ATL-42. With no title, the item names it. An empty text takes it off"),
		"post_here":   flag(postHereHelp),
		"mention":     texts(mentionOthersHelp),
		"in_thread":   flag(inThreadHelp),
		"only_me":     flag(onlyMeHelp),
		"other_items": texts("When you guessed which work item it is about, up to 3 others you considered, by key, so the person can switch with one tap"),
	}
}

var listReminders = Tool{Name: "list_reminders", Description: "List the person's own reminders: kind, title, schedule, next and last run, and whether it is paused. removed lists those removed in the last 90 days, which can be restored.",
	Properties: map[string]any{"removed": flag("List removed reminders instead")}, run: readReminders}

// reminderChanges act on the person's own reminders at once, in Pilot as over MCP.
var reminderChanges = func() []Tool {
	create := reminderFields()
	create["kind"] = choice("note sends the text as it is; pilot asks Pilot the text at each run and sends its answer", "note", "pilot")
	create["paused"] = flag("Make it paused")
	edit := reminderFields()
	edit["id"] = text("The reminder's ID, from list_reminders")
	edit["paused"] = flag("Pause it, or turn it on again with false")
	id := map[string]any{"id": text("The reminder's ID, from list_reminders")}
	return []Tool{
		{Name: "create_reminder", Description: "Create a reminder for the person themselves. It is saved at once and goes to their inbox, and to the channels given, on its schedule. A pilot reminder runs as them, with their access at the time, and counts against their AI allowance. After saving, say where it goes: to the person directly, posted here for everyone, or here for the person alone; not where the reminder is shown under your text.",
			Properties: create, Required: []string{"kind", "body", "schedule"}, run: createReminder},
		{Name: "edit_reminder", Description: "Change one of the person's own reminders. Give only the fields that change; the kind stays. An empty channels list means the person's default reminder channels.",
			Properties: edit, Required: []string{"id"}, run: editReminder},
		{Name: "remove_reminder", Description: "Remove one of the person's own reminders. It stops at once and can be restored for 90 days.",
			Properties: id, Required: []string{"id"}, run: removeReminder},
		{Name: "restore_reminder", Description: "Restore a removed reminder of the person's. It runs again from its next time.",
			Properties: id, Required: []string{"id"}, run: restoreReminder},
	}
}()

// ReminderChanges are the reminder tools that change something, with the right an agent needs for them.
var ReminderChanges = func() []Change {
	var out []Change
	for _, one := range reminderChanges {
		out = append(out, Change{Tool: one, Right: "reminders.write", Overwrites: one.Name != "create_reminder"})
	}
	return out
}()

// reminderBook is what the reminder tools may use: only the person's own reminders, as their role allows. Shared answers
// never read them, and a scheduled run only lists them.
func reminderBook(ctx context.Context, t Tools, who Caller, changes bool) (*reminders.Service, error) {
	switch {
	case t.Reminders == nil:
		return nil, errors.New("no reminders service")
	case who.Shared:
		return nil, inputError("Reminders are private. Ask about them in a private chat with Pilot.")
	case changes && who.Scheduled:
		return nil, inputError("A reminder's own run cannot create, change or remove reminders.")
	}
	permission := "reminders.read"
	if changes {
		permission = "reminders.write"
	}
	if may, err := t.Reminders.May(ctx, who.Person, permission); err != nil || !may {
		if err == nil {
			err = inputError("The person's role does not allow this with reminders.")
		}
		return nil, err
	}
	return t.Reminders, nil
}

func reminderError(err error) error {
	var refusal reminders.Refusal
	switch {
	case errors.Is(err, reminders.ErrNotFound):
		return ErrNotFound
	case errors.As(err, &refusal):
		return inputError(refusal.Detail)
	}
	return err
}

func reminderID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return id, ErrNotFound
	}
	return id, nil
}

func readReminders(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Removed bool `json:"removed"`
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	book, err := reminderBook(ctx, t, who, false)
	if err != nil {
		return "", err
	}
	list, err := book.List(ctx, who.Person, input.Removed)
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		if input.Removed {
			return "No reminders were removed in the last 90 days.", nil
		}
		return "The person has no reminders.", nil
	}
	var out strings.Builder
	for _, r := range list {
		out.WriteString(reminderLine(r, who.Address))
	}
	return out.String(), nil
}

func reminderLine(r reminders.Reminder, address string) string {
	schedule, _ := json.Marshal(r.Schedule)
	var b strings.Builder
	zone, now := zoneOf(r.Zone), time.Now()
	fmt.Fprintf(&b, "%s · %s · %s\n  Schedule: %s %s, in %s", r.ID, r.Kind, line(r.Title), r.Schedule.Repeat(), schedule, r.Zone)
	if r.EndsOn != "" {
		b.WriteString(", until " + r.EndsOn)
	}
	switch {
	case r.DeletedAt.Valid:
		b.WriteString("\n  Removed " + r.DeletedAt.Time.UTC().Format(time.RFC3339))
	case r.Paused:
		b.WriteString("\n  Paused")
	case r.NextAt.Valid:
		b.WriteString("\n  Next run: " + reminders.When(r.NextAt.Time, now, zone))
	default:
		b.WriteString("\n  No more runs")
	}
	if r.LastAt.Valid {
		fmt.Fprintf(&b, "\n  Last run: %s, %s", reminders.When(r.LastAt.Time, now, zone), r.LastStatus)
		if r.LastReason != "" {
			b.WriteString(": " + line(r.LastReason))
		}
	}
	if len(r.Projects) > 0 {
		b.WriteString("\n  Projects: " + strings.Join(r.Projects, ", "))
	}
	if len(r.Channels) > 0 {
		b.WriteString("\n  Channels: inbox, " + strings.Join(r.Channels, ", "))
	}
	if len(r.Places) == 0 {
		b.WriteString("\n  Goes to the person alone")
	}
	for _, kind := range slices.Sorted(maps.Keys(r.Places)) {
		if place := r.Places[kind]; place.OnlyMe {
			b.WriteString("\n  Shown only to the person in " + place.Name)
			if place.Fades {
				b.WriteString(", gone when the app reloads")
			}
		} else {
			b.WriteString("\n  Posted for everyone in " + place.Name + ", mentioning the person")
		}
	}
	if r.Item != "" {
		b.WriteString("\n  About " + r.Item)
	}
	b.WriteString("\n  Text: " + line(r.Body))
	if address != "" {
		b.WriteString("\n  " + address + "/reminders")
	}
	return b.String() + "\n"
}

// did tells the surface of a reminder made or changed, with the other items Pilot considered, that the person can read.
func (c Caller) did(r reminders.Reminder, others []string) {
	if c.Did == nil {
		return
	}
	// The buttons go where it was asked, so they follow the place there.
	place, posted := r.Places[c.Here.Kind]
	action := asked.Action{Reminder: r.ID, Once: r.Schedule.Kind == "once", Posted: posted, OnlyMe: place.OnlyMe, Item: r.Item}
	for _, key := range others {
		key = strings.ToUpper(strings.TrimSpace(key))
		if itemKey.MatchString(key) && key != r.Item && !slices.Contains(action.Others, key) && len(action.Others) < 3 {
			action.Others = append(action.Others, key)
		}
	}
	c.Did(action)
}

func zoneOf(name string) *time.Location {
	if zone, err := time.LoadLocation(name); err == nil {
		return zone
	}
	return time.UTC
}

type reminderInput struct {
	ID       string           `json:"id"`
	Kind     string           `json:"kind"`
	Title    *string          `json:"title"`
	Body     *string          `json:"body"`
	Projects *[]string        `json:"projects"`
	Schedule *json.RawMessage `json:"schedule"`
	TimeZone *string          `json:"time_zone"`
	EndsOn   *string          `json:"ends_on"`
	Channels *[]string        `json:"channels"`
	Paused   *bool            `json:"paused"`
	Item     *string          `json:"item"`
	PostHere *bool            `json:"post_here"`
	Mention  *[]string        `json:"mention"`
	InThread *bool            `json:"in_thread"`
	OnlyMe   *bool            `json:"only_me"`
	Others   []string         `json:"other_items"`
}

func (in reminderInput) change(who Caller) (reminders.Change, error) {
	ch := reminders.Change{Title: in.Title, Body: in.Body, Projects: in.Projects, TimeZone: in.TimeZone, EndsOn: in.EndsOn, Channels: in.Channels,
		Paused: in.Paused, Item: in.Item}
	if in.Mention != nil && (in.PostHere == nil || !*in.PostHere) {
		return ch, inputError("mention goes with post_here: true.")
	}
	if in.InThread != nil && *in.InThread && (in.PostHere == nil || !*in.PostHere) {
		return ch, inputError("in_thread goes with post_here: true.")
	}
	if in.OnlyMe != nil && *in.OnlyMe && (in.PostHere == nil || !*in.PostHere) {
		return ch, inputError("only_me goes with post_here: true.")
	}
	if in.OnlyMe != nil && *in.OnlyMe && in.Mention != nil {
		return ch, inputError("A reminder shown only to the person mentions nobody: leave mention out.")
	}
	if in.PostHere != nil {
		places := map[string]json.RawMessage{}
		if *in.PostHere {
			if who.Here.Kind == "" {
				return ch, inputError("Nothing can be posted where the person asked: only a chat channel or thread that " + product.Name + "'s bot is in takes a reminder for everyone, not " + product.Name + " itself, MCP or a direct message. Leave post_here out, so it goes to the person alone, and tell them so.")
			}
			if !value(in.OnlyMe) && who.Private.Carries(value(in.Title)+"\n"+value(in.Body)) {
				return ch, inputError("This reminder is posted for everyone there, and its text repeats what was said in a private place. Write it only with what the person said in this request, or show it to them alone with only_me.")
			}
			places[who.Here.Kind] = reminders.PostedAt(who.Here.Place, value(in.Mention), value(in.InThread), value(in.OnlyMe))
		}
		ch.Places = &places
	}
	if in.Schedule != nil {
		schedule, err := reminders.ParseSchedule(*in.Schedule)
		if err != nil {
			return ch, inputError(err.Error())
		}
		ch.Schedule = &schedule
	}
	return ch, nil
}

func value[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return v
}

func createReminder(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input reminderInput
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	book, err := reminderBook(ctx, t, who, true)
	if err != nil {
		return "", err
	}
	if input.ID != "" {
		return "", inputError("A new reminder has no id. Use edit_reminder to change one.")
	}
	ch, err := input.change(who)
	if err != nil {
		return "", err
	}
	if ch.Schedule == nil {
		return "", inputError("schedule is needed.")
	}
	r, err := book.Create(ctx, who.Person, reminders.Input{Kind: input.Kind, Title: value(ch.Title), Body: value(ch.Body), Projects: value(ch.Projects),
		Schedule: *ch.Schedule, TimeZone: value(ch.TimeZone), EndsOn: value(ch.EndsOn), Channels: value(ch.Channels), Paused: value(ch.Paused), Via: who.Via,
		Item: value(ch.Item), Places: value(ch.Places)})
	if err != nil {
		return "", reminderError(err)
	}
	who.did(r, input.Others)
	return "Created the reminder:\n" + reminderLine(r, who.Address), nil
}

func editReminder(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input reminderInput
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	book, err := reminderBook(ctx, t, who, true)
	if err != nil {
		return "", err
	}
	if input.Kind != "" {
		return "", inputError("The kind of a reminder stays as it was made. Remove it and create another instead.")
	}
	id, err := reminderID(input.ID)
	if err != nil {
		return "", err
	}
	ch, err := input.change(who)
	if err != nil {
		return "", err
	}
	r, err := book.Edit(ctx, who.Person, id, ch)
	if err != nil {
		return "", reminderError(err)
	}
	who.did(r, input.Others)
	return "Changed the reminder:\n" + reminderLine(r, who.Address), nil
}

func removeReminder(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	return oneReminder(ctx, t, who, raw, "Removed the reminder. It can be restored for 90 days:\n", (*reminders.Service).Remove)
}

func restoreReminder(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	return oneReminder(ctx, t, who, raw, "Restored the reminder:\n", (*reminders.Service).Restore)
}

func oneReminder(ctx context.Context, t Tools, who Caller, raw json.RawMessage, done string,
	act func(*reminders.Service, context.Context, uuid.UUID, uuid.UUID) (reminders.Reminder, error)) (string, error) {
	var input struct {
		ID string `json:"id"`
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	book, err := reminderBook(ctx, t, who, true)
	if err != nil {
		return "", err
	}
	id, err := reminderID(input.ID)
	if err != nil {
		return "", err
	}
	r, err := act(book, ctx, who.Person, id)
	if err != nil {
		return "", reminderError(err)
	}
	return done + reminderLine(r, who.Address), nil
}
