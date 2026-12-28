package chat

import (
	"kam/internal/contracts/chat"
	"kam/internal/core/chat/intent"
	"kam/internal/platform/support"
)

// The rules that read a message for the bot of a chat service are core/chat/intent's. These hand them over in the types
// of the chat point, field by field, so that nothing is lost on the way there or back.

func (chatCore) Keys(text string) []string { return intent.Keys(text) }

func (chatCore) TidyKeys(text string, projects []string) string {
	return intent.TidyKeys(text, projects)
}

func (chatCore) BareNumber(text string) (string, []int) { return intent.BareNumber(text) }

func (chatCore) NameNumber(text string, at []int, key string) string {
	return intent.NameNumber(text, at, key)
}

func (chatCore) NeedsToday(text string) bool { return intent.NeedsToday(text) }

// service is the name of the chat service, which the rules use in their texts and find in a message.
func (c chatCore) service() string {
	if family, ok := chat.Lookup(c.kind); ok && family.Kind.Name != "" {
		return family.Kind.Name
	}
	return c.kind
}

func (c chatCore) Read(text string, known chat.Known) chat.Intent {
	return fromIntent(intent.Parse(text, intent.Context{Items: known.Items, Unknown: known.Unknown, ThreadItem: known.ThreadItem,
		Statuses: each(known.Statuses, toStatus), People: each(known.People, toPerson), Projects: known.Projects, Today: known.Today,
		Service: c.service()}))
}

func (chatCore) People(text string) []string { return intent.People(text) }

func (chatCore) NamePeople(text string, marks map[string]string) string {
	return intent.NamePeople(text, marks)
}

func (c chatCore) MatchNamed(named chat.Named, choices chat.Choices) chat.Matched {
	var members map[string]intent.Person
	if choices.Members != nil {
		members = make(map[string]intent.Person, len(choices.Members))
		for member, person := range choices.Members {
			members[member] = toPerson(person)
		}
	}
	matched := intent.MatchNamed(intent.Named(named), intent.Choices{Project: choices.Project, Statuses: each(choices.Statuses, toStatus),
		Labels: each(choices.Labels, toLabel), People: each(choices.People, toPerson), Me: choices.Me, Service: c.service(), Members: members,
		Names: choices.Names})
	found := chat.Matched{Labels: each(matched.Labels, fromLabel), Missing: matched.Missing, Guesses: matched.Guesses,
		Close: chat.Close{Status: matched.Close.Status, Assignee: matched.Close.Assignee, Statuses: each(matched.Close.Statuses, fromStatus),
			Labels: each(matched.Close.Labels, func(one intent.LabelChoice) chat.LabelChoice {
				return chat.LabelChoice{Wanted: one.Wanted, Candidates: each(one.Candidates, fromLabel)}
			}), People: each(matched.Close.People, fromPerson)}}
	if matched.Status != nil {
		status := fromStatus(*matched.Status)
		found.Status = &status
	}
	if matched.Assignee != nil {
		person := fromPerson(*matched.Assignee)
		found.Assignee = &person
	}
	return found
}

func (chatCore) NameWork(text string) (string, string) { return intent.NameWork(text) }

func (c chatCore) Discuss(request chat.Intent, messages []chat.Message, limit int) chat.Discussion {
	found := intent.Discuss(toIntent(request), each(messages, func(one chat.Message) intent.Message { return intent.Message(one) }), limit,
		c.service())
	return chat.Discussion{Intent: fromIntent(found.Intent), Points: each(found.Points, fromQuote), Questions: each(found.Questions, fromQuote),
		Messages: found.Messages, Included: found.Included, Details: found.Details}
}

func (chatCore) LeaveOutSecrets(text string) string { return support.LeaveOutSecrets(text) }

// each converts every value, and keeps nil as nil.
func each[T, U any](values []T, convert func(T) U) []U {
	if values == nil {
		return nil
	}
	converted := make([]U, len(values))
	for i, value := range values {
		converted[i] = convert(value)
	}
	return converted
}

func toStatus(s chat.Status) intent.Status     { return intent.Status(s) }
func fromStatus(s intent.Status) chat.Status   { return chat.Status(s) }
func toPerson(p chat.Person) intent.Person     { return intent.Person(p) }
func fromPerson(p intent.Person) chat.Person   { return chat.Person(p) }
func toLabel(l chat.NamedLabel) intent.Label   { return intent.Label(l) }
func fromLabel(l intent.Label) chat.NamedLabel { return chat.NamedLabel(l) }
func fromQuote(q intent.Quote) chat.Quote      { return chat.Quote(q) }

func toIntent(i chat.Intent) intent.Intent {
	return intent.Intent{Action: intent.Action(i.Action), Certain: i.Certain, Items: i.Items,
		Changes: intent.Changes{Status: i.Changes.Status, StatusOptions: each(i.Changes.StatusOptions, toStatus), Priority: i.Changes.Priority,
			Type: i.Changes.Type, Member: i.Changes.Member, Assignee: i.Changes.Assignee, Due: i.Changes.Due},
		Text: i.Text, Details: i.Details, Type: i.Type, FromThread: i.FromThread, Command: i.Command, Group: i.Group, Project: i.Project,
		Named: intent.Named(i.Named), Rule: i.Rule, Greeting: i.Greeting}
}

func fromIntent(i intent.Intent) chat.Intent {
	return chat.Intent{Action: chat.Action(i.Action), Certain: i.Certain, Items: i.Items,
		Changes: chat.Changes{Status: i.Changes.Status, StatusOptions: each(i.Changes.StatusOptions, fromStatus), Priority: i.Changes.Priority,
			Type: i.Changes.Type, Member: i.Changes.Member, Assignee: i.Changes.Assignee, Due: i.Changes.Due},
		Text: i.Text, Details: i.Details, Type: i.Type, FromThread: i.FromThread, Command: i.Command, Group: i.Group, Project: i.Project,
		Named: chat.Named(i.Named), Rule: i.Rule, Greeting: i.Greeting}
}
