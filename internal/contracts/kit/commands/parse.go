package commands

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

type Action string

const (
	Unsure  Action = "unsure"
	Ignore  Action = "ignore"
	Help    Action = "help"
	Secret  Action = "secret"
	Show    Action = "show"
	Find    Action = "find"
	Comment Action = "comment"
	Change  Action = "change"
	Create  Action = "create"
	Link    Action = "link"
	Unlink  Action = "unlink"
	Report  Action = "report"
)

type Status struct {
	ID, Name, Group string
	Aliases         []string
}

type Person struct{ ID, Name string }

type Context struct {
	Items      []string // Work items named in the message that exist.
	Unknown    bool     // The message names something like a work item that was not found.
	ThreadItem string   // The only work item linked to this thread.
	Statuses   []Status // Of the one item this is about.
	People     []Person
	Projects   []string
	Today      time.Time // Where the sender is. Without it, dates are not understood.
	Service    string    // The name of the chat service, as people call it in a message.
}

// Changes holds at most one value per field. Due is a day such as 2026-12-31, or "none". An assignee is a person's ID, "me"
// or "none"; Member is a member of the chat service.
type Changes struct {
	Status        string
	StatusOptions []Status
	Priority      string
	Type          string
	Member        string
	Assignee      string
	Due           string
}

func (c Changes) empty() bool {
	return c.Status == "" && len(c.StatusOptions) == 0 && c.Priority == "" && c.Type == "" && c.Member == "" && c.Assignee == "" && c.Due == ""
}

// Intent is the result. Certain means it is safe to save now, with an undo, instead of asking first.
type Intent struct {
	Action     Action
	Certain    bool
	Items      []string
	Changes    Changes
	Text       string // The comment, title or search words.
	Details    string // More text for a new item.
	Type       string
	FromThread bool
	Command    string // The whole instruction, which may also say how urgent it is.
	Group      string // The kind of status new work should start in.
	Project    string
	Named      Named
	Rule       string
	// Greeting is the kind of greeting of a message that is only one: thanks, hello, morning or praise.
	Greeting string
}

// Asks says that the message asks for an answer in words, as a question or a summary does. The rules can only search
// for its words or show the item it names, so an AI that is on answers it better.
func (i Intent) Asks() bool { return i.Rule == "question" || i.Rule == "summary" }

type Named struct {
	Status   string   // The words used, such as "todo" or "in review".
	Labels   []string // As written, such as "Need Information".
	Assignee string   // "me", a member of the chat service such as @member:U123, or a name.
	Project  string   // A key that is none of the sender's writable projects. The bot never says whether it exists.
	Unclear  []string // Things the message names twice, such as two statuses.
}

func (n Named) Empty() bool {
	return n.Status == "" && len(n.Labels) == 0 && n.Assignee == "" && n.Project == "" && len(n.Unclear) == 0
}

type Label struct{ ID, Name string }

type Choices struct {
	Project  string
	Statuses []Status
	Labels   []Label
	People   []Person          // Who may be assigned in the project.
	Me       string            // The sender.
	Service  string            // The name of the chat service, for the texts.
	Members  map[string]Person // Members of the chat service who connected their kam account.
	// The names in the service of members who didn't, so "@Nora" can still find Nora Shah by name.
	Names map[string]string
}

// Matched holds what was found. Missing says plainly what wasn't, so nothing is saved by a wild guess. Guesses names
// each close but not exact match, so a wrong one is visible and Undo fixes it.
type Matched struct {
	Status   *Status
	Labels   []Label
	Assignee *Person
	Missing  []string
	Guesses  []string
	Close    Close
}

type Close struct {
	Status, Assignee bool
	Statuses         []Status
	Labels           []LabelChoice // One for each label that didn't match one thing.
	People           []Person
}

type LabelChoice struct {
	Wanted     string
	Candidates []Label
}

// MatchNamed finds each named value in the project: a status by name, alias or kind; a label and a person by the
// closest name (see closeness), a person also by their account in the chat service. Only one clearly closest candidate is used.
func MatchNamed(named Named, choices Choices) Matched {
	var found Matched
	found.Missing = append(found.Missing, named.Unclear...)
	in := " in " + choices.Project
	if named.Status != "" {
		p := parser{Statuses: choices.Statuses}
		statuses := p.status(named.Status)
		if len(statuses) == 0 {
			statuses = p.status("in " + named.Status)
		}
		switch len(statuses) {
		case 0:
			found.Missing, found.Close.Status = append(found.Missing, "the status “"+named.Status+"”"+in), true
		case 1:
			found.Status = &statuses[0]
		default:
			found.Close.Status, found.Close.Statuses = true, statuses
			var names []string
			for _, status := range statuses {
				names = append(names, status.Name)
			}
			found.Missing = append(found.Missing, "“"+named.Status+"”, which fits "+strings.Join(names, " and "))
		}
	}
	for _, wanted := range named.Labels {
		labels, score := closest(choices.Labels, func(label Label) []string { return []string{label.Name} }, wanted, false)
		switch {
		case len(labels) == 1 && !slices.Contains(found.Labels, labels[0]):
			found.Labels = append(found.Labels, labels[0])
			if score > 0 {
				found.Guesses = append(found.Guesses, "“"+wanted+"” as "+labels[0].Name)
			}
		case len(labels) == 1:
		case len(labels) == 0:
			found.Missing = append(found.Missing, "the label “"+wanted+"”"+in)
			found.Close.Labels = append(found.Close.Labels, LabelChoice{Wanted: wanted})
		default:
			found.Close.Labels = append(found.Close.Labels, LabelChoice{Wanted: wanted, Candidates: labels})
			var names []string
			for _, label := range labels {
				names = append(names, label.Name)
			}
			found.Missing = append(found.Missing, "“"+wanted+"”, which fits "+strings.Join(names, " and "))
		}
	}
	if who := named.Assignee; who != "" {
		person, guess, missing := choices.person(who)
		if missing != "" {
			found.Missing, found.Close.Assignee = append(found.Missing, missing), true
			if !strings.HasPrefix(who, "@") || !personMark.MatchString(who) {
				found.Close.People, _ = closest(choices.People, personNames, who, true)
			}
		} else {
			found.Assignee = &person
			if guess {
				found.Guesses = append(found.Guesses, "“"+strings.TrimPrefix(strings.TrimPrefix(who, MemberMark), "@")+"” as "+person.Name)
			}
		}
	}
	return found
}

