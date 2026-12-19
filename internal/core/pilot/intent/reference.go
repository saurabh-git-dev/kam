package intent

import (
	"regexp"
	"slices"
	"strings"
)

// A comment sits on its work item, so a key that only says where it goes is left out of the text. When that is not
// clear the key stays: repeating it is harmless, but losing it can change what the sentence means.
var (
	refAside = regexp.MustCompile(`\s*(?:[(\[]§[)\]]|[–—] ?§ ?[–—]|, ?§ ?,)\s*`)
	refFor   = regexp.MustCompile(`(?i)(\S+) (?:for|on|about|regarding|re:?) (?:(?:the |this |that )?` + noun + ` )?§(,| (?:and|but|so|because|since|which|today|yesterday|now|again|with|before|after|as)\b)`)
	// "Reviewing ATL-42 the last changes": the sentence goes on with what is being reviewed.
	refObject  = regexp.MustCompile(`(?i)\b(\w+ing|reviewed|tested|checked|updated|discussed|finished|completed|fixed|changed|improved|added|removed) §,? ((?:the|an?|all|our|my|his|her|their|these|those|this|some|both|last|latest|new|recent|remaining)\b.*)$`)
	timeOrLink = regexp.MustCompile(`(?i)^(?:(?:the|this|all|last|a|an|these|those) )?(?:other|same|next|few|last|past)? ?(?:day|days|morning|afternoon|evening|night|week|weeks|weekend|month|sprint|cycle|time|way|hours?|minutes?|quarter|year)\b`)
	clause     = regexp.MustCompile(`(?i)\b(?:is|are|was|were|has|have|works?|fails?|looks?|seems?|will|can|should|does|did|needs?|isn['’]t|doesn['’]t)\b`)
)

func withoutRef(body string) string {
	if strings.Count(body, "§") != 1 || strings.HasPrefix(body, "§") {
		return body
	}
	if match := refLast.FindStringSubmatch(body); match != nil {
		if !needsRef.MatchString(match[2]) && len(strings.Fields(match[1])) >= 2 {
			return match[1] + match[2]
		}
		return body
	}
	if at := refAside.FindStringIndex(body); at != nil && at[1] < len(body) {
		return strings.TrimSpace(body[:at[0]]) + " " + body[at[1]:]
	}
	if at := refFor.FindStringSubmatchIndex(body); at != nil && !needsRef.MatchString(body[at[2]:at[3]]) {
		return body[:at[3]] + body[at[4]:]
	}
	if at := refObject.FindStringSubmatchIndex(body); at != nil {
		rest := body[at[4]:at[5]]
		if !needsRef.MatchString(body[at[2]:at[3]]) && !timeOrLink.MatchString(rest) && !clause.MatchString(rest) {
			return body[:at[3]] + " " + rest
		}
	}
	return body
}

var looseKey = regexp.MustCompile(`(^|[\s(\[,;:])#?([A-Za-z]{2,6})(-+| ?[#_–—] ?| - | |)([0-9]{1,9})\b`)

// TidyKeys writes the other spellings of a key, such as "atl2", "ATL 2", "ATL--2" and "#ATL-2", as ATL-2. It only touches the
// given projects, and needs capitals when there is a space, because "web 2" is usually just words.
func TidyKeys(text string, projects []string) string {
	if strings.Contains(text, "`") {
		return text
	}
	return looseKey.ReplaceAllStringFunc(text, func(found string) string {
		match := looseKey.FindStringSubmatch(found)
		key := strings.ToUpper(match[2])
		// "AATL-43": a doubled first letter is a slip of the finger (ATL-250).
		if !slices.Contains(projects, key) && len(key) > 2 && key[0] == key[1] && slices.Contains(projects, key[1:]) && match[3] == "-" {
			key = key[1:]
		}
		if !slices.Contains(projects, key) || strings.TrimSpace(match[3]) == "" && match[3] != "" && match[2] != key {
			return found
		}
		return match[1] + key + "-" + match[4]
	})
}

// bareNumber is a number alone: the whole message, as in "@Pilot 234", or one written "#234".
var bareNumber = regexp.MustCompile(`^\s*#?([0-9]{1,9})\s*[.?!]?\s*$|(?:^|[\s(\[,;:])#([0-9]{1,9})\b`)

// BareNumber finds a work item named by its number alone and gives where that number is written. The caller looks for
// it in the sender's projects and names the item with NameNumber when only one has it.
func BareNumber(text string) (number string, at []int) {
	if strings.Contains(text, "`") {
		return "", nil
	}
	match := bareNumber.FindStringSubmatchIndex(text)
	if match == nil {
		return "", nil
	}
	at = match[2:4]
	if at[0] < 0 {
		at = match[4:6]
	}
	number = text[at[0]:at[1]]
	if at[0] > 0 && text[at[0]-1] == '#' {
		at = []int{at[0] - 1, at[1]}
	}
	return number, at
}

// NameNumber writes the key in place of the number BareNumber found.
func NameNumber(text string, at []int, key string) string {
	return text[:at[0]] + key + text[at[1]:]
}
