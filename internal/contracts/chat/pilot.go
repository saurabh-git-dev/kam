package chat

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What Pilot in a chat service asks of core. The provider talks with the person and shows Pilot's replies; core keeps
// the rules that read a message (internal/core/pilot/intent) and Pilot AI, and only ever answers what the person asked.

// Pilot is the part of Core that understands and answers.
type Pilot interface {
	Rules

	// Asker is a person, whose account in the service the provider knows, to ask Pilot AI as. It is pgx.ErrNoRows
	// for anyone who is not active in kam.
	Asker(ctx context.Context, person uuid.UUID) (Asker, error)
	// AIReady says whether Pilot AI is on in this kam, with a model to answer.
	AIReady(ctx context.Context, tx pgx.Tx) (bool, error)
	// Ask starts an answer by Pilot AI, which is also a private chat of the person in kam. It is a Refusal when AI is
	// off. The returned func writes the answer, which can take long, and hands it to deliver.
	Ask(ctx context.Context, person Asker, question string, deliver func(context.Context, Answer)) (func(context.Context), error)
	// CountPilot counts how Pilot understood a message, by topic and name, for Pilot's numbers.
	CountPilot(ctx context.Context, tx pgx.Tx, topics, names []string) error
	// KeepUnclear keeps a message that the rules could not read, where an admin allowed it.
	KeepUnclear(ctx context.Context, tx pgx.Tx, text string) error
}

// Rules are Pilot's rules for reading a message, which need nothing but the text and what the sender can use. Each
// is the function of the same name in internal/core/pilot/intent; Read is pilot.Parse.
type Rules interface {
	// Clean is a message without the mention of the bot and the service's marks, ready to read.
	Clean(text, bot string) string
	// Keys are what looks like the keys of work items, such as ATL-42.
	Keys(text string) []string
	// TidyKeys writes keys of the projects the way they are written, such as atl 42 as ATL-42.
	TidyKeys(text string, projects []string) string
	// BareNumber finds a number that stands for a work item, such as 234 or #234, and where it is.
	BareNumber(text string) (number string, at []int)
	// NameNumber puts the key of an item where BareNumber found its number.
	NameNumber(text string, at []int, key string) string
	// NeedsToday says whether the message has a date that needs today to be read.
	NeedsToday(text string) bool
	// Read is what a message asks for.
	Read(text string, known Known) Intent
	// People are the members of the service that a message mentions.
	People(text string) []string
	// NamePeople writes the mentions of members with their names.
	NamePeople(text string, names map[string]string) string
	// MatchNamed finds what new work names, in the choices of one project.
	MatchNamed(named Named, choices Choices) Matched
	// NameWork is a title and details for new work from a message.
	NameWork(text string) (title, details string)
	// Discuss sorts the messages of a thread into what new work says, in at most limit characters of description.
	Discuss(request Intent, messages []Message, limit int) Discussion
}

// Sender is the person who sent a message to Pilot, and whether their role includes Pilot.
type Sender struct {
	ID     uuid.UUID
	MayAsk bool
}

// Asker is a person who asks Pilot AI, as core knows them. The provider hands it back to Ask.
type Asker struct {
	ID                uuid.UUID
	Email, Name, Role string
	Permissions       []string
	// MayAsk says whether the person's role includes Pilot AI.
	MayAsk bool
}

// Answer is what Pilot AI answered, in Markdown, in the person's chat in kam. When Failed, Text says why there is
// no answer, and the chat is gone.
type Answer struct {
	Chat   uuid.UUID
	Text   string
	Failed bool
}

// Refusal is why Pilot AI does not answer, said to the person.
type Refusal struct{ Message string }

func (r Refusal) Error() string { return r.Message }

// Action is what a message asks Pilot to do.
type Action string

