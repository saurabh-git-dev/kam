// Package imports brings work items from another tracker (Linear, Jira Cloud, GitHub Issues or a CSV file) into a
// project. A source only reads the other tracker and turns what it finds into Items; writing them is in import.go.
package imports

import (
	"context"
	"net/http"
	"time"
)

// Source reads every work item of one place in another tracker, such as a Linear team or a Jira project.
type Source interface {
	// Name is the tracker, as stored: linear, jira, github or csv.
	Name() string
	// Fetch reads the items. found is called now and then with how many were read so far.
	Fetch(ctx context.Context, found func(int)) (Batch, error)
}

// Options are the same for every source.
type Options struct {
	// OnlyOpen leaves out items that are done or cancelled in the source.
	OnlyOpen bool
	// NoComments leaves the comments out.
	NoComments bool
	// HTTP is the client to call the tracker with. Tests give one that answers from recorded responses.
	HTTP *http.Client
}

// Batch is what a source found.
type Batch struct {
	// Site tells two places with the same keys apart, such as the Jira site or the GitHub repository.
	Site string
	// Label names the place for people, such as "Linear ENG" or "GitHub acme/web".
	Label   string
	Items   []Item
	Skipped []Skip
}

// Skip is something that was not brought over, and why.
type Skip struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

// Person is someone named in the source. Email is empty when the source does not share it.
type Person struct {
	Name  string
	Email string
	// Login is the GitHub login, matched through GitHub accounts linked in kam.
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

// Comment is one comment, with who wrote it and when.
type Comment struct {
	ID     string
	Author Person
	At     time.Time
	Body   string // Markdown
}

// Item is one work item as the source has it, already turned into what kam understands.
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
	// ParentKey is the Key of the parent item in the same source, or "".
	ParentKey string
	Cycle     *Plan
	// Module is the Linear project, Jira fix version, GitHub milestone or the module column of a CSV file.
	Module    string
	CreatedAt time.Time // zero when unknown
	Comments  []Comment
}

// Open reports whether the item is still to be done, as far as the source says.
func (i Item) Open() bool {
	return i.Status.Kind != "completed" && i.Status.Kind != "cancelled"
}
