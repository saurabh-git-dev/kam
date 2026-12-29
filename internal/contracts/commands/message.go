// Package commands works out what a plain message to kam's chat bot asks for. It uses rules only: no AI, database or
// calls to the chat service. The provider turns its service's markup into plain text first, and calls it directly.
package commands

import (
	"regexp"
	"slices"
	"strings"
)

// MemberMark comes before a member's ID in the text that a provider hands the rules, in place of its own markup for a
// mention, such as Slack's <@U123>: Member("U123") is @member:U123. The rules give back the ID as it was written. An
// emoji is its characters, or :name: for one that has none, such as a workspace's own.
const MemberMark = "@member:"

func Member(id string) string { return MemberMark + id }

var (
	itemKey    = regexp.MustCompile(`(?i)\b[A-Z]{2,6}-[0-9]{1,18}\b`)
	codeText   = regexp.MustCompile("(?s)```.*?```|`[^`]*`")
	quotedLine = regexp.MustCompile(`(?m)^\s*(?:>|&gt;).*$`)
	webAddress = regexp.MustCompile(`https?://\S+`)
	// A member of the chat service, as the provider writes one for the rules.
	personMark = regexp.MustCompile(member + `\b`)
	member     = regexp.QuoteMeta(MemberMark) + `([A-Za-z0-9_]{1,64})`
)

// visible hides code, quotes and web addresses, which say nothing about what the sender wants.
func visible(text string) string {
	text = codeText.ReplaceAllString(text, " ")
	text = quotedLine.ReplaceAllString(text, " ")
	return webAddress.ReplaceAllString(text, "link")
}

// Keys lists the strings that look like work item keys, such as ATL-42. "UTF-8" looks like one too, so the caller
// decides which exist.
func Keys(text string) []string {
	var keys []string
	for _, key := range itemKey.FindAllString(visible(text), -1) {
		if key = strings.ToUpper(key); !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func People(text string) []string {
	var people []string
	for _, match := range personMark.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(people, match[1]) {
			people = append(people, match[1])
		}
	}
	return people
}

// NamePeople puts in place of each person what marks holds for them, such as "@Sam" or a mention of kam.
func NamePeople(text string, marks map[string]string) string {
	return personMark.ReplaceAllStringFunc(text, func(mark string) string {
		if named := marks[personMark.FindStringSubmatch(mark)[1]]; named != "" {
			return named
		}
		return "@someone"
	})
}
