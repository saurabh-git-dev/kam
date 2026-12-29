package commands

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"kam/internal/platform/support"
)

type Message struct {
	Author string
	Text   string
	Files  []string
	At     time.Time
}

type Quote struct{ Author, Text string }

// Discussion is a thread sorted by rules. It picks out and orders what people wrote, and never rewrites it.
type Discussion struct {
	Intent    Intent
	Points    []Quote
	Questions []Quote
	Messages  int // How many messages say something, and how many of them fit in the description.
	Included  int
	Details   string // The description: points, questions, links and then the messages.
}

const (
	maxQuote   = 240
	maxMessage = 600
)

var (
	filler   = rule(`(?:(?:thanks?|thank you|thx|ty|ok|okay|k|cool|nice|great|awesome|perfect|lol|haha+|got it|sounds good|will do|cheers|bump|ping|\+1|any updates?|hi|hello|hey|good (?:morning|afternoon|evening))(?: (?:so much|a lot|all|team|everyone|folks|guys|there|on this|again))*[\s,.!?]*|:[a-z0-9_+'-]+:\s*|[\s\x{2190}-\x{2BFF}\x{FE0F}\x{1F000}-\x{1FAFF}]+)+`)
	greeting = regexp.MustCompile(`(?i)^(?:(?:hi|hello|hey|good (?:morning|afternoon|evening))(?: (?:all|team|everyone|folks|guys|there))?|@(?:here|channel|everyone))[\s,.!:;–—-]+`)
	sentence = regexp.MustCompile(`[^.!?\n]+(?:[.!?]+[^\s.!?][^.!?\n]*)*[.!?]*`)

	notable = regexp.MustCompile(`(?i)\b(?:(?:we|i)(?:'ve| have)? (?:decided|agreed)|decided (?:to|on)|agreed (?:to|on|that)|decision(?: is)?|go(?:ing)? with|we(?:'ll| will| should| need to| must| have to)|the (?:plan|problem|issue|cause|reason|fix|solution) (?:is|was)|root cause|caused by|because of|steps to reproduce|repro(?:duce)?|(?:happens|fails|breaks|occurs|crashes) (?:only )?(?:on|when|in|if|after|with)|only (?:on|in|when|if|after|with|for)|work ?around|action items?|todo:|deadline|due (?:on|by))\b|\blet['’]?s\b`)
	musing  = regexp.MustCompile(`(?i)\blet['’]?s (?:see|check|wait|hope|talk|discuss|sync|say)\b`)
	links   = regexp.MustCompile(`https?://[^\s<>|]+`)

	determiners = `all|everything|the|this|that|these|those|our|my|whole|entire|full|above|previous|last|of|in`
	talk        = `(?:discussions?|threads?|conversations?|messages|chats?|convo)(?: (?:above|here|(?:in|from|of) (?:this|the|our) (?:thread|discussion|conversation|channel)))?`
	talkNoun    = regexp.MustCompile(`(?i)` + talk)
	talkLast    = regexp.MustCompile(`(?i)` + talk + `$`)
	// Nothing else may follow the noun, so "a task for this thread pool leak" keeps its title.
	talkEnd = `(?:$|\s*[,.:;–—-]|\s+(?:in|on|under|called|titled|named|about|for|to|with|and|as|please|now|then|it|is|should)\b)`
)

// talkRules find a thread named in a message, as in "from this discussion". The thread may be named by its service, as
// in "this <service> thread", so each service has its own, made once.
type talkRules struct{ fromTalk, talkFirst, turnInto *regexp.Regexp }

var talkRulesOf sync.Map

