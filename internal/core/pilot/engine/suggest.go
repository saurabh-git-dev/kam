package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
)

const MaxSuggestions = 20

const maxTitle = 250

// Field is one value of a work item, before and after. Assignees and labels are one field for each person or label:
// adding has no old value, removing has no new one. Old and New are stored values, so an ID for a status or a person.
type Field struct {
	Name    string `json:"name"`
	Old     string `json:"old"`
	New     string `json:"new"`
	OldText string `json:"oldText,omitempty"`
	NewText string `json:"newText,omitempty"`
	// Optional fields are only saved when the person ticks them.
	Optional bool `json:"optional,omitempty"`
	// File is where a file to attach is. Its New is the file's ID, and once applied the ID of the copy.
	File *FileFrom `json:"file,omitempty"`
	// ReplyTo is the comment that a new comment answers. Only agents give it, and theirs are saved at once.
	ReplyTo *int64 `json:"-"`
	// Relation is how the item is linked to the one in New, or was linked to the one in Old.
	Relation string `json:"relation,omitempty" enum:"blocks,blocked_by,implements,implemented_by,related,duplicate,duplicate_of"`
	// Need is which of the suggestion's Needs makes the work item that goes in New, while a parent or a relation has none.
	Need int `json:"need,omitempty"`
}

func (f Field) Several() bool { return f.Name == "assignee" || f.Name == "label" }

func (f Field) Reverse() Field {
	return Field{Name: f.Name, Old: f.New, New: f.Old, OldText: f.NewText, NewText: f.OldText, Optional: f.Optional, File: f.File, Relation: f.Relation}
}

type Suggestion struct {
	Project string
	Item    pgtype.UUID
	Fields  []Field
	// Needs are the earlier suggestions of the same list that this one takes something from, by position. A parent
	// or a relation with no value takes the work item that one of them creates.
	Needs []int
	// Reason is why the person is asked, such as a similar open work item.
	Reason string
}

// manyAtOnce is the number of work items above which a change always asks the person first.
const manyAtOnce = 3

// cardShows keeps the answer from saying again what the card under it shows.
const cardShows = " The card shows every detail, says that nothing is saved yet and has its own buttons. Write nothing about it in your answer: not what it holds, not that you prepared it, not why it waits for them, not that you found nothing similar, and not where or how to apply it. Add one short sentence only for what the card can't show, such as work that looks the same."

const doHelp = "Always say it. true does it now instead of showing a card: in a project where the context says you may act, when the person named the work item or the project and what to change or create, or reported how the work goes (then their words are the comment, and what you add goes in optional). false shows a card: in any other project, when you chose the work item or the project among several, when you made up a value they did not give such as an owner or a due date, when open work that looks the same exists, or when something you remember for them asks you to confirm first"

// Kind is the kind of action that the suggestion becomes.
func (s Suggestion) Kind() string {
	if !s.Item.Valid {
		return "create_item"
	}
	if !slices.ContainsFunc(s.Fields, func(f Field) bool { return f.Name != "comment" && f.Name != "file" }) {
		return "comment"
	}
	return "update_item"
}

func Values(item queries.ItemToChangeRow) map[string]string {
	id := func(id pgtype.UUID) string {
		if !id.Valid {
			return ""
		}
		return uuid.UUID(id.Bytes).String()
	}
	return map[string]string{"title": item.Title, "description": item.Description, "priority": item.Priority, "state": item.StateID.String(),
		"start date": item.StartDate, "due date": item.DueDate, "module": id(item.ModuleID), "cycle": id(item.CycleID), "parent": id(item.ParentID)}
}

var priorities = []string{"none", "low", "medium", "high", "urgent"}

func texts(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}

func several(description string, required []string, properties map[string]any) map[string]any {
	return map[string]any{"type": "array", "description": description, "items": map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}}
}

var optionalFields = []string{"comment", "title", "add_to_description", "description", "status", "priority", "add_assignees", "remove_assignees", "add_labels", "remove_labels", "module", "cycle", "start_date", "due_date", "parent", "add_relations", "remove_relations", "files"}

const parentHelp = "Key of the work item in the same project that this is a part of, or empty for no parent. It replaces the current parent. To make A a child of B, or B the parent of A, give B as the parent of A"

const filesHelp = "IDs of files to attach, from get_item or from the files the person added to this chat. Each is attached as a copy. Only when the person asks for files"

