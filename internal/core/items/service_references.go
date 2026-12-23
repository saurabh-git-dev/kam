package items

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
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
	rows, err := ItemReferences(ctx, db, ItemReferencesParams{Actor: person, Keys: slices.Compact(keys)})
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

var notInMention = regexp.MustCompile(`[\[\]\\\s]+`)

// MentionName is a name as the editor writes it in a mention.
func MentionName(name string) string {
	return strings.TrimSpace(notInMention.ReplaceAllString(name, " "))
}

// Mention is the Markdown that mentions a person, as the editor writes it.
func Mention(name string, person uuid.UUID) string {
	return "[@" + MentionName(name) + "](person:" + person.String() + ")"
}

func inWord(r rune) bool { return r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsDigit(r)) }
