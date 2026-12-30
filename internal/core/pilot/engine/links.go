package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"

	"github.com/jackc/pgx/v5"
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

// duplicateOf closes the work item as a duplicate, so only existing work has it.
const duplicateOf = "duplicate_of"

var changedKinds = append(slices.Clone(relationKinds), duplicateOf)

const duplicateHelp = ". duplicate only links the two, both ways, and also across projects. duplicate_of says that this work item is the duplicate: it links it to the other one of the same project, adds the Duplicate label and sets a cancelled status, so give no status with it"

// relationWords say how a work item relates to the one named after them.
var relationWords = map[string]string{"blocks": "Blocks", "blocked_by": "Blocked by", "implements": "Implements", "implemented_by": "Implemented by",
	"related": "Related to", "duplicate": "Duplicate link with", duplicateOf: "Duplicate of"}

// RelationText names the relation of a field, such as "Blocked by ATL-42".
func (f Field) RelationText() string {
	text := relationWords[f.Relation] + " " + f.OldText + f.NewText
	if f.Relation == duplicateOf {
		text += " (closes it with the Duplicate label)"
	}
	return text
}

type relation struct{ Kind, Key string }

// links are how an existing item hangs together with others. Only agents give a parent.
type links struct {
	Parent          *string
	AddRelations    []relation `json:"add_relations"`
	RemoveRelations []relation `json:"remove_relations"`
}

// asSeen names a stored relation as the item sees it, with the words that add_relations uses. Directed is a duplicate
// that says which of the two is one.
func asSeen(kind string, outgoing, directed bool) string {
	switch {
	case kind == "blocks" && !outgoing:
		return "blocked_by"
	case kind == "implements" && !outgoing:
		return "implemented_by"
	case kind == "duplicate" && outgoing && directed:
		return duplicateOf
	}
	return kind
}

// isKind says whether a relation is of the kind an agent names. duplicate names every link between duplicates.
func isKind(row items.ListItemRelationsRow, kind string) bool {
	return row.Kind == "duplicate" && kind == "duplicate" || asSeen(row.Kind, row.Outgoing, row.Directed) == kind
}

func checkRelations(given []relation, kinds []string) error {
	if len(given) > MaxSuggestions {
		return inputError(fmt.Sprintf("Change up to %d relations of a work item at a time.", MaxSuggestions))
	}
	for _, one := range given {
		if !slices.Contains(kinds, one.Kind) {
			return inputError("Use one of these kinds of relation: " + strings.Join(kinds, ", ") + ". A parent goes in parent.")
		}
	}
	return nil
}

// newRelations are the relations of the new work item at a position of a list, to existing work items and to earlier
// ones of the list, which it then needs too.
func (t Tools) newRelations(ctx context.Context, who Caller, given []relation, at int, needs []int) ([]Field, []int, error) {
	if err := checkRelations(given, relationKinds); err != nil {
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
	if err := checkRelations(slices.Concat(given.AddRelations, given.RemoveRelations), changedKinds); err != nil {
		return nil, err
	}
	duplicates := slices.DeleteFunc(slices.Concat(given.AddRelations, given.RemoveRelations), func(one relation) bool { return !strings.HasPrefix(one.Kind, "duplicate") })
	if len(duplicates) > 1 && slices.ContainsFunc(given.AddRelations, func(one relation) bool { return one.Kind == duplicateOf }) {
		return nil, inputError("Give duplicate_of alone, without another duplicate relation of the same work item.")
	}
	rows, err := items.ListItemRelations(ctx, t.DB, items.ListItemRelationsParams{ItemID: item.ID, Key: item.ProjectKey, Actor: who.Person})
	if err != nil {
		return nil, err
	}
	for _, one := range given.RemoveRelations {
		key := strings.ToUpper(strings.TrimSpace(one.Key))
		at := slices.IndexFunc(rows, func(row items.ListItemRelationsRow) bool {
			return isKind(row, one.Kind) && fmt.Sprintf("%s-%d", row.OtherKey, row.Number) == key && who.allows(row.OtherKey)
		})
		if at < 0 {
			return nil, inputError(fmt.Sprintf("It has no relation %q with %s. get_item shows its relations.", one.Kind, line(key)))
		}
		if err := who.maySuggest(rows[at].OtherKey); err != nil {
			return nil, err
		}
		if rows[at].Locked {
			return nil, inputError(fmt.Sprintf("The duplicate link with %s stays while one of the two is cancelled as a duplicate. Give that one another status first.", key))
		}
		// Taken away and put back, the link no longer says which of the two is the duplicate.
		if one.Kind == duplicateOf {
			one.Kind = "duplicate"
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
		if one.Kind == duplicateOf {
			found, err := items.CheckDuplicate(ctx, t.DB, items.DuplicateParams{Key: item.ProjectKey, Actor: who.Person, ItemID: item.ID, OriginalID: other.ID})
			if refused, ok := errors.AsType[items.DuplicateRefused](err); ok {
				return nil, inputError(refused)
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			if err != nil {
				return nil, err
			}
			if found.Marked {
				continue
			}
		} else if slices.ContainsFunc(rows, func(row items.ListItemRelationsRow) bool { return row.OtherID == other.ID && isKind(row, one.Kind) }) {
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
func relationList(description string, kinds []string) map[string]any {
	return several(description, []string{"kind", "key"}, map[string]any{
		"kind": choice("How this work item relates to the other one", kinds...),
		"key":  text("Key of the other work item, such as ATL-43"),
	})
}
