package engine

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"
)

// linked makes references and mentions of what a new text names. Old is the text that it changes, if there is one.
func (t Tools) linked(ctx context.Context, who Caller, n names, value, old string) (string, error) {
	if !n.agent {
		return items.Refer(ctx, t.DB, who.Person, Mention(n.rows, value))
	}
	value, err := n.mentions(value, old)
	if err != nil {
		return "", err
	}
	return items.Refer(ctx, t.DB, who.Person, value)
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

// relationWords say how a work item relates to the one named after them.
var relationWords = map[string]string{"blocks": "Blocks", "blocked_by": "Blocked by", "implements": "Implements", "implemented_by": "Implemented by",
	"related": "Related to", "duplicate": "Duplicate link with"}

// RelationText names the relation of a field, such as "Blocked by ATL-42".
func (f Field) RelationText() string { return relationWords[f.Relation] + " " + f.OldText + f.NewText }

type relation struct{ Kind, Key string }

// links are how an existing item hangs together with others. Only agents give a parent.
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

func checkRelations(given []relation) error {
	if len(given) > MaxSuggestions {
		return inputError(fmt.Sprintf("Change up to %d relations of a work item at a time.", MaxSuggestions))
	}
	for _, one := range given {
		if !slices.Contains(relationKinds, one.Kind) {
			return inputError("Use one of these kinds of relation: " + strings.Join(relationKinds, ", ") + ". A parent goes in parent.")
		}
	}
	return nil
}

// newRelations are the relations of the new work item at a position of a list, to existing work items and to earlier
// ones of the list, which it then needs too.
func (t Tools) newRelations(ctx context.Context, who Caller, given []relation, at int, needs []int) ([]Field, []int, error) {
	if err := checkRelations(given); err != nil {
		return nil, nil, err
	}
	var fields []Field
	for _, one := range given {
		field := Field{Name: "relation", Relation: one.Kind}
		if earlier, ok := earlierItem(one.Key, at); ok {
			if !slices.Contains(needs, earlier) {
				needs = append(needs, earlier)
			}
			field.NewText, field.Need = fmt.Sprintf("new item %d", earlier+1), slices.Index(needs, earlier)
		} else if itemOfList.MatchString(one.Key) {
			return nil, nil, inputError(fmt.Sprintf("%q is not an earlier work item of this list. Give the relation to the later one of the two, with the kind as seen from there.", line(one.Key)))
		} else {
			other, err := t.toChange(ctx, who, one.Key)
			if err != nil {
				return nil, nil, about(err, line(one.Key), 2)
			}
			who.saw(other.ProjectKey)
			field.New, field.NewText = other.ID.String(), fmt.Sprintf("%s-%d", other.ProjectKey, other.Number)
		}
		if !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	return fields, needs, nil
}

func (t Tools) linkFields(ctx context.Context, who Caller, item queries.ItemToChangeRow, given links) ([]Field, error) {
	if given.Parent == nil && len(given.AddRelations)+len(given.RemoveRelations) == 0 {
		return nil, nil
	}
	if who.Save == nil && given.Parent != nil {
		return nil, inputError("The parent of an existing work item cannot be suggested here. Tell the person which one to set.")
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
	if err := checkRelations(slices.Concat(given.AddRelations, given.RemoveRelations)); err != nil {
		return nil, err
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
		fields = append(fields, Field{Name: "relation", Old: rows[at].OtherID.String(), OldText: key, Relation: one.Kind})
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
		field := Field{Name: "relation", New: other.ID.String(), NewText: fmt.Sprintf("%s-%d", other.ProjectKey, other.Number), Relation: one.Kind}
		if !slices.Contains(fields, field) {
			who.saw(other.ProjectKey)
			fields = append(fields, field)
		}
	}
	return fields, nil
}

// relationList describes a list of relations to other work items.
func relationList(description string) map[string]any {
	return several(description, []string{"kind", "key"}, map[string]any{
		"kind": choice("How this work item relates to the other one", relationKinds...),
		"key":  text("Key of the other work item, such as ATL-43"),
	})
}