func (choices Choices) person(who string) (Person, bool, string) {
	low := strings.ToLower(who)
	if low == "me" || low == "myself" {
		for _, person := range choices.People {
			if person.ID == choices.Me {
				return person, false, ""
			}
		}
		return Person{}, false, "you, because you can't be assigned in " + choices.Project
	}
	if match := personMark.FindStringSubmatch(who); strings.HasPrefix(who, "@") && match != nil {
		member := match[1]
		if linked, ok := choices.Members[member]; ok {
			for _, person := range choices.People {
				if person.ID == linked.ID {
					return person, false, ""
				}
			}
			return Person{}, false, linked.Name + ", who can't be assigned in " + choices.Project
		}
		name := choices.Names[member]
		if name == "" {
			return Person{}, false, who + ", who hasn't connected " + choices.Service + " to " + product.Name + " yet"
		}
		people, _ := closest(choices.People, personNames, name, true)
		if len(people) != 1 {
			return Person{}, false, who + ", who hasn't connected " + choices.Service + " to " + product.Name + ", and no one called " + name + " can be assigned in " + choices.Project
		}
		return people[0], true, ""
	}
	people, _ := closest(choices.People, personNames, who, true)
	switch len(people) {
	case 1:
		// Anything but the full name, even a first name, is said back.
		return people[0], !strings.EqualFold(strings.Join(strings.Fields(people[0].Name), " "), strings.Join(strings.Fields(who), " ")), ""
	case 0:
		return Person{}, false, "“" + who + "”, because no one by that name can be assigned in " + choices.Project
	}
	var names []string
	for _, person := range people {
		names = append(names, person.Name)
	}
	return Person{}, false, "“" + who + "”, which fits " + strings.Join(names, " and ")
}

func personNames(person Person) []string {
	name := strings.TrimSpace(person.Name)
	given, _, _ := strings.Cut(name, " ")
	return []string{name, given}
}

// closest keeps the candidates at the best closeness, and that closeness: 0 the same name in any case, 1 the same
// words but for a plural or word ending, 2 each word the start of the candidate's word (a person also by the start of
// their name), 3 a small typo. Nothing farther counts, and a tie is left for the sender to choose.
func closest[T any](candidates []T, names func(T) []string, wanted string, person bool) ([]T, int) {
	wanted = strings.Join(strings.Fields(strings.ToLower(strings.Trim(wanted, "@"))), " ")
	if wanted == "" {
		return nil, -1
	}
	for score := 0; score <= 3; score++ {
		var found []T
		for _, candidate := range candidates {
			if slices.ContainsFunc(names(candidate), func(name string) bool { return near(name, wanted, score, person) }) {
				found = append(found, candidate)
			}
		}
		if len(found) > 0 {
			return found, score
		}
	}
	return nil, -1
}

func near(name, wanted string, score int, person bool) bool {
	name = strings.Join(strings.Fields(strings.ToLower(name)), " ")
	switch score {
	case 0:
		return name == wanted
	case 1:
		return stem(name) == stem(wanted)
	case 2:
		if person {
			return len(wanted) >= 3 && strings.HasPrefix(name, wanted)
		}
		have, want := strings.Fields(stem(name)), strings.Fields(stem(wanted))
		if len(have) != len(want) {
			return false
		}
		for i := range want {
			if len(want[i]) < 3 && want[i] != have[i] || !strings.HasPrefix(have[i], want[i]) {
				return false
			}
		}
		return true
	}
	limit := 1
	if len(wanted) > 8 {
		limit = 2
	}
	return len(wanted) >= 4 && distance(stem(name), stem(wanted)) <= limit
}

// stem lets "Need Information" find "Needs Information", "Bugs" find "Bug" and "Blocking" find "Blocked".
func stem(name string) string {
	words := strings.Fields(strings.ToLower(name))
	for i, word := range words {
		for _, ending := range []string{"ing", "ed", "es", "s"} {
			if len(word)-len(ending) >= 3 && strings.HasSuffix(word, ending) && !strings.HasSuffix(word, "ss") {
				word = strings.TrimSuffix(word, ending)
				break
			}
		}
		words[i] = word
	}
	return strings.Join(words, " ")
}

func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(x); i++ {
		previous := row[0]
		row[0] = i
		for j := 1; j <= len(y); j++ {
			current := row[j]
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			row[j] = min(row[j]+1, row[j-1]+1, previous+cost)
			previous = current
		}
	}
	return row[len(y)]
}

const (
	noun    = `(?:work items?|tasks?|bugs?|story|stories|epics?|items?|tickets?|issues?|cards?)`
	refText = `(?:(?:the |this |that )?(?:` + noun + ` )?§|(?:this|that|the) ` + noun + `|this|that|it)`
)

// The kinds of greeting a message that is only chatter can be, which a chat service answers with a reaction.
var greetings = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"thanks", regexp.MustCompile(`^(?:thanks?|thank you|thx|ty|cheers)\b`)},
	{"morning", regexp.MustCompile(`^good morning\b`)},
	{"afternoon", regexp.MustCompile(`^good afternoon\b`)},
	{"evening", regexp.MustCompile(`^good evening\b`)},
	{"night", regexp.MustCompile(`^(?:good ?night|gn|sweet dreams)\b`)},
	{"bye", regexp.MustCompile(`^(?:bye|goodbye|good bye|see (?:you|ya)|cya|ttyl|later|take care|have a (?:good|nice|great) (?:day|evening|night|weekend|one))\b`)},
	{"hello", regexp.MustCompile(`^(?:hi|hello|hey|howdy|yo)\b`)},
	{"praise", regexp.MustCompile(`^(?:cool|nice|great|awesome|perfect|well done|good (?:job|work|bot))\b`)},
}

// greetingOnly is a message that is nothing but greetings, thanks or praise, with emoji at most.
var greetingOnly = rule(`(?:(?:thanks?|thank you|thx|ty|cheers|hi|hello|hey|howdy|yo|good (?:morning|afternoon|evening|job|work|bot)|good ?night|gn|sweet dreams|bye|goodbye|good bye|see (?:you|ya)|cya|ttyl|later|take care|have a (?:good|nice|great) (?:day|evening|night|weekend|one)|nice|great|awesome|perfect|well done)` +
	`(?: (?:so much|a lot|all|everyone|team|folks|there|pilot|again|bot|very much|work|one|later|soon|tomorrow|for now))*` +
	`(?:[\s,.!]+(?:that|this) (?:helps|helped|is helpful|was helpful)|[\s,.!]+(?:much )?appreciated)?` +
	`(?:[\s,.!?]+|:[a-z0-9_+'-]+:|[\x{2190}-\x{2BFF}\x{FE0F}\x{1F000}-\x{1FAFF}])*)+`)

// greetingKind is the kind of greeting of a message that is only chatter, or "" for one that is none, such as "ok".
func greetingKind(low string) string {
	for _, one := range greetings {
		if one.re.MatchString(low) {
			return one.kind
		}
	}
	return ""
}

func rule(pattern string) *regexp.Regexp { return regexp.MustCompile(`(?is)^(?:` + pattern + `)$`) }

