// Package importer is how kam reads work items from another tracker, such as an issue tracker or a file, to bring
// them into a project. An importer only reads; core runs the import itself. Each one is a package under
// internal/imports/<name>, apart from the integrations even for the same vendor, and listed in integrations/all.
package importer

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/extension"
	"kam/internal/platform/outside"
)

type Importer struct {
	// Name is what people call the tracker, such as Jira.
	Name string
	// File means it reads a file that the admin uploads, which comes as a form rather than in the request's fields.
	File bool
	// Reads tells, for an importer with File, whether it reads this one. They are asked in the order they registered, so
	// one that takes anything comes last.
	Reads func(name string, data []byte) bool
	// Accounts is the kind of code host whose accounts, linked in kam, match a Person's Login, or "" when people are
	// matched by email only.
	Accounts string
	// Open checks the fields it needs and gives the source, or a Problem that says what is missing.
	Open func(Request) (Source, error)
}

var Importers = extension.Point[Importer]{Name: "importer"}

// ForFile is the importer that reads a file with this name and content.
func ForFile(name string, data []byte) (kind string, found bool) {
	for _, one := range Importers.All() {
		if one.Impl.File && one.Impl.Reads(name, data) {
			return one.Kind, true
		}
	}
	return "", false
}

func Lookup(kind string) (Importer, bool) {
	for _, one := range Importers.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Importer{}, false
}

// Request is what the admin typed to start an import. The secrets in it go to the source and nowhere else.
type Request struct {
	Token, Email, Site, Team, Project, Repository, API string
	OnlyOpen, NoComments                               bool
	// Archived brings archived work too, where the source tells it apart.
	Archived bool
	FileName string
	File     []byte
}

// Problem is an error that is said to the admin as it is.
type Problem string

func (p Problem) Error() string { return string(p) }

// Filled tells whether every value has more than spaces.
func Filled(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return false
		}
	}
	return true
}

const most = 64 << 20

// Client keeps the rules for addresses an admin typed, sends to that address only and follows no redirect.
func Client(address string) *http.Client {
	return outside.Service{URL: address}.Large(context.Background(), most)
}

type Source interface {
	// Name is the kind of its importer, as stored.
	Name() string
	// Fetch reads the items. found is called now and then with how many were read so far.
	Fetch(ctx context.Context, found func(int)) (Batch, error)
}

// Columned is a source that reads a file and says, once Fetch has run, which of its columns it used.
type Columned interface {
	Columns() Columns
}

type Columns struct {
	Used   map[string]string `json:"used"` // kam field → the file's column name
	Unused []string          `json:"unused"`
}

// Tabular is a source that reads a table, such as a CSV file, whose columns the admin can choose for kam's fields.
type Tabular interface {
	Source
	// Table is known once Fetch has run.
	Table() Table
	// Match says what the next Fetch reads from the table.
	Match(Matching)
}

// Matching is what the admin chose about a table. A nil Columns leaves the columns to the source's own rules.
type Matching struct {
	// Columns gives the column each field is read from. A field that is not in it is left empty.
	Columns map[string]string `json:"columns"`
	// DayFirst says how to read dates such as 03/04/2026 where the table itself does not tell.
	DayFirst *bool `json:"dayFirst"`
}

type Table struct {
	Columns []Column `json:"columns"`
	Rows    int      `json:"rows"`
	// DatesOpen means a date such as 03/04/2026 can be read both ways. It is left out until DayFirst is chosen.
	DatesOpen bool `json:"datesOpen"`
}

// Column is one column that has a value somewhere. Columns of the same name count as one.
type Column struct {
	Name string `json:"name"`
	// Field is the field that is read from it, one of Fields, or "".
	Field   string   `json:"field" enum:",key,title,description,status,priority,labels,assignees,due,start,parent,cycle,module,url,created,completed"`
	Samples []string `json:"samples"`
	// Frequent are the values that come more than once, the most frequent first.
	Frequent []Value `json:"frequent"`
}

type Value struct {
	Text  string `json:"text"`
	Count int    `json:"count"`
}

// Fields are what a column can be read as.
var Fields = []string{"key", "title", "description", "status", "priority", "labels", "assignees", "due", "start", "parent", "cycle", "module", "url", "created", "completed"}

type Options struct {
	OnlyOpen   bool
	NoComments bool
	Archived   bool
	HTTP       *http.Client
}

type Batch struct {
	// Site tells two places with the same keys apart, such as the Jira site or the GitHub repository.
	Site string
	// Label names the place for people, such as "Linear ENG" or "GitHub acme/web".
	Label   string
	Items   []Item
	Skipped []Skip
}

type Skip struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

// Person is someone named in the source. Email is empty when the source does not share it.
type Person struct {
	Name  string
	Email string
	// Login is the account at the code host that the importer names in Accounts.
	Login string
}

// Status is a status of the source. Kind is the kam state group it is most like, or "" when unknown:
// backlog, unstarted, started, completed or cancelled.
type Status struct {
	Name string
	Kind string
}

// Plan is a cycle (Linear) or sprint (Jira). kam needs both dates to make a cycle.
type Plan struct {
	Name     string
	StartsOn string // YYYY-MM-DD, or ""
	EndsOn   string
}

type Comment struct {
	ID     string
	Author Person
	At     time.Time
	Body   string // Markdown
}

// TitleKey starts the key of an item that the source knows only by its title.
const TitleKey = "title:"

type Item struct {
	// Key is the source's own key, such as ENG-12, PROJ-7 or #42. It is how a later run finds the item again.
	Key         string
	URL         string
	Title       string
	Description string // Markdown
	Status      Status
	// Priority is an kam priority: urgent, high, medium, low or none.
	Priority  string
	Labels    []string
	Assignees []Person
	StartDate string // YYYY-MM-DD, or ""
	DueDate   string
	ParentKey string
	Cycle     *Plan
	// Module is the Linear project, Jira fix version, GitHub milestone or the module column of a CSV file.
	Module    string
	CreatedAt time.Time // zero when unknown
	Comments  []Comment
}

// GuessKind reads the kind of a status from the English words in its name, for a source that does not say it.
func GuessKind(status string) string {
	s := strings.ToLower(status)
	has := func(words ...string) bool {
		return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(s, w) })
	}
	switch {
	case s == "":
		return ""
	case has("cancel", "won't", "wont", "declin", "duplicate", "not planned", "rejected"):
		return "cancelled"
	case has("done", "closed", "complete", "resolved", "shipped", "released", "fixed"):
		return "completed"
	case has("progress", "doing", "review", "started", "testing", "qa", "active"):
		return "started"
	case has("backlog", "icebox", "triage", "later"):
		return "backlog"
	default:
		return "unstarted"
	}
}

func (i Item) Open() bool {
	return i.Status.Kind != "completed" && i.Status.Kind != "cancelled"
}

// ShownKey is the key as people see it.
func ShownKey(key string) string { return strings.TrimPrefix(key, TitleKey) }
