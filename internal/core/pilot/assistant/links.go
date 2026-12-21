package assistant

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"
)

var keyInText = regexp.MustCompile("(?s)```.*?```|`[^`\n]*`|#[A-Z][A-Z0-9]*-[0-9]+")

// Refer makes a reference of each #KEY-1 in a text, as the editor does. A key that the person can't open stays text.
func Refer(ctx context.Context, db queries.DBTX, person uuid.UUID, value string) (string, error) {
	var found [][]int
	var keys []string
	for _, at := range keyInText.FindAllStringIndex(value, -1) {
		before, _ := utf8.DecodeLastRuneInString(value[:at[0]])
		after, _ := utf8.DecodeRuneInString(value[at[1]:])
		// What follows a [ is a link already, and what follows a / or a letter is part of an address.
		if value[at[0]] != '#' || strings.ContainsRune("[/#", before) || inWord(before) || inWord(after) {
			continue
		}
		found, keys = append(found, at), append(keys, value[at[0]+1:at[1]])
	}
	if len(found) == 0 {
		return value, nil
	}
	slices.Sort(keys)
	rows, err := items.ItemReferences(ctx, db, items.ItemReferencesParams{Actor: person, Keys: slices.Compact(keys)})
	if err != nil {
		return "", err
	}
	ids := map[string]string{}
	for _, row := range rows {
		if !row.Restricted {
			ids[fmt.Sprintf("%s-%d", row.ProjectKey, row.Number)] = row.ID
		}
	}
	var out strings.Builder
	last := 0
	for _, at := range found {
		if key := value[at[0]+1 : at[1]]; ids[key] != "" {
			fmt.Fprintf(&out, "%s[#%s](item:%s)", value[last:at[0]], key, ids[key])
			last = at[1]
		}
	}
	return out.String() + value[last:], nil
}

// linked makes references and mentions of what a new text names. Old is the text that it changes, if there is one.
func (t Tools) linked(ctx context.Context, who Caller, n names, value, old string) (string, error) {
	if !n.agent {
		return Refer(ctx, t.DB, who.Person, Mention(n.rows, value))
	}
	value, err := n.mentions(value, old)
	if err != nil {
		return "", err
	}
	return Refer(ctx, t.DB, who.Person, value)
}

// readInFull says whether an agent or Pilot sees all of a text, but for the IDs behind its links.
func readInFull(value string) bool {
	plain := fileInText.ReplaceAllString(mention.ReplaceAllString(value, "$1"), "[File: $1]")
	return strings.TrimSpace(plain) == clean(value, maxText)
}

// losesLinks says whether a new text leaves out a person, a work item or a file that the old one has.
func losesLinks(old, new string) bool {
	for _, link := range slices.Concat(mention.FindAllString(old, -1), fileInText.FindAllString(old, -1)) {
		if !strings.Contains(new, link[strings.LastIndex(link, "]("):]) {
			return true
		}
	}
	return false
}

var relationKinds = []string{"blocks", "blocked_by", "implements", "implemented_by", "related", "duplicate"}

type relation struct{ Kind, Key string }

// links are how an existing item hangs together with others. Only agents give them: Pilot's cards don't show them.
type links struct {
	Parent          *string
	AddRelations    []relation `json:"add_relations"`
	RemoveRelations []relation `json:"remove_relations"`
}

// asSeen names a stored relation as the item sees it, with the words that add_relations uses.
func asSeen(row items.ListItemRelationsRow) string {
	switch {
	case row.Kind == "blocks" && !row.Outgoing:
		return "blocked_by"
	case row.Kind == "implements" && !row.Outgoing:
		return "implemented_by"
	}
	return row.Kind
}