func rulesOfTalk(service string) *talkRules {
	if rules, ok := talkRulesOf.Load(service); ok {
		return rules.(*talkRules)
	}
	words := determiners
	if service != "" {
		words += "|" + regexp.QuoteMeta(service)
	}
	determiner := `(?:(?:` + words + `) )*`
	rules := &talkRules{
		fromTalk:  regexp.MustCompile(`(?is)^(?:(?:by )?(?:(?:based |depending )?on|from|using|out of|with|covering|including|summari[sz]ing|reading) ` + determiner + talk + `|(?:for|about|to cover|of) (?:all |the |this |that |these |our )+` + determiner + talk + `)` + talkEnd),
		talkFirst: regexp.MustCompile(`(?is)^(?:read|summari[sz]e|use|take|go through|look at|look through|check|review) ` + determiner + talk + `[\s,]*(?:and|then|to|&)?\s+(?:then |directly )?(.+)$`),
		turnInto:  regexp.MustCompile(`(?is)^(?:turn|convert|make|summari[sz]e|capture|log|save|file|track|put)(?: up)? (` + determiner + talk + `|this|that|it|all this|all of this)(?: (?:into|to|as|in)(?: an?| the)?| an?)(?: new)?(?: (low|medium|high|urgent)(?:[ -]priority)?)? (work item|task|to-?do|card|ticket|issue|bug(?: report)?|feature(?: request)?|user story|story|epic)\b(.*)$`),
	}
	talkRulesOf.Store(service, rules)
	return rules
}

// aboutDiscussion rewrites the ways to ask for a task from a thread as a plain "create a task" and reports whether
// the thread itself was named. "Turn this into a bug" in a linked thread is about the linked item instead.
func (rules *talkRules) aboutDiscussion(body string, hasItem bool) (string, bool) {
	if match := rules.talkFirst.FindStringSubmatch(body); match != nil && (createRule.MatchString(match[1]) || rules.turnInto.MatchString(match[1])) {
		body, _ = rules.aboutDiscussion(match[1], false)
		return body, true
	}
	match := rules.turnInto.FindStringSubmatch(body)
	if match == nil {
		return body, false
	}
	named := talkLast.MatchString(match[1])
	if !named && hasItem || itemKey.MatchString(match[4]) {
		return body, false
	}
	return strings.Join(strings.Fields("create a "+match[2]+" "+match[3]), " ") + match[4], true
}

// Discuss builds new work from a thread of the chat service. What the request already says, such as a title or
// priority, wins.
func Discuss(request Intent, messages []Message, limit int, service string) Discussion {
	result := Discussion{Intent: request}
	intent := &result.Intent
	var kept []Message
	answered := make([]bool, 0, len(messages))
	for i, message := range messages {
		message.Text = support.LeaveOutSecrets(strings.TrimSpace(message.Text))
		if message.Text == "" && len(message.Files) == 0 || filler.MatchString(message.Text) && len(message.Files) == 0 {
			continue
		}
		// A question counts as answered when the next person replies with something other than a question.
		reply := false
		for _, next := range messages[i+1:] {
			if next.Author != message.Author {
				reply = !strings.HasSuffix(strings.TrimSpace(next.Text), "?")
				break
			}
		}
		kept, answered = append(kept, message), append(answered, reply)
	}

	result.Messages = len(kept)
	subject := subjectOf(kept)
	if subject >= 0 {
		text := greeting.ReplaceAllString(kept[subject].Text, "")
		if intent.Text == "" {
			intent.Text, _ = NameWork(text)
		}
		if intent.Type == "task" && broken.MatchString(text) {
			intent.Type = "bug"
		} else if intent.Type == "task" && wished.MatchString(text) {
			intent.Type = "story"
		}
	}
	result.sort(request.Command, kept, subject)
	for i, message := range kept {
		for _, part := range sentence.FindAllString(message.Text, -1) {
			part = strings.TrimSpace(part)
			if strings.HasSuffix(part, "?") && !answered[i] && len(strings.Fields(part)) > 2 && len(result.Questions) < 5 {
				result.Questions = append(result.Questions, Quote{message.Author, shorten(part, maxQuote)})
			}
		}
	}
	result.Details = result.describe(kept, limit, service)
	return result
}

func subjectOf(messages []Message) int {
	fallback := -1
	for i, message := range messages {
		text := strings.TrimSpace(visible(greeting.ReplaceAllString(message.Text, "")))
		if message.Text == support.SecretLeftOut || text == "" {
			continue
		}
		if fallback < 0 {
			fallback = i
		}
		if len(strings.Fields(text)) >= 3 && !strings.HasSuffix(text, "?") {
			return i
		}
	}
	return fallback
}

