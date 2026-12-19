package chat

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// What a chat provider's cards and forms read and change of work items, through Core. Every call names the person
// whose rights apply, and core checks them in SQL as it does for the web app.

// TextLimit is the most characters core keeps of one text, such as a description or a question to Pilot.
const TextLimit = 10000

// Item is a work item as a form or a card about it shows it, with whether the person may edit it.
type Item struct {
	ID          uuid.UUID
	Title       string
	Description string
	// Labels are each the label's icon, a colon and the name. StateIcon is the status's icon (contracts/icon).
	Labels            []string
	Priority          string
	StateID           uuid.UUID
	ModuleID, CycleID pgtype.UUID
	State, StateGroup string
	StateIcon         string
	Assignee, DueDate string
	Archived          bool
	Module, Cycle     string
	ParentNumber      int64
	ParentID          pgtype.UUID
	CanEdit           bool
}

// Card is an item that a search found, with its latest activity.
type Card struct {
	ID                 uuid.UUID
	ProjectKey         string
	Number             int64
	Title, Description string
	State, StateGroup  string
	StateIcon          string
	Priority           string
	Labels             []string
	CanEdit            bool
	Assignee, DueDate  string
	Archived           bool
	Module, Cycle      string
	ActivityField      string
	ActivityAuthor     string
	ActivityAt         pgtype.Timestamptz
	ActivityExcerpt    string
}

// ItemChoice is an item that a person may edit, offered in a picker.
type ItemChoice struct {
	ProjectKey   string
	Number       int64
	Title, State string
}

// State is a status of a project's board, in a group such as started, with the other names it is known by.
type State struct {
	ID      uuid.UUID
	Name    string
	Group   string
	Icon    string
	Aliases []string
	CanEdit bool
}

// Label is a label of a project. DefaultKey names one of the labels every project starts with, such as bug.
type Label struct {
	ID                     uuid.UUID
	Name, DefaultKey, Icon string
}

// Found is an item that a search found, with whether the person may edit it.
type Found struct {
	ID           uuid.UUID
	ProjectKey   string
	Number       int64
	Title, State string
	StateIcon    string
	CanEdit      bool
}

// OwnChange is a comment, or a change of a field, that a person made. The labels name the values, such as a status or
// a person; IsCurrent says that the item still has the new value.
type OwnChange struct {
	ID                 int64
	Field              string
	OldValue, NewValue string
	OldLabel, NewLabel string
	IsCurrent          bool
}

// PersonName is a person of kam and their name.
type PersonName struct {
	ID   uuid.UUID
	Name string
}

// Project is a project where a person may create work, with the status new work starts in.
type Project struct {
	Key, Name string
	StateID   uuid.UUID
}

// Choice is a value that a field of a project can take: a status, an assignee, a module, a cycle, a label or a parent.
type Choice struct {
	Field string
	ID    uuid.UUID
	Name  string
}

// Details are what the details of an item list besides its fields.
type Details struct {
	Links     []Link
	Relations []Relation
	Files     []File
	Children  []Child
	Activity  []Activity
}

// Link is a link on an item.
type Link struct{ URL, Title string }

// File is a file attached to an item.
type File struct {
	ID   uuid.UUID
	Name string
}

// Relation is another item related to an item. Outgoing says the item is the source, as in "blocks".
type Relation struct {
	Kind     string
	Outgoing bool
	OtherID  uuid.UUID
	OtherKey string
	Number   int64
	Title    string
}

// Child is a sub-item. Total counts all of them, of which the first ten are given.
type Child struct {
	ID                uuid.UUID
	Number            int64
	Title             string
	State, StateGroup string
	StateIcon         string
	Total             int32
}

// Activity is a recent change of an item. Total counts all of them, of which the latest five are given.
type Activity struct {
	Field        string
	At           pgtype.Timestamptz
	Name         string
	Comment      string
	ChangedState string
	ChangedIcon  string
	Total        int32
}

// Name is the name of a status, a module or a cycle that a person can read, by Kind.
type Name struct{ Kind, Name string }

// ListQuery is a page of a list of work: a status, a module and a cycle to prefer, and other words to prefer.
type ListQuery struct {
	Status, Module, Cycle string
	Hints                 []string
	Offset                int32
}

// ListItem is a work item in a list.
type ListItem struct {
	ID                 uuid.UUID
	ProjectKey         string
	Number             int64
	Title              string
	Status, StateGroup string
	StateIcon          string
	Module, Cycle      string
	CanEdit            bool
}

// NewItem is a work item to create. Parent is the ID of its parent, or "".
type NewItem struct {
	Key            string
	State          uuid.UUID
	Title          string
	Classification string
	Parent         string
}

// ItemEdit is what a form changes of an item. A nil Description or Due keeps it; Email is the assignee's, or "".
type ItemEdit struct {
	Title       string
	Description *string
	Priority    string
	Email       string
	Due         *string
}

// BlockedWork is why an item may not be completed: the open work that blocks it, and whether the project only warns
// ("warn") or refuses ("strict").
type BlockedWork struct {
	Rule     string
	Message  string
	Blockers []Blocker
}

// Blocker is an open item that blocks another.
type Blocker struct{ Key, Title string }

func (b *BlockedWork) Error() string { return b.Message }