func (f Field) optional(given []string) bool {
	names := []string{strings.ReplaceAll(f.Name, " ", "_")}
	switch {
	case f.Name == "state":
		names = []string{"status"}
	case f.Name == "description":
		names = append(names, "add_to_description")
	case f.Name == "file":
		names = []string{"files"}
	case (f.Several() || f.Name == "relation") && f.New != "":
		names = []string{"add_" + f.Name + "s"}
	case f.Several() || f.Name == "relation":
		names = []string{"remove_" + f.Name + "s"}
	}
	return slices.ContainsFunc(names, func(name string) bool { return slices.Contains(given, name) })
}

func suggestTools() []Tool {
	return []Tool{
		{Name: "suggest_new_items", Description: "Prepare new work items in a project. The person sees them as a card and decides whether to create them. Nothing is saved by this.",
			Properties: map[string]any{
				"do":      flag(doHelp),
				"project": text("Project key, such as ATL"),
				"items": several("Up to 20 new work items", []string{"title"}, map[string]any{
					"title":       text("Short and specific, without the project key"),
					"description": text("Markdown. Leave it out when the person gave only a title: never restate the title or make one up"),
					"status":      text("Name of a status. Leave out for the project's backlog, or give ready"),
					"ready":       flag("The person's message already says how it will be done, or that it was decided: it starts in the first to-do status instead of the backlog"),
					"priority":    choice("Defaults to none", priorities...),
					"assignees":   texts("Names of project members"),
					"labels":      texts("Names of labels that exist in the project"),
					"module":      text("Name of a module"),
					"cycle":       text("Name of a cycle"),
					"start_date":  text("YYYY-MM-DD"),
					"due_date":    text("YYYY-MM-DD"),
					"parent":      text("Key of an existing work item in the same project that this is a part of, or \"item N\" for the Nth new work item of this list"),
					"relations":   relationList("Relations to other work items, also of other projects. For the Nth new work item of this list give \"item N\" as the key, on the later one of the two", relationKinds),
					"files":       texts(filesHelp),
				}),
			}, Required: []string{"do", "project", "items"}, run: suggestNewItems},
		{Name: "suggest_changes", Description: "Prepare changes to existing work items, or comments on them. The person sees them as a card and decides whether to save them. Nothing is saved by this. Give only the fields that should change.",
			Properties: map[string]any{
				"do": flag(doHelp),
				"changes": several("Up to 20 work items, each once", []string{"key"}, map[string]any{
					"key":                text("Work item key, such as ATL-42"),
					"comment":            text("A comment to add, in Markdown, written as the person. Write @Full Name to mention a project member, who is then notified"),
					"title":              text("A new title"),
					"add_to_description": text("Markdown to add below the current description. Prefer this to a new description"),
					"description":        text("Markdown that replaces the whole description"),
					"status":             text("Name of a status"),
					"priority":           choice("A new priority", priorities...),
					"add_assignees":      texts("Names of project members"),
					"remove_assignees":   texts("Names of current assignees"),
					"add_labels":         texts("Names of labels that exist in the project"),
					"remove_labels":      texts("Names of current labels"),
					"module":             text("Name of a module, or empty to clear it"),
					"cycle":              text("Name of a cycle, or empty to clear it"),
					"start_date":         text("YYYY-MM-DD, or empty to clear it"),
					"due_date":           text("YYYY-MM-DD, or empty to clear it"),
					"parent":             text(parentHelp),
					"add_relations":      relationList("Relations to other work items to add, also of other projects. Use it to link work, instead of saying so in a comment. For a part of a larger work item use parent instead"+duplicateHelp, changedKinds),
					"remove_relations":   relationList("Relations to remove, as get_item shows them. duplicate also removes a link to a duplicate of this one", changedKinds),
					"files":              texts(filesHelp + ". With a comment they go on the comment"),
					"optional": map[string]any{"type": "array", "items": choice("", optionalFields...),
						"description": "Which of these fields the person did not ask for, but may want too. They start unticked on the card"},
				}),
			}, Required: []string{"do", "changes"}, run: suggestChanges},
	}
}

