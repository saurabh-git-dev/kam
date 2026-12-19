package intent

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// New work is sorted from the sender's words. These are starting values: the draft shows them before anything is saved.
var (
	calm = regexp.MustCompile(`(?i)\b(?:not|isn't|isnt|nothing|no longer|never)\s+(?:that |very |really |super |so |too )?(?:urgent|critical|important|a priority|a blocker)\b|\bno (?:rush|hurry)\b`)

	urgent = regexp.MustCompile(`(?i)\b(?:urgent(?:ly)?|asap|as soon as possible|critical|immediately|right away|emergency|blocker|showstopper|outage|data loss|top priority|` +
		`blocking (?:us|users|customers|clients|everyone|the release|production)|security (?:issue|hole|bug|breach|vulnerability)|` +
		`(?:site|website|portal|production|prod|app|server|api|service|database) (?:is |are |has been |went |goes )?(?:completely |fully )?down)\b`)
	high   = regexp.MustCompile(`(?i)\b(?:high[ -]priority|important|serious|severe|major (?:issue|bug|problem)|(?:many|all|several|multiple|most) (?:of our )?(?:users|customers|clients))\b`)
	medium = regexp.MustCompile(`(?i)\b(?:medium|normal)[ -]priority\b`)
	low    = regexp.MustCompile(`(?i)\b(?:low[ -]priority|minor (?:issue|bug|thing|fix|problem|glitch|change)|cosmetic|nice to have|would be nice|some ?day|eventually|whenever|when (?:we|you|someone) (?:have|has|get|gets) (?:some )?time|typo)\b`)

	planned = regexp.MustCompile(`(?i)\b(?:today|tonight|tomorrow|soon|quickly|this (?:week|sprint|cycle|morning|afternoon)|(?:before|for) (?:the |our )?(?:next )?(?:release|launch|demo)|` +
		`(?:need|needs|have|has|must|should)(?: to)?(?: be)? (?:fix(?:ed)?|solved?|resolved?|address(?:ed)?|handled?))\b`)
	toBacklog = regexp.MustCompile(`(?i)\b(?:in|to|into|for|on) (?:the |our )?backlog\b`)
	// Words that put new work aside for later. Without them it starts in Todo.
	later  = regexp.MustCompile(`(?i)\b(?:later|some ?day|some ?time|ideas?|maybe|nice to have|would be nice|backlog|low[ -]priority|not now|not urgent|no rush|no hurry|eventually|whenever|in the future|one day|parking lot|wishlist|wish list)\b`)
	toTodo = regexp.MustCompile(`(?i)\b(?:in|to|into|on|as) (?:the |our )?(?:to-?do)\b(?: list)?`)

	broken = regexp.MustCompile(`(?i)\b(?:bugs?|issues?|problems?|defects?|glitch(?:es|y)?|laggy|unresponsive|broken|breaks?|breaking|crash(?:es|ed|ing)?|errors?|fail(?:s|ed|ing|ure)?|exception|regression|freez(?:es|ing)|stuck|timeouts?|times out|(?:doesn|isn|won|can|didn)['’]?t|not (?:working|loading|responding|opening|showing|saving)|stopped working|wrong|missing|down|500|404)\b`)
	wished = regexp.MustCompile(`(?i)\b(?:features?|enhancements?)\b`)
)

// Triage suggests a priority and the kind of status: "unstarted" (Todo) for new work, "backlog" only when the message
// puts it aside for later or calls it low priority.
func triage(text string) (priority, group string) {
	rest := calm.ReplaceAllString(text, " ")
	switch {
	case urgent.MatchString(rest):
		priority = "urgent"
	case high.MatchString(rest):
		priority = "high"
	case medium.MatchString(rest):
		priority = "medium"
	case rest != text || low.MatchString(rest):
		priority = "low"
	}
	switch {
	case toBacklog.MatchString(text):
		group = "backlog"
	case toTodo.MatchString(text), priority == "urgent", priority == "high":
		group = "unstarted"
	case priority == "low" || later.MatchString(text):
		group = "backlog"
	default:
		group = "unstarted"
	}
	return priority, group
}