var (
	polite     = regexp.MustCompile(`(?i)^(?:hey|hi|hello|ok|okay|pilot|@pilot|please|pls|plz|kindly|thanks|(?:can|could|would|will) (?:you|u)|i want you to|i'd like you to|i need you to|go ahead and|let's|lets)\b[\s,:;!.-]*`)
	politeTail = regexp.MustCompile(`(?i)[\s,]+(?:please|pls|plz|thanks|thank you|thx|ty|for me|now|asap|right away)$`)
	// An emoji alone, such as "👍" or a workspace's own written :name:, says nothing to act on.
	onlyEmoji = regexp.MustCompile(`^(?:[^\p{L}\p{N}§]|:[a-z0-9_+'-]+:)+$`)
	helpText  = rule(`help|commands|usage|what can you do|how do you work|how does this work`)
	chatter   = rule(`(?:thanks?|thank you|thx|ty|cool|nice|great|good (?:job|work|bot|morning)|well done|awesome|perfect|yes|no|yep|nope|ok|okay|hi|hello|hey|lol|got it|never ?mind|sounds good|nice work|cheers)(?: (?:so much|a lot|all|everyone|pilot|again|bot|very much))*`)

	question  = regexp.MustCompile(`(?i)^(?:what|whats|what's|who|whos|who's|when|where|why|how|which|is|are|was|were|does|do|did|has|have|should|shall|can|could|will|would|any|anyone|anybody|status of|tell me)\b`)
	hesitant  = regexp.MustCompile(`(?i)\b(?:maybe|perhaps|might|guess|think|thinking|probably|possibly|not sure|unsure|wonder|wondering|should|could|would|if|unless|hopefully|assume|supposedly|or)\b`)
	negative  = regexp.MustCompile(`(?i)\b(?:not|never|no longer|cannot|without|nothing|\w+n['’]t|dont|doesnt|isnt|wont|cant|didnt|hasnt)\b`)
	addressed = regexp.MustCompile(`(?i)\b(?:you|your|u|pilot)\b`)
	directive = regexp.MustCompile(`(?i)^(?:mark|set|move|change|switch|update|edit|put|make|turn|flag|assign|reassign|unassign|give|close|complete|finish|resolve|reopen|cancel|delete|remove|archive|merge|deploy|remind|ping|notify|tell|ask|show|find|search|open|get|view|list|create|add|log|file|raise|link|unlink|sync|unsync|detach|disconnect|attach|connect|track|comment|note|start|stop|block|unblock|undo|revert|rename|split|duplicate|copy|plan|summari[sz]e|draft|snooze|schedule|prioriti[sz]e|bump|lower|increase|write|leave|post|do not|don't|dont|never)\b`)
	instructs = regexp.MustCompile(`(?i)\b(?:mark|set|move|assign|reassign|close|reopen|cancel|delete)\b`)

	// "We are reviewing it for ATL-42" names the item only to say where the comment goes. "Working on ATL-42" needs it.
	refLast  = regexp.MustCompile(`(?i)^(.*?)(\S+?)(?:[\s,;:–—-]+(?:for|on|about|regarding|re:?) (?:(?:the |this |that )?` + noun + ` )?§|\s*[(\[]§[)\]]|\s*[,;:–—-]\s*§)[\s.!]*$`)
	needsRef = regexp.MustCompile(`(?i)^(?:work(?:s|ed|ing)?|wait(?:s|ed|ing)?|depend(?:s|ed|ing|ent)?|bas(?:ed|es|ing)|block(?:s|ed|ing)?|look(?:s|ed|ing)?|focus(?:ed|es|ing)?|ask(?:s|ed|ing)?|hold(?:s|ing)?|same|is|are|was|be|not|and|or|as|except|also|only|just|than|instead)$`)
	refStart = regexp.MustCompile(`(?i)^(?:(?:for|on|in|about|regarding|re:?) (?:(?:the |this |that )?` + noun + ` )?§|[(\[]§[)\]])`)
	mentions = regexp.MustCompile(`^(?:@\S+[\s,:]*)+`)

	refFirst   = regexp.MustCompile(`(?i) ?(?:\b(?:of|for|on|from) )?(?:(?:the |this |that )?(?:` + noun + ` )?§(?:'s|’s)?)`)
	refPronoun = regexp.MustCompile(`(?i) (?:(?:of|for|on|from) )?(?:(?:this|that|the) ` + noun + `|this|that|it)\b`)
	changeVerb = rule(`(?:mark|set|move|change|switch|update|put|make|turn|flag|transition|bump|raise|lower)(?: (.+))?`)
	changeBody = rule(`(?:the |its )?(?:(status|state|column|priority|type|kind|assignee|owner) ?)?(?:(?:back )?(?:to|as|into|in|under) |[:=] ?)?(?:an? |the |be )?(.+?)(?: (priority|status|state|column|type))?`)
	assignVerb = rule(`(?:assign|reassign|give|hand)(?: (?:over ))?(?: to)? (.+?)(?: to)?`)
	unassign   = rule(`unassign|(?:remove|clear)(?: the)? (?:assignee|owner)(?: from)?`)
	lifecycle  = rule(`(complete|finish|resolve|close|close out|cancel|start|start work on|start working on|begin|reopen|re-open)`)
	stateWords = rule(refText + ` (?:is |are |was |has been |should be |can be |needs? to be |looks |seems |= ?|: ?|-+> ?|→ ?|=> ?)?(?:now |all |already )?(?:an? |the )?(.+)`)
	doneFirst  = rule(`(done|finished|completed|fixed|resolved|closed|cancelled|canceled)(?: with)? ` + refText)
	opinion    = regexp.MustCompile(`(?i)^(?:i (?:think|guess|believe|suppose)|maybe|perhaps|probably|looks like|seems like|seems)(?: that)? `)

	createRule   = createPattern(nil)
	createTag    = rule(`(task|to-?do|bug|feature|improvement|story|epic) ?: ?(.+)`)
	titleLead    = regexp.MustCompile(`(?is)^(?:called|titled|named|about|for|that says|saying|that|to|:|-|–|—)(?:\s+|$)`)
	titleNothing = rule(`(?:(?:for|from|about|out of) )?(?:this|that|it|here|the above)(?: (?:thread|message|conversation|discussion|one))?`)
	titleProject = regexp.MustCompile(`^(?:in|on|under|to) (?:project )?([A-Z]{2,6})\b[\s:,-]*`)

	commentRule = regexp.MustCompile(`(?is)^(?:(?:add|leave|post|write) )?(?:an? )?(?:comment|note|update)(?: (?:on|to|in|for|about))?(?: (?:the |this )?(?:` + noun + ` )?§| (?:this|that|it)(?: ` + noun + `)?)?(?: (?:that|saying))?\s*[:,–—-]?\s*(.*)$`)
	linkRule    = rule(`(?:link|sync|attach|connect|track|add|tie|file)(?: (?:this|that|it|the))?(?: (?:thread|conversation|discussion|message|chat))?(?: (?:to|with|in|on|under|against))? ` + refText)
	unlinkRule  = rule(`(?:unlink|unsync|stop syncing|detach|disconnect|untrack)(?: (?:this|that|it|the))?(?: (?:thread|conversation|discussion|message|chat))?(?: (?:from|to|and|with))?(?: ` + refText + `)?`)
	showRule    = rule(`(?:(?:show|open|find|get|view|see|display|pull up|look up|lookup|edit|update|details|info|status|comment|search|check|check on|look at)(?: me)?(?: (?:on|of|for|the details of|details of|details for))? )?` + refText +
		`(?: (?:status|details|info|update|eta|progress)(?: (?:please|pls|plz))?)?`)
	// A summary of the thread itself is a different ask: new work filled from the conversation.
	threadWords = regexp.MustCompile(`^(?:this|that|it)$|\b(?:thread|conversation|discussion|chat|messages)\b`)
	summaryRule = rule(`(?:(?:give|get|send|show|tell)(?: me| us)? |(?:can|could) (?:i|we) (?:get|have|see) |i (?:want|need|'d like) |what'?s )?(?:an? |the )?(?:quick |short |brief )?` +
		`(?:summary|summari[sz]e|recap|overview|status update|progress update|tl;?dr)(?: (?:of|on|for|about|regarding))? (?:the )?(.+)`)
	// "Add to ATL-42 that the fix is in review".
	addTo    = regexp.MustCompile(`(?is)^(?:add|mention|note) (?:to|on) (?:the |this )?(?:` + noun + ` )?§(?: that| saying)?\s*[:,–—-]?\s*(.+)$`)
	findRule = rule(`(?:search|find|look for|look up|lookup|list|show me|show|get)(?: me)?(?: for)?(?: (?:all|any|the))? (.+)`)
)

