package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"kam/internal/core/pilot/queries"
)

// People, for agents that connect. What an agent writes is saved at once, so a mention that could reach the wrong person
// is refused. Pilot has no list_members: a person checks its cards.

var listMembers = Tool{Name: "list_members", Description: "List the members of a project with their IDs. They are the people who can be assigned and mentioned there. Use it before you assign or mention someone.",
	Properties: map[string]any{"project": text("Project key, such as ATL")}, Required: []string{"project"}, run: readMembers}

const (
	mentionHelp  = "To mention a project member, who is then notified, write [@Full Name](person:ID) with the ID from list_members. For anyone else write the name without an @"
	assigneeHelp = "IDs of project members, from list_members. A full name also works when only one member has it"
)

func readMembers(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Project string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	key, err := readableProject(who, input.Project)
	if err != nil {
		return "", err
	}
	rows, err := t.Queries.AIMembers(ctx, queries.AIMembersParams{Key: key, Actor: who.Person})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return t.nothingIn(ctx, who, key, "members")
	}
	who.saw(key)
	var out strings.Builder
	fmt.Fprintf(&out, "Members of %s:\n", key)
	for _, row := range rows {
		fmt.Fprintf(&out, "%s · ID %s\n", inMention(row.Name), row.ID)
	}
	return out.String(), nil
}

var notInMention = regexp.MustCompile(`[\[\]\\\s]+`)

// inMention is a name as the editor writes it in a mention.
func inMention(name string) string {
	return strings.TrimSpace(notInMention.ReplaceAllString(name, " "))
}

// mentions checks the mentions in a text from an agent, and makes one of each @Full Name that only one member has. Those
// that the old text has already stay as they are: people leave projects and change their names.
func (n names) mentions(value, old string) (string, error) {
	if !strings.Contains(value, "@") {
		return value, nil
	}
	members := map[string][]queries.ChangeChoicesRow{}
	var known []string
	for _, row := range n.rows {
		if name := inMention(row.Name); row.Field == "assignee" && name != "" {
			if lower := strings.ToLower(name); members[lower] == nil {
				known = append(known, regexp.QuoteMeta(name))
			}
			members[strings.ToLower(name)] = append(members[strings.ToLower(name)], row)
		}
	}
	// The longest name first, so that "Jo Lee" is not taken for "Jo".
	slices.SortFunc(known, func(a, b string) int { return len(b) - len(a) })
	pattern := "(?is)```.*?```|`[^`\n]*`|\\[@([^\\]\n]+)\\]\\(person:([^)\n]*)\\)"
	if len(known) > 0 {
		pattern += "|@(" + strings.Join(known, "|") + ")"
	}
	var out strings.Builder
	last := 0
	for _, at := range regexp.MustCompile(pattern).FindAllStringSubmatchIndex(value, -1) {
		whole := value[at[0]:at[1]]
		var person queries.ChangeChoicesRow
		switch {
		case at[2] >= 0:
			if strings.Contains(old, whole) {
				continue
			}
			name, id := inMention(value[at[2]:at[3]]), strings.TrimSpace(value[at[4]:at[5]])
			found := slices.IndexFunc(n.rows, func(row queries.ChangeChoicesRow) bool {
				return row.Field == "assignee" && strings.EqualFold(row.ID.String(), id)
			})
			if found < 0 {
				return "", inputError(fmt.Sprintf("%s has no member with the ID in %s. Use an ID from list_members. To name someone who is not a member, write the name without an @.", n.project, line(whole)))
			}
			if person = n.rows[found]; !strings.EqualFold(inMention(person.Name), name) {
				return "", inputError(fmt.Sprintf("The ID of %q belongs to another member of %s. Look both up again with list_members.", "@"+line(name), n.project))
			}
		case len(at) > 6 && at[6] >= 0:
			before, _ := utf8.DecodeLastRuneInString(value[:at[0]])
			after, _ := utf8.DecodeRuneInString(value[at[1]:])
			if inWord(before) || inWord(after) {
				continue
			}
			same := members[strings.ToLower(value[at[6]:at[7]])]
			if len(same) > 1 {
				return "", inputError(fmt.Sprintf("%d members of %s are called %q. Get their IDs with list_members, ask the person which one they mean, and write [@Full Name](person:ID). To name someone who is not a member, write the name without an @.", len(same), n.project, same[0].Name))
			}
			person = same[0]
		default:
			continue
		}
		fmt.Fprintf(&out, "%s[@%s](person:%s)", value[last:at[0]], inMention(person.Name), person.ID)
		last = at[1]
	}
	return out.String() + value[last:], nil
}