const when = `(?:urgently|urgent|asap|soon|quickly|immediately|right away|as soon as possible|today|tomorrow|this week|now|please|first)`

var (
	opening = regexp.MustCompile(`(?i)^(?:there(?:'s|’s| is| are| was| were| seems to be)|we (?:have|found|see|noticed|got)|i(?:'ve|’ve| have)? (?:have|found|noticed|see|got)|found|noticed)\s+(?:(?:one|an?|some|another)\s+)?`)
	// "…, we need to fix that urgently" says how soon, not what is wrong.
	closing = regexp.MustCompile(`(?is)[\s,.;:–—-]+(?:and |so |but |please )*(?:we|i|you|someone|somebody|it|this|that|these|they)\s+(?:really |urgently )?(?:need|needs|have|has|must|should)\s+(?:to )?(?:be )?(?:urgently |quickly )?(?:fix(?:ed)?|look(?:ed)?|solved?|resolved?|address(?:ed)?|handled?|sort(?:ed)?|check(?:ed)?)(?: (?:into|at|out))?(?: (?:this|that|it|these|them))?(?:[\s,]+` + when + `)*[\s.!]*$`)
	hurry   = regexp.MustCompile(`(?is)(?:[\s,.;:–—-]+(?:and |but )?(?:(?:it's|it’s|its|it is|this is|that's|that is|is)\s+)?(?:very |super |really |quite )?(?:not )?(?:urgent(?:ly)?|asap|critical|important|immediately|right away|as soon as possible|no rush|no hurry|(?:high|low|medium|top)[ -]priority))+[\s.!]*$`)
)

var (
	vagueTitle = regexp.MustCompile(`(?i)^(?:(?:an?|the|some|few|quick|small|latest|recent|new|weekly|daily|project|team|status|important) )*(?:updates?|notes?|changes|fyi|heads[ -]?up|summary|announcements?|info|information|status|recap|news|details)\W*$`)
	listMark   = regexp.MustCompile(`^\s*(?:[-*•◦]|[0-9]{1,2}[.)])\s+`)
)

const titleLength = 80 // A message may be one long paragraph. Past this, the title stops at the first sentence.

// NameWork gives a message a short title. Whatever the title leaves out is kept by putting the full message in the
// description.
func NameWork(text string) (title, details string) {
	text = strings.TrimSpace(text)
	first, rest, _ := strings.Cut(text, "\n")
	rest = strings.TrimSpace(rest)
	// "A few updates:" names nothing, so the next line does.
	vague := vagueTitle.MatchString(first) && rest != ""
	if vague {
		first, _, _ = strings.Cut(rest, "\n")
	}
	first = listMark.ReplaceAllString(greeting.ReplaceAllString(first, ""), "")
	short, trimmed := shortTitle(strings.TrimRight(first, " ?!.,;:"))
	if utf8.RuneCountInString(short) > titleLength {
		if parts := sentence.FindAllString(short, -1); len(parts) > 1 && len(strings.Fields(parts[0])) >= 3 {
			short = strings.TrimRight(strings.TrimSpace(parts[0]), " ?!.,;:")
		}
		short, trimmed = shorten(short, titleLength+40), true
	}
	if trimmed || vague {
		rest = text
	}
	return splitTitle(short + "\n" + rest)
}

// shortTitle keeps the subject of a message. It reports whether words were left out, so the caller can keep them
// in the description.
func shortTitle(text string) (string, bool) {
	short := strings.TrimSpace(hurry.ReplaceAllString(closing.ReplaceAllString(hurry.ReplaceAllString(text, ""), ""), ""))
	trimmed := short != strings.TrimSpace(text)
	if opened := opening.ReplaceAllString(short, ""); opened != short {
		short = opened // "There is one" carries nothing worth keeping.
	}
	if len(strings.Fields(short)) < 2 {
		return text, false
	}
	return short, trimmed
}