var priorities = map[string]string{"low": "low", "medium": "medium", "med": "medium", "normal": "medium", "high": "high", "urgent": "urgent", "critical": "urgent", "none": "none"}
var types = map[string]string{"task": "task", "bug": "bug", "story": "story", "user story": "story", "epic": "epic", "feature": "story", "improvement": "improvement"}

// Common words for a kind of status. They count only when the project has no status with that exact name.
var statusGroups = map[string][]string{
	"done": {"completed"}, "complete": {"completed"}, "completed": {"completed"}, "finished": {"completed"}, "fixed": {"completed"}, "resolved": {"completed"},
	"in progress": {"started"}, "started": {"started"}, "wip": {"started"}, "ongoing": {"started"}, "being worked on": {"started"},
	"todo": {"unstarted"}, "to do": {"unstarted"}, "to-do": {"unstarted"}, "not started": {"unstarted"}, "backlog": {"backlog"},
	"cancelled": {"cancelled"}, "canceled": {"cancelled"}, "wontfix": {"cancelled"}, "won't do": {"cancelled"}, "won't fix": {"cancelled"},
	"closed": {"completed", "cancelled"},
}
var lifecycleGroups = map[string][]string{
	"complete": {"completed"}, "finish": {"completed"}, "resolve": {"completed"}, "close": {"completed", "cancelled"}, "close out": {"completed", "cancelled"},
	"cancel": {"cancelled"}, "start": {"started"}, "start work on": {"started"}, "start working on": {"started"}, "begin": {"started"},
	"reopen": {"unstarted"}, "re-open": {"unstarted"},
}

// Parse reads a message in plain text, without the markup of its service. When nothing fits it answers Unsure, which is always safe.
func Parse(message string, known Context) Intent {
	if support.LeaveOutSecrets(message) != message {
		return Intent{Action: Secret, Rule: "credential"}
	}
	// A message that is only a greeting or thanks is answered with a reaction; one with anything more is read on.
	if low := strings.ToLower(strings.TrimSpace(message)); greetingOnly.MatchString(low) {
		return Intent{Action: Ignore, Rule: "chatter", Greeting: greetingKind(low)}
	}
	body := strings.TrimSpace(message)
	polished := false
	for {
		next := polite.ReplaceAllString(body, "")
		if next == body || next == "" {
			break
		}
		body, polished = next, true
	}
	asked := strings.HasSuffix(strings.TrimRight(body, " !."), "?")
	said := strings.TrimSpace(body)
	body = strings.TrimSpace(strings.TrimRight(body, " ?!.,;:"))
	for {
		next := politeTail.ReplaceAllString(body, "")
		if next == body {
			break
		}
		body = strings.TrimSpace(next)
	}
	if body == "" {
		return Intent{Action: Help, Rule: "empty"}
	}
	items, fromThread := known.Items, false
	if len(items) == 0 && known.ThreadItem != "" {
		items, fromThread = []string{known.ThreadItem}, true
	}
	p := parser{Context: known, items: items, body: body, said: said, fromThread: fromThread}
	p.low = p.normalize(body)
	intent := p.parse(asked, polished)
	intent.Items = items
	if intent.Action == Create {
		// "Create an ATL task?" asks rather than tells.
		intent.Certain = intent.Certain && !asked
	} else if len(items) != 1 || fromThread && known.Unknown {
		intent.Certain = false
	}
	return intent
}

type parser struct {
	Context
	items      []string
	said       string // The sender's wording, for comments.
	body, low  string // Without trailing politeness, for instructions.
	fromThread bool
}

// member is a member's ID as the message wrote it, which the rules may have lowered.
func (p parser) member(id string) string {
	for _, one := range People(p.said) {
		if strings.EqualFold(one, id) {
			return one
		}
	}
	return id
}

// normalize lowers the text and replaces known work items with §, so each rule is written once.
func (p parser) normalize(text string) string {
	text = itemKey.ReplaceAllStringFunc(visible(text), func(key string) string {
		if slices.Contains(p.Items, strings.ToUpper(key)) {
			return "§"
		}
		return key
	})
	text = strings.ReplaceAll(text, "’", "'")
	return strings.TrimRight(strings.ToLower(strings.Join(strings.Fields(text), " ")), " ?!.,;:")
}

func (p parser) parse(asked, polished bool) Intent {
	low := p.low
	switch {
	case helpText.MatchString(low):
		return Intent{Action: Help, Rule: "help"}
	case chatter.MatchString(low):
		return Intent{Action: Ignore, Rule: "chatter", Greeting: greetingKind(low)}
	case onlyEmoji.MatchString(low):
		return Intent{Action: Ignore, Rule: "chatter"}
	}
	// "Give me a summary of project restructuring": the card of an item shows its status and latest activity, and a
	// topic finds the best match first.
	if match := summaryRule.FindStringSubmatch(low); match != nil && !threadWords.MatchString(match[1]) {
		if strings.Contains(match[1], "§") {
			return Intent{Action: Show, Rule: "summary"}
		}
		return Intent{Action: Find, Text: match[1], Rule: "summary"}
	}
	hasItem := len(p.items) > 0
	if intent, ok := p.create(); ok {
		return intent
	}
	if !hasItem {
		return p.withoutItem(asked)
	}
	if !p.fromThread && showRule.MatchString(low) && strings.Contains(low, "§") {
		return Intent{Action: Show, Rule: "show"}
	}
	// "Can you mark it done?" is a request, but "can we mark it done?" is a question.
	startsAsQuestion := question.MatchString(low) && !strings.HasPrefix(low, "do not ") && !strings.HasPrefix(low, "does not ")
	isQuestion := startsAsQuestion || asked && !polished
	if text := p.comment(); text != "" && !startsAsQuestion {
		return Intent{Action: Comment, Certain: true, Text: text, Rule: "comment"}
	}
	if !isQuestion {
		if changes, certain, ok := p.command(low); ok {
			return Intent{Action: Change, Certain: certain, Changes: changes, Rule: "change"}
		}
		if unlinkRule.MatchString(low) {
			return Intent{Action: Unlink, Certain: true, Rule: "unlink"}
		}
		if linkRule.MatchString(low) && strings.Contains(low, "§") {
			return Intent{Action: Link, Rule: "link"}
		}
		if changes, ok := p.remark(low); ok {
			return Intent{Action: Change, Changes: changes, Text: p.statement(), Rule: "remark"}
		}
	}
	if isQuestion || asked {
		if strings.Contains(low, "§") || regexp.MustCompile(`\b(?:this|it|that)\b`).MatchString(low) {
			return Intent{Action: Show, Rule: "question"}
		}
		return Intent{Action: Find, Text: p.body, Rule: "question"}
	}
	if match := findRule.FindStringSubmatch(low); match != nil && p.fromThread {
		return Intent{Action: Find, Text: match[1], Rule: "find"}
	}
	text := p.statement()
	// An instruction inside a longer sentence, or to someone else, is not a plain comment.
	if directive.MatchString(mentions.ReplaceAllString(p.normalize(text), "")) || directive.MatchString(low) || instructs.MatchString(low) || addressed.MatchString(low) || hesitant.MatchString(low) || len(strings.Fields(text)) < 3 ||
		negative.MatchString(low) && p.mentionsChange(low) {
		return Intent{Action: Unsure, Text: text, Rule: "unclear"}
	}
	return Intent{Action: Comment, Certain: true, Text: text, Rule: "statement"}
}