func (t Tools) linkFields(ctx context.Context, who Caller, item queries.ItemToChangeRow, given links) ([]Field, error) {
	if given.Parent == nil && len(given.AddRelations)+len(given.RemoveRelations) == 0 {
		return nil, nil
	}
	if who.Save == nil {
		return nil, inputError("A parent or relations cannot be suggested here. Tell the person which ones to set.")
	}
	var fields []Field
	if given.Parent != nil {
		old, id, name := Values(item)["parent"], "", ""
		if strings.TrimSpace(*given.Parent) != "" {
			parent, err := t.toChange(ctx, who, *given.Parent)
			if err != nil {
				return nil, about(err, "parent", 2)
			}
			if parent.ProjectKey != item.ProjectKey {
				return nil, inputError("The parent must be in the same project. A relation can link to another project.")
			}
			id, name = parent.ID.String(), fmt.Sprintf("%s-%d", parent.ProjectKey, parent.Number)
		}
		if id != old {
			fields = append(fields, Field{Name: "parent", Old: old, New: id, NewText: name})
		}
	}
	if len(given.AddRelations)+len(given.RemoveRelations) == 0 {
		return fields, nil
	}
	if len(given.AddRelations)+len(given.RemoveRelations) > MaxSuggestions {
		return nil, inputError(fmt.Sprintf("Change up to %d relations of a work item at a time.", MaxSuggestions))
	}
	for _, one := range slices.Concat(given.AddRelations, given.RemoveRelations) {
		if !slices.Contains(relationKinds, one.Kind) {
			return nil, inputError("Use one of these kinds of relation: " + strings.Join(relationKinds, ", ") + ". A parent goes in parent.")
		}
	}
	rows, err := items.ListItemRelations(ctx, t.DB, items.ListItemRelationsParams{ItemID: item.ID, Key: item.ProjectKey, Actor: who.Person})
	if err != nil {
		return nil, err
	}
	for _, one := range given.RemoveRelations {
		key := strings.ToUpper(strings.TrimSpace(one.Key))
		at := slices.IndexFunc(rows, func(row items.ListItemRelationsRow) bool {
			return asSeen(row) == one.Kind && fmt.Sprintf("%s-%d", row.OtherKey, row.Number) == key && who.allows(row.OtherKey)
		})
		if at < 0 {
			return nil, inputError(fmt.Sprintf("It has no relation %q with %s. get_item shows its relations.", one.Kind, line(key)))
		}
		if err := who.maySuggest(rows[at].OtherKey); err != nil {
			return nil, err
		}
		if rows[at].Locked {
			return nil, inputError(fmt.Sprintf("The duplicate link with %s stays while one of the two is cancelled as a duplicate.", key))
		}
		fields = append(fields, Field{Name: "relation", Old: rows[at].ID.String(), OldText: key, Relation: one.Kind})
	}
	for _, one := range given.AddRelations {
		other, err := t.toChange(ctx, who, one.Key)
		if err != nil {
			return nil, about(err, line(one.Key), 2)
		}
		if other.ID == item.ID {
			return nil, inputError("A work item can't relate to itself.")
		}
		if slices.ContainsFunc(rows, func(row items.ListItemRelationsRow) bool { return row.OtherID == other.ID && asSeen(row) == one.Kind }) {
			continue
		}
		fields = append(fields, Field{Name: "relation", New: other.ID.String(), NewText: fmt.Sprintf("%s-%d", other.ProjectKey, other.Number), Relation: one.Kind})
	}
	return fields, nil
}

// linkProperties describes the links to an agent.
func linkProperties() map[string]any {
	relations := func(description string) map[string]any {
		return several(description, []string{"kind", "key"}, map[string]any{
			"kind": choice("How this work item relates to the other one", relationKinds...),
			"key":  text("Key of the other work item, such as ATL-43"),
		})
	}
	return map[string]any{
		"parent":           text("Key of the work item in the same project that this is a part of, or empty for no parent. It replaces the current parent"),
		"add_relations":    relations("Relations to add. For a part of a larger work item use parent instead"),
		"remove_relations": relations("Relations to remove, as get_item shows them"),
	}
}