const (
	ActionUnsure  Action = "unsure"
	ActionIgnore  Action = "ignore"
	ActionHelp    Action = "help"
	ActionSecret  Action = "secret"
	ActionShow    Action = "show"
	ActionFind    Action = "find"
	ActionComment Action = "comment"
	ActionChange  Action = "change"
	ActionCreate  Action = "create"
	ActionLink    Action = "link"
	ActionUnlink  Action = "unlink"
	ActionReport  Action = "report"
)

// Status is a status that a message can name, by its name, its group or one of its aliases.
type Status struct {
	ID, Name, Group string
	Aliases         []string
}

// Person is a person that a message can name.
type Person struct{ ID, Name string }

// Known is what the sender can use: every value comes from what core read with their access.
type Known struct {
	Items      []string // Work items named in the message that exist.
	Unknown    bool     // The message names something like a work item that was not found.
	ThreadItem string   // The only work item linked to this thread.
	Statuses   []Status // Of the one item this is about.
	People     []Person
	Projects   []string
	Today      time.Time // Where the sender is. Without it, dates are not understood.
}

// Changes holds at most one value per field. Due is a day such as 2026-12-31, or "none". An assignee is a person's ID,
// "me" or "none"; Member is a member of the service.
type Changes struct {
	Status        string
	StatusOptions []Status
	Priority      string
	Type          string
	Member        string
	Assignee      string
	Due           string
}

// Intent is what a message asks for. Certain means it is safe to save now, with an undo, instead of asking first.
type Intent struct {
	Action  Action
	Certain bool
	Items   []string
	Changes Changes
	Text    string // The comment, title or search words.
	Details string // More text for a new item.
	Type    string
	// FromThread asks to fill new work from the messages in the thread.
	FromThread bool
	Command    string // The whole instruction, which may also say how urgent it is.
	Group      string // The kind of status new work should start in.
	Project    string
	// Named holds the status, labels and assignee new work asks for by name. MatchNamed checks them in the project.
	Named Named
	Rule  string
}

// Named is what a create message asks for by name.
type Named struct {
	Status   string   // The words used, such as "todo" or "in review".
	Labels   []string // As written, such as "Need Information".
	Assignee string   // "me", a member of the service such as @U123, or a name.
	Project  string   // A key that is none of the sender's writable projects. Pilot never says whether it exists.
	Unclear  []string // Things the message names twice, such as two statuses.
}

func (n Named) Empty() bool {
	return n.Status == "" && len(n.Labels) == 0 && n.Assignee == "" && n.Project == "" && len(n.Unclear) == 0
}

// NamedLabel is a label that a message can name.
type NamedLabel struct{ ID, Name string }

// Choices are one project's values, read with the sender's access.
type Choices struct {
	Project  string
	Statuses []Status
	Labels   []NamedLabel
	People   []Person          // Who may be assigned in the project.
	Me       string            // The sender.
	Members  map[string]Person // Members of the service who connected their kam account.
	// Names are the names in the service of members who didn't, so "@Nora" can still find Nora Shah by name.
	Names map[string]string
}

// Matched holds what was found. Missing says plainly what wasn't; Guesses names each close but not exact match.
type Matched struct {
	Status   *Status
	Labels   []NamedLabel
	Assignee *Person
	Missing  []string
	Guesses  []string
	// Close says which named fields didn't match one thing, with the candidates that tied.
	Close Close
}

type Close struct {
	Status, Assignee bool
	Statuses         []Status
	Labels           []LabelChoice // One for each label that didn't match one thing.
	People           []Person
}

type LabelChoice struct {
	Wanted     string
	Candidates []NamedLabel
}

// Message is one message of a thread, already cleaned, with people named.
type Message struct {
	Author string
	Text   string
	Files  []string
	At     time.Time
}

// Quote is a sentence somebody wrote, kept in their own words.
type Quote struct{ Author, Text string }

// Discussion is a thread sorted by the rules: what people wrote, picked out and ordered, never rewritten.
type Discussion struct {
	Intent    Intent
	Points    []Quote
	Questions []Quote
	Messages  int // How many messages say something, and how many of them fit in the description.
	Included  int
	Details   string // The description: points, questions, links and then the messages.
}