func (p parser) withoutItem(asked bool) Intent {
	if match := findRule.FindStringSubmatch(p.low); match != nil {
		return Intent{Action: Find, Text: match[1], Rule: "find"}
	}
	if asked || question.MatchString(p.low) {
		return Intent{Action: Find, Text: p.body, Rule: "question"}
	}
	if directive.MatchString(p.low) || p.Unknown || len(strings.Fields(p.low)) < 3 || addressed.MatchString(p.low) && !p.long() {
		return Intent{Action: Unsure, Text: p.body, Rule: "unclear"}
	}
	intent := Intent{Action: Report, Type: "task", Rule: "report"}
	title, due := cutDue(p.said, p.Today)
	intent.Changes.Due = due
	intent.describe(title, p.said)
	// A long message says "can't" or "missing" about many things, so only its title decides the type.
	about := p.low
	if p.long() {
		about = intent.Text
	}
	if broken.MatchString(about) {
		intent.Type = "bug"
	} else if wished.MatchString(about) {
		intent.Type = "story"
	}
	return intent
}

func (p parser) long() bool { return len(strings.Fields(p.low)) > 40 }

func (p parser) create() (Intent, bool) {
	talk := rulesOfTalk(p.Service)
	body, discussed := talk.aboutDiscussion(p.body, len(p.items) > 0)
	kind, priority, title, afterTalk := "", "", "", false
	project, status, unknown := "", "", ""
	if match := createTag.FindStringSubmatch(body); match != nil {
		kind, title = match[1], match[2]
	} else if match := createPattern(p.Projects).FindStringSubmatch(body); match != nil {
		key, word := match[1], strings.ToLower(match[1])
		status, priority, kind, title = strings.ToLower(match[2]+match[4]), strings.ToLower(match[3]), match[5], strings.TrimSpace(match[6])
		// "An ATL todo item" names the project. A word in capitals that is no project the sender can write to stays unknown.
		switch _, isStatus := statusGroups[word]; {
		case key == "":
		case p.project(key) != "":
			project = p.project(key)
		case priorities[word] != "" && word != "none" && priority == "":
			priority = priorities[word]
		case isStatus && status == "":
			status = word
		default:
			unknown = key
		}
	} else {
		return Intent{}, false
	}
	// "File bug ATL-42" names existing work, and "open the task" asks to see one.
	if rest := p.normalize(title); !discussed && !talk.fromTalk.MatchString(title) && (strings.HasPrefix(rest, "§") || rest == "" && len(p.items) > 0 && !strings.Contains(strings.ToLower(body), "new") && !strings.HasPrefix(strings.ToLower(body), "create")) {
		return Intent{}, false
	}
	intent := Intent{Action: Create, Type: "task", Changes: Changes{Priority: priority}, Project: project, Named: Named{Project: unknown}, Rule: "create"}
	switch kind = strings.ToLower(kind); {
	case strings.HasPrefix(kind, "bug"):
		intent.Type = "bug"
	case strings.HasPrefix(kind, "feature"), strings.HasSuffix(kind, "story"):
		intent.Type = "story"
	case kind == "improvement":
		intent.Type = "improvement"
	case kind == "epic":
		intent.Type = "epic"
	}
	for title != "" {
		title = strings.TrimLeft(title, " \t\r\n,")
		if match := titleProject.FindStringSubmatch(title); match != nil && slices.Contains(p.Projects, match[1]) {
			intent.setProject(match[1])
			title = title[len(match[0]):]
			continue
		}
		if at := talk.fromTalk.FindStringIndex(title); at != nil {
			title, discussed, afterTalk = title[talkStop(title, at):], true, true
			continue
		}
		// After "from this discussion" a title needs an introduction. "And mark it urgent" is only read for its priority.
		if afterTalk && !titleLead.MatchString(title) {
			title = ""
			break
		}
		afterTalk = false
		next := titleLead.ReplaceAllString(title, "")
		if next == title || titleNothing.MatchString(title) {
			break
		}
		title = next
	}
	title, stripped := p.instructions(title, &intent)
	// "A todo item" may only mean a task, so a status named later wins.
	if intent.Named.Status == "" {
		intent.Named.Status = status
	}
	if titleNothing.MatchString(title) {
		title, discussed = "", true
	}
	intent.FromThread, intent.Command = discussed, p.said
	// "Task" is a choice, but a ticket or issue can be anything.
	if kind != "task" && intent.Type == "task" && broken.MatchString(title) {
		intent.Type = "bug"
	}
	title, intent.Changes.Due = cutDue(title, p.Today)
	intent.describe(title, p.said)
	if strings.HasPrefix(kind, "to") && createTag.MatchString(body) {
		intent.Group = "unstarted"
	}
	if groups := statusGroups[intent.Named.Status]; len(groups) == 1 {
		intent.Group = groups[0]
	}
	// The title leaves the instructions out, so the description keeps the whole message.
	if stripped {
		intent.Details = strings.TrimSpace(p.said)
	}
	// Only a project named in the message, and a title, make new work safe to save without asking. A long title that
	// left words about labels or people for the description is asked about too.
	intent.Certain = intent.Project != "" && intent.Text != "" && !intent.FromThread && intent.Named.Project == "" && len(intent.Named.Unclear) == 0 &&
		(stripped || !instructionWords.MatchString(intent.Details))
	return intent, true
}