func (c Caller) maySuggest(key string) error {
	switch {
	case !c.allows(key):
		return ErrNotFound
	case c.Save != nil && !slices.Contains(c.Suggests, key):
		return inputError("You cannot change work in " + key + ". The person may only read there, or the project does not let AI change work.")
	case c.Save == nil && (c.Suggest == nil || !slices.Contains(c.Suggests, key)):
		return inputError("Changes cannot be suggested in " + key + " from this chat. Tell the person, and give them the text to use themselves.")
	}
	return nil
}

type names struct {
	project string
	person  uuid.UUID
	rows    []queries.ChangeChoicesRow
	agent   bool
}

func (t Tools) names(ctx context.Context, who Caller, key string) (names, error) {
	rows, err := t.Queries.ChangeChoices(ctx, queries.ChangeChoicesParams{Key: key, Actor: who.Person})
	return names{key, who.Person, rows, who.Save != nil}, err
}

func Mention(rows []queries.ChangeChoicesRow, value string) string {
	if !strings.Contains(value, "@") {
		return value
	}
	ids := map[string]*queries.ChangeChoicesRow{}
	var people []string
	for _, row := range rows {
		if row.Field != "assignee" || strings.ContainsAny(row.Name, "[]\n") {
			continue
		}
		name := strings.ToLower(row.Name)
		if _, twice := ids[name]; twice {
			ids[name] = nil // Two people share this name, so it stays text.
			continue
		}
		ids[name] = &row
		people = append(people, regexp.QuoteMeta(row.Name))
	}
	if len(people) == 0 {
		return value
	}
	// The longest name first, so that "Jo Lee" is not taken for "Jo".
	slices.SortFunc(people, func(a, b string) int { return len(b) - len(a) })
	find := regexp.MustCompile("(?is)```.*?```|`[^`\n]*`|@(?:" + strings.Join(people, "|") + ")")
	var out strings.Builder
	last := 0
	for _, at := range find.FindAllStringIndex(value, -1) {
		row := ids[strings.ToLower(strings.TrimPrefix(value[at[0]:at[1]], "@"))]
		before, _ := utf8.DecodeLastRuneInString(value[:at[0]])
		after, _ := utf8.DecodeRuneInString(value[at[1]:])
		if row == nil || before == '[' || inWord(before) || inWord(after) {
			continue
		}
		fmt.Fprintf(&out, "%s[@%s](person:%s)", value[last:at[0]], row.Name, row.ID)
		last = at[1]
	}
	return out.String() + value[last:]
}

func inWord(r rune) bool { return r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsDigit(r)) }

func (n names) choices() string {
	var out strings.Builder
	for _, group := range [][2]string{{"state", "Statuses"}, {"label", "Labels"}, {"assignee", "Members"}} {
		var options []string
		for _, row := range n.rows {
			if row.Field == group[0] {
				options = append(options, line(row.Name))
			}
		}
		if len(options) > 60 {
			options = append(options[:60], "and more")
		}
		if len(options) > 0 {
			fmt.Fprintf(&out, "%s: %s\n", group[1], strings.Join(options, ", "))
		}
	}
	return out.String()
}

var fieldNames = map[string]string{"state": "status", "assignee": "project member", "label": "label", "module": "module", "cycle": "cycle"}

func (n names) find(field, name string) (id, text string, err error) {
	name = strings.TrimPrefix(strings.TrimSpace(name), "@")
	var options []string
	for _, row := range n.rows {
		if row.Field != field {
			continue
		}
		options = append(options, line(row.Name))
		if field == "assignee" && strings.EqualFold(row.ID.String(), name) {
			return row.ID.String(), row.Name, nil
		}
		if !strings.EqualFold(row.Name, name) && !(field == "assignee" && strings.EqualFold(name, "me") && row.ID == n.person) {
			continue
		}
		if id != "" && n.agent && field == "assignee" {
			return "", "", inputError(fmt.Sprintf("More than one member of %s is called %q. Get their IDs with list_members, and ask the person which one they mean.", n.project, line(name)))
		}
		if id != "" {
			return "", "", inputError(fmt.Sprintf("More than one %s in %s is called %q. Leave it out, and tell the person to choose it in "+product.Name+".", fieldNames[field], n.project, line(name)))
		}
		id, text = row.ID.String(), row.Name
	}
	if id != "" {
		return id, text, nil
	}
	if len(options) == 0 {
		return "", "", inputError(fmt.Sprintf("%s has no %s to choose from. Leave it out.", n.project, fieldNames[field]))
	}
	more := ""
	if len(options) > 60 {
		options, more = options[:60], " and more"
	}
	return "", "", inputError(fmt.Sprintf("No %s in %s is called %q. Use one of these or leave it out: %s%s.", fieldNames[field], n.project, line(name), strings.Join(options, ", "), more))
}