func (d *Discussion) sort(command string, messages []Message, subject int) {
	rank := map[string]int{"low": 1, "medium": 2, "high": 3, "urgent": 4}
	intent, asked := &d.Intent, ""
	if asked, _ = triage(command); asked == "" {
		asked = intent.Changes.Priority
	}
	priority, soon := "", false
	for i, message := range messages {
		found, _ := triage(message.Text)
		switch {
		case calm.MatchString(message.Text) && found == "low":
			priority = "low" // "It's not urgent after all" takes back what was said before.
		case found == "low" && i != subject:
		case rank[found] > rank[priority]:
			priority = found
		}
		soon = soon || planned.MatchString(message.Text)
		for _, part := range sentence.FindAllString(message.Text, -1) {
			part = strings.TrimSpace(part)
			if message.Text != support.SecretLeftOut && len(d.Points) < 8 && !strings.HasSuffix(part, "?") && len(strings.Fields(part)) > 2 && notable.MatchString(strings.ReplaceAll(part, "’", "'")) && !musing.MatchString(part) {
				d.Points = append(d.Points, Quote{message.Author, shorten(part, maxQuote)})
			}
		}
	}
	if asked != "" {
		priority = asked
	}
	intent.Changes.Priority = priority
	switch {
	case toBacklog.MatchString(command):
		intent.Group = "backlog"
	case toTodo.MatchString(command), rank[priority] >= 3, priority != "low" && (soon || planned.MatchString(command)):
		intent.Group = "unstarted"
	// Only the request itself can put the work aside: "maybe" in a discussion is ordinary talk.
	case priority == "low", later.MatchString(command):
		intent.Group = "backlog"
	default:
		intent.Group = "unstarted"
	}
}

// describe writes the description within limit characters. Messages that do not fit stay in the linked thread.
func (d *Discussion) describe(messages []Message, limit int, service string) string {
	var out strings.Builder
	list := func(heading string, lines []string) {
		if len(lines) == 0 {
			return
		}
		out.WriteString(heading + "\n- " + strings.Join(lines, "\n- ") + "\n\n")
	}
	quotes := func(all []Quote) (lines []string) {
		for _, quote := range all {
			lines = append(lines, quote.Author+": "+strings.Join(strings.Fields(quote.Text), " "))
		}
		return lines
	}
	list("Key points", quotes(d.Points))
	list("Open questions", quotes(d.Questions))
	var attached []string
	size := 0
	for _, message := range messages {
		for _, link := range append(links.FindAllString(message.Text, -1), message.Files...) {
			link = strings.TrimRight(link, ".,;:!?)")
			if len(attached) < 8 && size+len(link) < 600 && !slices.Contains(attached, link) {
				attached, size = append(attached, link), size+len(link)
			}
		}
	}
	list("Links and files", attached)

	// The sections above can fill the description when people write a lot. They come first because they matter most.
	const room = 80 // For the line that counts what was left out.
	head := strings.TrimSpace(shorten(out.String(), limit-room))
	lines := []string{}
	used := utf8.RuneCountInString(head) + room + 40
	for _, message := range messages {
		text := shorten(message.Text, maxMessage)
		if len(message.Files) > 0 {
			text = strings.TrimSpace(text + " [" + strings.Join(message.Files, ", ") + "]")
		}
		line := message.Author + ", " + message.At.UTC().Format("2 Jan 15:04") + ": " + text
		if used += utf8.RuneCountInString(line) + 1; used > limit {
			break
		}
		lines = append(lines, line)
	}
	body := head
	if len(lines) > 0 {
		body += "\n\nDiscussion (times in UTC)\n" + strings.Join(lines, "\n")
	}
	d.Included = len(lines)
	if left := len(messages) - len(lines); left > 0 {
		body += fmt.Sprintf("\n\n%d more in the linked %s thread.", left, service)
	}
	return strings.TrimSpace(body)
}

func shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	cut := string(runes[:limit-1])
	if at := strings.LastIndexAny(cut, " \n"); at > len(cut)/2 {
		cut = cut[:at]
	}
	return strings.TrimRight(cut, " \n,;:") + "…"
}

func talkStop(title string, match []int) int {
	nouns := talkNoun.FindAllStringIndex(title[:match[1]], -1)
	return nouns[len(nouns)-1][1]
}