// createPattern reads "create an ATL todo item": the project, a status word and a priority may come before the kind.
// Known keys count in any case. Any other word in capitals may be a project the sender can't write to.
func createPattern(keys []string) *regexp.Regexp {
	project := `(?-i:[A-Z]{2,6})`
	for _, key := range keys {
		project = regexp.QuoteMeta(key) + "|" + project
	}
	words := slices.Collect(maps.Keys(statusGroups))
	slices.SortFunc(words, func(a, b string) int { return len(b) - len(a) })
	for i, word := range words {
		words[i] = regexp.QuoteMeta(word)
	}
	status := `(` + strings.Join(words, "|") + `)`
	return rule(`(?:(?:create|add|open|file|log|raise|report|make|start|new|write|(?:we|i) need|need)(?: me| us)? ?)(?:an? |another |the |some )?(?:new )?` +
		`(?:(` + project + `)(?: project)? )?(?:new )?(?:` + status + ` )?(?:(low|medium|high|urgent)(?:[ -]priority)? )?(?:` + status + ` )?` +
		`(work item|task|to-?do|card|item|ticket|issue|bug(?: report)?|feature(?: request)?|improvement|user story|story|epic)\b(.*)`)
}

func (p parser) project(key string) string {
	for _, known := range p.Projects {
		if strings.EqualFold(known, key) {
			return known
		}
	}
	return ""
}

func (intent *Intent) setProject(key string) {
	if intent.Project != "" && intent.Project != key {
		intent.Named.Unclear = append(intent.Named.Unclear, "two projects, "+intent.Project+" and "+key)
	}
	intent.Project = key
}

var (
	clauseBreak = regexp.MustCompile(`[.?!;:,]+\s+|\s+[-–—]\s+|\s+(?:and|also|then|plus)\s+`)
	connectors  = regexp.MustCompile(`(?i)^(?:(?:and|also|then|plus|please|pls)\s+)+`)
	labelClause = []*regexp.Regexp{
		rule(`(?:add|apply|put|set|attach|use|give it|tag it with|with)(?: (?:it|this|the|an?))*(?: (?:labels?|tags?))? (.+?) (?:labels?|tags?)(?: (?:to|on) (?:it|this))?`),
		rule(`(?:add|apply|put|set|attach|use|give it|with)(?: (?:it|this|the|an?))* (?:labels?|tags?):? (.+?)(?: (?:to|on) (?:it|this))?`),
		rule(`(?:label|tag)(?: (?:it|this))?(?: (?:as|with))? (.+)`),
		rule(`(?:labell?ed|tagged)(?: (?:as|with))? (.+)`),
	}
	assignClause = []*regexp.Regexp{
		rule(`(?:assign|reassign|give|hand)(?: (?:it|this))?(?: over)? to (.+)`),
		rule(`assign (` + member + `|me|myself)`),
		rule(`(?:assigned to|assignee(?: is)?:?|owner(?: is)?:?|owned by) (.+)`),
	}
	statusClause = []*regexp.Regexp{
		rule(`(?:set|put|move|mark|make)(?: (?:it|this))?(?: (?:the )?(?:status|state))?(?: (?:to|as|in|into|under))?(?: the)? (.+?)(?: (?:status|state|column))?`),
		rule(`(?:with )?(?:the )?(?:status|state)(?: (?:is|to|of|=))?:? (.+)`),
		rule(`(?:in|into|under)(?: the)? (.+?) (?:status|state|column)`),
		rule(`(?:in|into|as)(?: the)? (backlog|todo|to do|to-do|in progress|wip)`),
	}
	projectClause    = rule(`(?:in|on|under|to|for|into)(?: the)?(?: project)? (\S+?)(?: project)?`)
	namedProject     = rule(`project:? ((?-i:[A-Z]{2,6}))`)
	priorityClause   = rule(`(?:(?:make|set|mark)(?: it)?(?: (?:to|as))?(?: the)?(?: priority)?(?: to)?|priority(?: is)?:?|with)(?: an?)? (low|medium|high|urgent|critical)(?: priority)?|(low|medium|high|urgent|critical) priority`)
	shortValue       = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} &/'_.-]{0,40}$`)
	personValue      = regexp.MustCompile(`(?i)^(?:` + member + `|@?[\p{L}][\p{L}'.-]*(?: [\p{L}][\p{L}'.-]*)?)$`)
	instructionWords = regexp.MustCompile(`(?i)\b(?:(?:re|un)?assign(?:ed)?|labell?ed|label|tag|assignee)\b`)
	looksInstruction = regexp.MustCompile(`(?i)^(?:(?:re|un)?assign(?:ed)?\b|(?:give|hand) (?:it|this) to\b|label(?:led|ed)?\b|tag(?:ged)?\b|(?:add|apply|put|attach|set|use|with)\b.*\b(?:labels?|tags?|status|state|assignee|owner)\b|(?:set|move|put|mark) (?:it|this)\b|(?:status|state|assignee|owner)\b)`)
	trailingProject  = regexp.MustCompile(`(?i)\s+(?:in|on|under|for|to)(?: the)?(?: project)? ([a-z]{2,6})(?: project)?[\s.!,;]*$`)
	listBreak        = regexp.MustCompile(`\s*,\s*|\s+and\s+`)
)

// instructions takes "add a Needs Information label" and "assign to @member:U123" off the end of the title's first line.
// Only a whole clause that is understood is taken, so the title never loses words by accident.
func (p parser) instructions(title string, intent *Intent) (string, bool) {
	line, rest, multi := strings.Cut(title, "\n")
	line = " " + line
	stripped := false
	for {
		found := false
		// A comma inside brackets belongs to the title.
		var breaks [][]int
		for _, at := range clauseBreak.FindAllStringIndex(line, -1) {
			if strings.Count(line[:at[0]], "(") <= strings.Count(line[:at[0]], ")") {
				breaks = append(breaks, at)
			}
		}
		for _, at := range breaks {
			if p.instruction(line[at[1]:], intent) {
				line, found, stripped = line[:at[0]], true, true
				break
			}
		}
		// A clause that reads like an instruction but isn't understood is never kept in the title, where a long title
		// would move it quietly to the description, and never saved without asking: the card says it didn't match.
		for i, at := range breaks {
			if found {
				break
			}
			end := len(line)
			if i+1 < len(breaks) {
				end = breaks[i+1][0]
			}
			if looksInstruction.MatchString(tidyClause(line[at[1]:end])) {
				intent.Named.Unclear = append(intent.Named.Unclear, "“"+tidyClause(line[at[1]:])+"”")
				line, found, stripped = line[:at[0]], true, true
			}
		}
		// "Tidy the docs in ATL" names the project without a comma.
		if match := trailingProject.FindStringSubmatch(line); !found && match != nil && p.project(match[1]) != "" {
			intent.setProject(p.project(match[1]))
			line, found, stripped = line[:len(line)-len(match[0])], true, true
		}
		if !found {
			break
		}
	}
	line = strings.TrimRight(strings.TrimSpace(line), " ,;–—-")
	if multi {
		return line + "\n" + rest, stripped
	}
	return line, stripped
}

func tidyClause(clause string) string {
	return strings.TrimSpace(strings.TrimRight(connectors.ReplaceAllString(strings.TrimSpace(clause), ""), " .!,;"))
}