func title(value string) (string, error) {
	value = strings.Join(strings.Fields(value), " ")
	if value == "" || utf8.RuneCountInString(value) > maxTitle {
		return "", inputError(fmt.Sprintf("A title needs between 1 and %d characters.", maxTitle))
	}
	return value, nil
}

func longText(name, value string) (string, error) {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) > maxText {
		return "", inputError(fmt.Sprintf("The %s would be longer than %d characters.", name, maxText))
	}
	return value, nil
}

func day(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if parsed, err := time.Parse(time.DateOnly, value); err != nil || parsed.Year() < 2000 || parsed.Year() >= 2200 {
		return "", inputError("Write dates as YYYY-MM-DD.")
	}
	return value, nil
}

// details are the fields that new and existing work share. What is nil was not given.
type details struct {
	Status, Priority, Module, Cycle *string
	StartDate                       *string `json:"start_date"`
	DueDate                         *string `json:"due_date"`
}

func (d details) fields(n names, now map[string]string, text map[string]string) ([]Field, error) {
	var fields []Field
	for _, f := range []struct {
		name  string
		given *string
	}{{"state", d.Status}, {"module", d.Module}, {"cycle", d.Cycle}} {
		if f.given == nil {
			continue
		}
		id, name := "", ""
		if strings.TrimSpace(*f.given) != "" || f.name == "state" {
			var err error
			if id, name, err = n.find(f.name, *f.given); err != nil {
				return nil, err
			}
		}
		if id != now[f.name] {
			fields = append(fields, Field{Name: f.name, Old: now[f.name], New: id, OldText: text[f.name], NewText: name})
		}
	}
	if d.Priority != nil {
		if !slices.Contains(priorities, *d.Priority) {
			return nil, inputError("Use one of these priorities: " + strings.Join(priorities, ", ") + ".")
		}
		if *d.Priority != now["priority"] {
			fields = append(fields, Field{Name: "priority", Old: now["priority"], New: *d.Priority})
		}
	}
	start, due := now["start date"], now["due date"]
	for _, f := range []struct {
		name  string
		given *string
		last  *string
	}{{"start date", d.StartDate, &start}, {"due date", d.DueDate, &due}} {
		if f.given == nil {
			continue
		}
		value, err := day(*f.given)
		if err != nil {
			return nil, err
		}
		if value != now[f.name] {
			fields, *f.last = append(fields, Field{Name: f.name, Old: now[f.name], New: value}), value
		}
	}
	if start != "" && due != "" && due < start {
		return nil, inputError("The due date can't be before the start date.")
	}
	return fields, nil
}

func (n names) members(field string, given []string, has []uuid.UUID, remove bool) ([]Field, error) {
	var fields []Field
	for _, name := range given {
		id, text, err := n.find(field, name)
		if err != nil {
			return nil, err
		}
		if slices.Contains(has, uuid.MustParse(id)) != remove || slices.ContainsFunc(fields, func(f Field) bool { return f.Old+f.New == id }) {
			continue
		}
		change := Field{Name: field, New: id, NewText: text}
		if remove {
			change = change.Reverse()
		}
		fields = append(fields, change)
	}
	return fields, nil
}

func about(err error, entry string, count int) error {
	var bad inputError
	if count > 1 && errors.As(err, &bad) {
		return inputError(entry + ": " + string(bad))
	}
	return err
}

func readSuggestions(raw json.RawMessage, target any) error {
	if bytes.Contains(raw, []byte(`\u0000`)) {
		return inputError("The input does not match this tool's fields.")
	}
	return decode(raw, target)
}

