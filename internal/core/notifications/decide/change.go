// Package decide holds the decisions of the notification pipeline, apart from storage: which event a change is for a
// person, which rule of a channel takes it, and when it goes out. Each function is pure and takes the clock and the
// time zone it needs, so the rules are tested without a database.
package decide

import (
	"slices"

	"github.com/google/uuid"
)

// Change is a row of item_activities as the rules read it.
type Change struct {
	ID       int64
	Item     uuid.UUID
	Actor    uuid.UUID
	Field    string
	Old, New string
	Via      string
	Mentions []uuid.UUID
}

// Ties are how a person stands to the changed item, read from the database before deciding.
type Ties struct {
	Assigned bool
	// Watching: the person follows the item, as an assignee or a watcher, and has not stopped watching it.
	Watching bool
	Created  bool
	// InThread: the change is a comment in a thread where the person wrote.
	InThread bool
}

// Notifies tells whether a change tells anyone at all. Reminders tell their people themselves; code links, deleted and
// restored comments tell nobody, nor does what an import or a restore writes. An edited comment tells only the people
// it newly mentions.
func Notifies(c Change) bool {
	return !slices.Contains([]string{"reminder", "code", "comment deleted", "comment restored"}, c.Field) &&
		(c.Field != "comment edited" || len(c.Mentions) > 0) && c.Via != "import" && c.Via != "restore"
}

// Dissolved tells whether the change only says that the item left a module or cycle that was deleted: that is in the
// item's history, and nobody is told of each item.
func Dissolved(c Change, groupExists bool) bool {
	return (c.Field == "module" || c.Field == "cycle") && c.New == "" && c.Old != "" && !groupExists
}

var plainKinds = []string{
	"comment", "state", "priority", "start date", "due date", "label", "title", "description", "cycle", "module",
	"archive", "snooze", "reaction",
}

// Kind is what the change is to the person, before their ties to the item are known.
func Kind(c Change, person uuid.UUID) string {
	assigning := c.Field == "assignee" || c.Field == "also assigned"
	switch {
	case slices.Contains(c.Mentions, person):
		return "mention"
	case c.Field == "created" || assigning && c.New == person.String():
		return "assignment"
	case assigning:
		return "assignee"
	case c.Field == "blocked":
		return "unblocked"
	case c.Field == "reminder" && c.New == "overdue":
		return "overdue_reminder"
	case c.Field == "reminder":
		return "due_reminder"
	case slices.Contains(plainKinds, c.Field):
		return c.Field
	}
	return "other"
}

// Event is what a rule counts: a mention split by whether the person watches the item, and a comment in their thread
// a reply.
func Event(c Change, person uuid.UUID, ties Ties) string {
	kind := Kind(c, person)
	switch {
	case kind == "mention" && ties.Watching:
		return "mention watched"
	case kind == "mention":
		return "mention unwatched"
	case kind == "comment" && ties.InThread:
		return "reply"
	}
	return kind
}

// Relations are the person's ties that a rule can ask for. Someone the change assigns counts as assigned already.
func Relations(c Change, person uuid.UUID, ties Ties) []string {
	var out []string
	if ties.Assigned || (c.Field == "assignee" || c.Field == "also assigned") && c.New == person.String() {
		out = append(out, "assigned")
	}
	if ties.Watching {
		out = append(out, "watching")
	}
	if slices.Contains(c.Mentions, person) {
		out = append(out, "mentioned")
	}
	if ties.Created {
		out = append(out, "created")
	}
	return out
}

// AsReaction is the change an inbox note of a reaction is weighed as: a reaction, by whoever made it, mentioning nobody.
func AsReaction(c Change, by uuid.UUID) Change {
	c.Field, c.Mentions, c.Actor = "reaction", nil, by
	return c
}

// Receives tells whether a person gets an inbox entry at all: a machine does not, except a bot that was mentioned.
func Receives(machine, bot, mentioned bool) bool {
	return !machine || bot && mentioned
}

// AddedMentions are the people an edit mentions that it did not before.
func AddedMentions(before, after []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, one := range after {
		if !slices.Contains(before, one) {
			out = append(out, one)
		}
	}
	return out
}

// WebhookEvent is the event a webhook subscribes to for a change.
func WebhookEvent(field string) string {
	switch field {
	case "created":
		return "item.created"
	case "comment":
		return "comment.created"
	}
	return "item.changed"
}