func (p parser) instruction(clause string, intent *Intent) bool {
	clause = tidyClause(clause)
	if clause == "" {
		return false
	}
	if match := projectClause.FindStringSubmatch(clause); match != nil && p.project(strings.Trim(match[1], ":")) != "" {
		intent.setProject(p.project(strings.Trim(match[1], ":")))
		return true
	}
	if match := namedProject.FindStringSubmatch(clause); match != nil {
		if key := p.project(match[1]); key != "" {
			intent.setProject(key)
		} else {
			intent.Named.Project = match[1]
		}
		return true
	}
	if match := priorityClause.FindStringSubmatch(clause); match != nil {
		intent.Changes.Priority = priorities[strings.ToLower(match[1]+match[2])]
		return true
	}
	for _, pattern := range labelClause {
		if match := pattern.FindStringSubmatch(clause); match != nil {
			if labels := labelList(match[1]); labels != nil {
				intent.Named.Labels = append(intent.Named.Labels, labels...)
				return true
			}
		}
	}
	for _, pattern := range assignClause {
		if match := pattern.FindStringSubmatch(clause); match != nil {
			who := strings.Trim(strings.TrimSpace(match[1]), "\"“”'`*_")
			if !personValue.MatchString(who) {
				continue
			}
			// "@Nora" typed as plain text, not picked as a member of the service, is a name.
			if strings.HasPrefix(who, "@") && personMark.FindString(who) != who {
				who = who[1:]
			}
			if intent.Named.Assignee != "" && !strings.EqualFold(intent.Named.Assignee, who) {
				intent.Named.Unclear = append(intent.Named.Unclear, "two assignees")
			}
			intent.Named.Assignee = who
			return true
		}
	}
	for _, pattern := range statusClause {
		match := pattern.FindStringSubmatch(clause)
		if match == nil {
			continue
		}
		value := strings.ToLower(strings.Trim(strings.TrimSpace(match[1]), "\"“”'`*_"))
		if kind, ok := types[strings.TrimPrefix(strings.TrimPrefix(value, "an "), "a ")]; ok {
			intent.Type = kind
			return true
		}
		if priority := priorities[value]; priority != "" && value != "none" {
			intent.Changes.Priority = priority
			return true
		}
		if !shortValue.MatchString(value) || len(strings.Fields(value)) > 4 {
			continue
		}
		if intent.Named.Status != "" && intent.Named.Status != value {
			intent.Named.Unclear = append(intent.Named.Unclear, "two statuses, “"+intent.Named.Status+"” and “"+value+"”")
		}
		intent.Named.Status = value
		return true
	}
	return false
}

func labelList(text string) []string {
	var labels []string
	for _, part := range listBreak.Split(text, -1) {
		part = strings.Trim(strings.TrimSpace(part), "\"“”'`*_")
		if !shortValue.MatchString(part) || len(strings.Fields(part)) > 5 || directive.MatchString(part) {
			return nil
		}
		labels = append(labels, part)
	}
	return labels
}

// command accepts a message only when all of it is the instruction, so nothing unexpected is ever dropped.
func (p parser) command(low string) (Changes, bool, bool) {
	rest := low
	if at := refFirst.FindStringIndex(" " + rest); at != nil {
		rest = strings.TrimSpace((" " + rest)[:at[0]] + " " + (" " + rest)[at[1]:])
	} else if p.fromThread {
		if at := refPronoun.FindStringIndex(rest); at != nil {
			rest = strings.TrimSpace(rest[:at[0]] + " " + rest[at[1]:])
		}
	} else {
		return Changes{}, false, false
	}
	rest = strings.Join(strings.Fields(rest), " ")
	if strings.Contains(rest, "§") {
		return Changes{}, false, false
	}
	if unassign.MatchString(rest) {
		return Changes{Assignee: "none"}, true, true
	}
	if noDue.MatchString(rest) {
		return Changes{Due: "none"}, true, true
	}
	if dueBody.MatchString(rest) {
		return p.values(rest)
	}
	if match := lifecycle.FindStringSubmatch(rest); match != nil {
		return p.group(lifecycleGroups[match[1]])
	}
	if match := assignVerb.FindStringSubmatch(rest); match != nil {
		changes := Changes{}
		return changes, p.assignee(&changes, match[1]), !changes.empty()
	}
	match := changeVerb.FindStringSubmatch(rest)
	if match == nil || match[1] == "" {
		return Changes{}, false, false
	}
	return p.values(match[1])
}

// remark finds a message that says what the state already is, such as "ATL-42 is done". It is offered, not saved.
func (p parser) remark(low string) (Changes, bool) {
	// "I'm starting ATL-42", "I finished ATL-42", "I'll take ATL-42" and "we're not doing ATL-42 anymore" tell what
	// changed. They are asked about, like any remark, so the sender can keep them as a comment instead.
	for _, self := range selfUpdates {
		if self.pattern.MatchString(low) {
			if self.value == "me" {
				return Changes{Assignee: "me"}, true
			}
			changes, _, ok := p.values(self.value)
			return changes, ok
		}
	}
	if negative.MatchString(low) {
		return Changes{}, false
	}
	low = opinion.ReplaceAllString(low, "")
	value := ""
	if match := doneFirst.FindStringSubmatch(low); match != nil {
		value = match[1]
	} else if match := stateWords.FindStringSubmatch(low); match != nil {
		value = match[1]
	} else if p.fromThread {
		value = low
	}
	for _, separator := range []string{",", ".", ";", " - ", " and "} {
		value, _, _ = strings.Cut(value, separator)
	}
	changes, _, ok := p.values(strings.TrimSpace(value))
	return changes, ok
}

var selfUpdates = []struct {
	pattern *regexp.Regexp
	value   string
}{
	{rule(`(?:i'm|i am|im|we're|we are) (?:now )?(?:starting|starting on|working on|picking up|on) ` + refText + `(?: now| today)?`), "in progress"},
	{rule(`(?:(?:i|we) (?:just |have |'ve )?)?(?:started|starting|picked up)(?: on)? ` + refText + `(?: now| today)?`), "in progress"},
	{rule(`(?:i|we) (?:just |have |'ve )?(?:finished|completed|fixed|resolved|closed|shipped) ` + refText), "done"},
	{rule(`(?:i'm|i am|im|we're|we are) (?:not doing|dropping|not going to do) ` + refText + `(?: any ?more)?`), "cancelled"},
	{rule(`(?:i'll|i will|ill|let me) (?:take|handle|pick up|own|grab) ` + refText), "me"},
	{rule(refText + ` is mine(?: now)?`), "me"},
}

func (p parser) values(text string) (Changes, bool, bool) {
	var changes Changes
	if p.value(&changes, text) {
		return changes, len(changes.StatusOptions) == 0, true
	}
	changes = Changes{}
	for _, part := range regexp.MustCompile(`\s*(?:,|\band\b|&)\s*`).Split(text, -1) {
		if match := assignVerb.FindStringSubmatch(refPronoun.ReplaceAllString(part, "")); match != nil {
			if !p.assignee(&changes, match[1]) {
				return Changes{}, false, false
			}
			continue
		}
		if part == "" || !p.value(&changes, part) {
			return Changes{}, false, false
		}
	}
	return changes, len(changes.StatusOptions) == 0, true
}