func suggestNewItems(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	key, made, err := newItems(ctx, t, who, raw)
	if err != nil {
		return "", err
	}
	who.saw(key)
	for i, one := range made {
		similar, err := t.Queries.SimilarOpen(ctx, queries.SimilarOpenParams{Key: key, Title: one.Fields[0].New})
		if err == nil {
			made[i].Reason = fmt.Sprintf("%s-%d %q is open and looks the same.", key, similar.Number, similar.Title)
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}
	return who.propose(ctx, raw, made, fmt.Sprintf("The person now sees a card with %d new work item(s) to create, change or dismiss. Nothing is saved yet."+cardShows, len(made)))
}

// propose does the changes at once where the person asked exactly for them and the project lets Pilot act, and shows
// them as cards otherwise. Some always ask first: changes to many work items, and new work much like open work.
func (c Caller) propose(ctx context.Context, raw json.RawMessage, made []Suggestion, card string) (string, error) {
	var input struct {
		Do bool
	}
	_ = json.Unmarshal(raw, &input)
	if !input.Do || c.Do == nil {
		c.Suggest(made)
		return card, nil
	}
	why := ""
	for _, one := range made {
		switch {
		case !slices.Contains(c.Acts, one.Project):
			why = one.Project + " does not let you act"
		case one.Reason != "":
			why = one.Reason
		}
		// A relation is also a change to the other work item.
		for _, field := range one.Fields {
			if project, _, _ := strings.Cut(field.OldText+field.NewText, "-"); field.Name == "relation" && field.Old+field.New != "" && !slices.Contains(c.Acts, project) {
				why = project + " does not let you act"
			}
		}
	}
	if len(made) > manyAtOnce {
		why = "changes to more than " + strconv.Itoa(manyAtOnce) + " work items at once always ask first"
	}
	if why != "" {
		c.Suggest(made)
		return card + " It is a card, not done, because " + why, nil
	}
	done, offered := splitOffered(made)
	keys, problem, err := c.Do(ctx, done)
	if err != nil {
		return "", err
	}
	if problem != "" {
		return "", inputError(problem + " Nothing was done.")
	}
	result := "Done: " + strings.Join(keys, ", ") + ". The person sees each change with its values in the chat and can undo it there. Write nothing about it in your answer: no confirmation and no summary of what changed."
	if len(offered) > 0 {
		c.Suggest(offered)
		result += " What you added yourself is offered unticked under it, not done."
	}
	return result, nil
}

// splitOffered parts what is done at once from what Pilot only offers of a change, which waits unticked for the
// person. A new work item keeps all of its own, because what it offers needs the item first.
func splitOffered(made []Suggestion) (done, offered []Suggestion) {
	for _, one := range made {
		var asked, offers []Field
		for _, field := range one.Fields {
			if field.Optional {
				offers = append(offers, field)
			} else {
				asked = append(asked, field)
			}
		}
		if !one.Item.Valid || len(offers) == 0 || len(asked) == 0 || len(one.Needs) > 0 {
			done = append(done, one)
			continue
		}
		offer := one
		one.Fields, offer.Fields = asked, offers
		done, offered = append(done, one), append(offered, offer)
	}
	return done, offered
}

func newItems(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, []Suggestion, error) {
	var input struct {
		Do      bool
		Project string
		Items   []struct {
			Title, Description, Parent string
			Assignees, Labels, Files   []string
			Relations                  []relation
			// Ready starts it in the first to-do status, past the backlog.
			Ready bool
			details
		}
	}
	if err := readSuggestions(raw, &input); err != nil {
		return "", nil, err
	}
	key := strings.ToUpper(strings.TrimSpace(input.Project))
	if err := who.maySuggest(key); err != nil {
		return "", nil, err
	}
	if len(input.Items) < 1 || len(input.Items) > MaxSuggestions {
		return "", nil, inputError(fmt.Sprintf("Suggest between 1 and %d work items at a time.", MaxSuggestions))
	}
	n, err := t.names(ctx, who, key)
	if err != nil {
		return "", nil, err
	}
	first := slices.IndexFunc(n.rows, func(row queries.ChangeChoicesRow) bool { return row.Field == "state" })
	if first < 0 {
		return "", nil, ErrNotFound
	}
	todo := slices.IndexFunc(n.rows, func(row queries.ChangeChoicesRow) bool { return row.Field == "state" && row.StateGroup == "unstarted" })
	made := make([]Suggestion, 0, len(input.Items))
	for i, item := range input.Items {
		var needs []int
		fields, err := func() ([]Field, error) {
			name, err := title(item.Title)
			if err != nil {
				return nil, err
			}
			fields := []Field{{Name: "title", New: name}}
			body, err := t.linked(ctx, who, n, item.Description, "")
			if err == nil {
				body, err = longText("description", body)
			}
			if err != nil {
				return nil, err
			}
			if body != "" {
				fields = append(fields, Field{Name: "description", New: body})
			}
			more, err := item.fields(n, map[string]string{"priority": "none"}, nil)
			if err != nil {
				return nil, err
			}
			if !slices.ContainsFunc(more, func(f Field) bool { return f.Name == "state" }) {
				start := first
				if item.Ready && todo >= 0 {
					start = todo
				}
				fields = append(fields, Field{Name: "state", New: n.rows[start].ID.String(), NewText: n.rows[start].Name})
			}
			fields = append(fields, more...)
			for _, set := range []struct {
				field string
				given []string
			}{{"assignee", item.Assignees}, {"label", item.Labels}} {
				members, err := n.members(set.field, set.given, nil, false)
				if err != nil {
					return nil, err
				}
				fields = append(fields, members...)
			}
			if earlier, ok := earlierItem(item.Parent, i); ok {
				needs = append(needs, earlier)
				fields = append(fields, Field{Name: "parent", NewText: fmt.Sprintf("new item %d", earlier+1)})
			} else if item.Parent != "" {
				parent, err := t.toChange(ctx, who, item.Parent)
				if err != nil {
					return nil, err
				}
				if parent.ProjectKey != key {
					return nil, inputError("The parent must be in the same project.")
				}
				fields = append(fields, Field{Name: "parent", New: parent.ID.String(), NewText: fmt.Sprintf("%s-%d", key, parent.Number)})
			}
			var related []Field
			if related, needs, err = t.newRelations(ctx, who, item.Relations, i, needs); err != nil {
				return nil, err
			}
			fields = append(fields, related...)
			files, err := t.attachments(ctx, who, item.Files, false)
			return append(fields, files...), err
		}()
		if err != nil {
			return "", nil, about(err, fmt.Sprintf("Item %d", i+1), len(input.Items))
		}
		made = append(made, Suggestion{Project: key, Fields: fields, Needs: needs})
	}
	return key, made, nil
}

var itemOfList = regexp.MustCompile(`(?i)^\s*(?:new\s+)?item\s+(\d+)\s*$`)

// earlierItem reads "item N" as the position of an earlier item of the same list.
func earlierItem(given string, at int) (int, bool) {
	match := itemOfList.FindStringSubmatch(given)
	if match == nil {
		return 0, false
	}
	n, err := strconv.Atoi(match[1])
	if err != nil || n < 1 || n > at {
		return 0, false
	}
	return n - 1, true
}

func (t Tools) toChange(ctx context.Context, who Caller, name string) (queries.ItemToChangeRow, error) {
	project, digits, _ := strings.Cut(strings.ToUpper(strings.TrimSpace(name)), "-")
	number, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || number < 1 {
		return queries.ItemToChangeRow{}, inputError("Use a work item key such as ATL-42.")
	}
	if err := who.maySuggest(project); err != nil {
		return queries.ItemToChangeRow{}, err
	}
	item, err := t.Queries.ItemToChange(ctx, queries.ItemToChangeParams{Key: project, Number: &number, Actor: who.Person})
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrNotFound
	}
	if err == nil && item.Archived {
		err = inputError("This work item is archived, so it cannot be changed.")
	}
	return item, err
}

func changes(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (projects []string, made []Suggestion, same []string, err error) {
	var input struct {
		Do      bool
		Changes []struct {
			Key, Comment    string
			Title           *string
			Description     *string
			AddDescription  string   `json:"add_to_description"`
			AddAssignees    []string `json:"add_assignees"`
			RemoveAssignees []string `json:"remove_assignees"`
			AddLabels       []string `json:"add_labels"`
			RemoveLabels    []string `json:"remove_labels"`
			Files           []string
			Optional        []string
			links
			details
		}
	}
	if err := readSuggestions(raw, &input); err != nil {
		return nil, nil, nil, err
	}
	if len(input.Changes) < 1 || len(input.Changes) > MaxSuggestions {
		return nil, nil, nil, inputError(fmt.Sprintf("Suggest changes to between 1 and %d work items at a time.", MaxSuggestions))
	}
	known := map[string]names{}
	seen := map[uuid.UUID]bool{}
	made = make([]Suggestion, 0, len(input.Changes))
	for _, change := range input.Changes {
		var item queries.ItemToChangeRow
		fields, err := func() (fields []Field, err error) {
			if item, err = t.toChange(ctx, who, change.Key); err != nil {
				return nil, err
			}
			if seen[item.ID] {
				return nil, inputError("Put all changes to one work item in one entry.")
			}
			seen[item.ID] = true
			n, ok := known[item.ProjectKey]
			if !ok {
				if n, err = t.names(ctx, who, item.ProjectKey); err != nil {
					return nil, err
				}
				known[item.ProjectKey] = n
			}
			if change.Title != nil {
				name, err := title(*change.Title)
				if err != nil {
					return nil, err
				}
				if name != item.Title {
					fields = append(fields, Field{Name: "title", Old: item.Title, New: name})
				}
			}
			body := item.Description
			if change.Description != nil {
				if change.AddDescription != "" {
					return nil, inputError("Use either description or add_to_description.")
				}
				if body, err = t.linked(ctx, who, n, *change.Description, item.Description); err != nil {
					return nil, err
				}
				// Replacing text that Pilot could not read in full would lose the hidden part.
				if !readInFull(item.Description) || losesLinks(item.Description, body) {
					return nil, inputError("This description mentions people or work items, has files, or was not shown to you in full. Replacing it would lose them. Keep each @Full Name, #KEY-1 and file in the new text, or use add_to_description or a comment.")
				}
			} else if added := strings.TrimSpace(change.AddDescription); added != "" {
				if added, err = t.linked(ctx, who, n, added, item.Description); err != nil {
					return nil, err
				}
				body = strings.TrimSpace(strings.TrimRight(item.Description, " \n") + "\n\n" + added)
			}
			if body != item.Description {
				if body, err = longText("description", body); err != nil {
					return nil, err
				}
				fields = append(fields, Field{Name: "description", Old: item.Description, New: body})
			}
			more, err := change.fields(n, Values(item), map[string]string{"state": item.State, "module": item.Module, "cycle": item.Cycle})
			if err != nil {
				return nil, err
			}
			fields = append(fields, more...)
			for _, set := range []struct {
				field  string
				given  []string
				has    []uuid.UUID
				remove bool
			}{{"assignee", change.RemoveAssignees, item.Assignees, true}, {"assignee", change.AddAssignees, item.Assignees, false},
				{"label", change.RemoveLabels, item.Labels, true}, {"label", change.AddLabels, item.Labels, false}} {
				members, err := n.members(set.field, set.given, set.has, set.remove)
				if err != nil {
					return nil, err
				}
				fields = append(fields, members...)
			}
			linked, err := t.linkFields(ctx, who, item, change.links)
			if err != nil {
				return nil, err
			}
			if change.Status != nil && slices.ContainsFunc(linked, func(f Field) bool { return f.Relation == duplicateOf }) {
				return nil, inputError("duplicate_of sets the status itself. Leave status out.")
			}
			fields = append(fields, linked...)
			comment, err := t.linked(ctx, who, n, change.Comment, "")
			if err == nil {
				comment, err = longText("comment", comment)
			}
			if err != nil {
				return nil, err
			}
			if comment != "" {
				fields = append(fields, Field{Name: "comment", New: comment})
			}
			files, err := t.attachments(ctx, who, change.Files, false)
			if err != nil {
				return nil, err
			}
			fields = append(fields, files...)
			for i := range fields {
				fields[i].Optional = fields[i].optional(change.Optional)
			}
			return fields, nil
		}()
		if err != nil {
			return nil, nil, nil, about(err, line(change.Key), len(input.Changes))
		}
		if len(fields) == 0 {
			same = append(same, fmt.Sprintf("%s-%d", item.ProjectKey, item.Number))
			continue
		}
		made = append(made, Suggestion{Project: item.ProjectKey, Item: pgtype.UUID{Bytes: item.ID, Valid: true}, Fields: fields})
	}
	if len(made) == 0 {
		return nil, nil, nil, inputError("Nothing would change. The work already has these values.")
	}
	return slices.Collect(maps.Keys(known)), made, same, nil
}

func suggestChanges(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	projects, made, same, err := changes(ctx, t, who, raw)
	if err != nil {
		return "", err
	}
	for _, key := range projects {
		who.saw(key)
	}
	result := fmt.Sprintf("The person now sees a card with changes to %d work item(s) to apply, change or dismiss. Nothing is saved yet."+cardShows, len(made))
	if len(same) > 0 {
		result += " Already up to date, so left out: " + strings.Join(same, ", ") + "."
	}
	return who.propose(ctx, raw, made, result)
}