func (p parser) value(changes *Changes, text string) bool {
	if match := dueBody.FindStringSubmatch(text); match != nil {
		due, ok := day(match[1], p.Today)
		if match[1] == "none" || match[1] == "nothing" {
			due, ok = "none", true
		}
		if !ok || changes.Due != "" {
			return false
		}
		changes.Due = due
		return true
	}
	match := changeBody.FindStringSubmatch(text)
	if match == nil {
		return false
	}
	field, value := match[1], match[2]
	if field == "" {
		field = match[3]
	}
	if from, to, ok := strings.Cut(value, " to "); ok && strings.HasPrefix(from, "from ") {
		value = to
	}
	value = strings.Trim(value, `"'“”`)
	isStatus := field == "" || field == "status" || field == "state" || field == "column"
	var statuses []Status
	if isStatus {
		// "in" and a trailing word such as "Type" can belong to the status name itself.
		if statuses = p.status(value); len(statuses) == 0 {
			statuses = p.status("in " + value)
		}
		if len(statuses) == 0 && match[3] != "" {
			statuses = p.status(value + " " + match[3])
		}
	}
	priority, isPriority := priorities[value]
	isPriority = isPriority && (field == "priority" || field == "" && value != "none" && value != "normal" && value != "medium" && value != "med")
	kind, isType := types[value]
	isType = isType && (field == "" || field == "type" || field == "kind")
	matches := 0
	for _, found := range []bool{len(statuses) > 0, isPriority, isType} {
		if found {
			matches++
		}
	}
	if matches != 1 {
		if field == "assignee" || field == "owner" {
			return p.assignee(changes, value)
		}
		return false
	}
	switch {
	case isPriority && changes.Priority == "":
		changes.Priority = priority
	case isType && changes.Type == "":
		changes.Type = kind
	case len(statuses) > 0 && changes.Status == "" && len(changes.StatusOptions) == 0:
		if len(statuses) == 1 {
			changes.Status = statuses[0].ID
		} else {
			changes.StatusOptions = statuses
		}
	default:
		return false
	}
	return true
}

// status prefers an exact name, then an alias, then a common word for that kind of status.
func (p parser) status(value string) []Status {
	for _, matches := range []func(Status) bool{
		func(s Status) bool { return strings.EqualFold(strings.TrimSpace(s.Name), value) },
		func(s Status) bool {
			return slices.ContainsFunc(s.Aliases, func(a string) bool { return strings.EqualFold(a, value) })
		},
	} {
		var found []Status
		for _, status := range p.Statuses {
			if matches(status) {
				found = append(found, status)
			}
		}
		if len(found) > 0 {
			return found
		}
	}
	return p.inGroups(statusGroups[value])
}

func (p parser) inGroups(groups []string) []Status {
	var found []Status
	for _, status := range p.Statuses {
		if slices.Contains(groups, status.Group) {
			found = append(found, status)
		}
	}
	return found
}

func (p parser) group(groups []string) (Changes, bool, bool) {
	found := p.inGroups(groups)
	switch len(found) {
	case 0:
		return Changes{}, false, false
	case 1:
		return Changes{Status: found[0].ID}, true, true
	}
	return Changes{StatusOptions: found}, false, true
}

func (p parser) assignee(changes *Changes, value string) bool {
	value = strings.TrimSpace(value)
	if changes.Assignee != "" || changes.Member != "" {
		return false
	}
	if value == "me" || value == "myself" {
		changes.Assignee = "me"
		return true
	}
	if value == "nobody" || value == "no one" || value == "none" {
		changes.Assignee = "none"
		return true
	}
	if match := personMark.FindStringSubmatch(value); match != nil && len(match[0]) == len(value) {
		changes.Member = p.member(match[1])
		return true
	}
	var full, first []Person
	for _, person := range p.People {
		name := strings.ToLower(strings.TrimSpace(person.Name))
		if name == value {
			full = append(full, person)
		}
		if given, _, _ := strings.Cut(name, " "); given != "" && given == value {
			first = append(first, person)
		}
	}
	if len(full) == 0 {
		full = first
	}
	if len(full) != 1 {
		return false
	}
	changes.Assignee = full[0].ID
	return true
}

func (p parser) mentionsChange(low string) bool {
	for _, status := range p.Statuses {
		if name := strings.ToLower(strings.TrimSpace(status.Name)); name != "" && strings.Contains(" "+low+" ", " "+name+" ") {
			return true
		}
	}
	for _, word := range strings.FieldsFunc(low, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if _, ok := statusGroups[word]; ok || directive.MatchString(word) || word == "urgent" || word == "ready" {
			return true
		}
	}
	return false
}

func (p parser) comment() string {
	masked := p.mark(p.said)
	match := commentRule.FindStringSubmatch(masked)
	if added := addTo.FindStringSubmatch(masked); added != nil {
		match = added
	}
	if match == nil || regexp.MustCompile(`(?i)^update\b`).MatchString(masked) {
		return ""
	}
	if len(p.Items) > 0 && !strings.Contains(strings.TrimSuffix(masked, match[1]), "§") {
		// The item comes later, as in "add a note that it ships Friday to ATL-42", so the split is unclear.
		return ""
	}
	if len(strings.Fields(match[1])) == 0 {
		return ""
	}
	return p.unmark(match[1])
}

// statement drops a leading "ATL-42:" because the comment already sits on that item.
func (p parser) statement() string {
	body := refStart.ReplaceAllString(p.mark(p.said), "§")
	if rest := strings.TrimPrefix(body, "§"); rest != body && !regexp.MustCompile(`(?i)^['’ ]*(?:s|is|was|are|has|had|needs?|works?|and|will|can|should|looks?|seems?|fails?|now|still|does|doesn['’]t|isn['’]t)\b`).MatchString(rest) {
		body = strings.TrimLeft(rest, " \t\r\n:,–—->→=")
	}
	body = withoutRef(body)
	return p.unmark(body)
}

func (p parser) mark(text string) string {
	if len(p.Items) != 1 {
		return text
	}
	return itemKey.ReplaceAllStringFunc(text, func(key string) string {
		if strings.EqualFold(key, p.Items[0]) {
			return "§"
		}
		return key
	})
}

func (p parser) unmark(text string) string {
	if len(p.Items) == 1 {
		text = strings.ReplaceAll(text, "§", p.Items[0])
	}
	return strings.TrimSpace(text)
}

func (intent *Intent) describe(title, message string) {
	priority, group := triage(message)
	if intent.Changes.Priority == "" {
		intent.Changes.Priority = priority
	} else if priority != intent.Changes.Priority {
		_, group = triage(message + " " + intent.Changes.Priority + " priority")
	}
	intent.Group = group
	intent.Text, intent.Details = NameWork(title)
}

func splitTitle(text string) (string, string) {
	title, details, _ := strings.Cut(strings.TrimSpace(text), "\n")
	title, details = strings.TrimSpace(title), strings.TrimSpace(details)
	if utf8.RuneCountInString(title) > 250 {
		runes := []rune(title)
		details = strings.TrimSpace(title + "\n" + details)
		title = strings.TrimSpace(string(runes[:249])) + "…"
	}
	if first, size := utf8.DecodeRuneInString(title); size > 0 && !strings.HasPrefix(title, "http") {
		title = string(unicode.ToUpper(first)) + title[size:]
	}
	return title, details
}
