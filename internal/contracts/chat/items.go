package chat

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// What a chat provider's cards and forms read and change of work items, through Core. Every call names the person
// whose rights apply, and core checks them in SQL as it does for the web app.

// TextLimit is the most characters core keeps of one text, such as a description or a question to Pilot.
const TextLimit = 10000

type Item struct {
	ID          uuid.UUID
	CreatedAt   time.Time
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

type ItemChoice struct {
	ProjectKey   string
	Number       int64
	Title, State string
}

type State struct {
	ID      uuid.UUID
	Name    string
	Group   string
	Icon    string
	Aliases []string
	CanEdit bool
}

// DefaultKey names one of the labels every project starts with, such as bug.
type Label struct {
	ID                     uuid.UUID
	Name, DefaultKey, Icon string
}

type Found struct {
	ID           uuid.UUID
	ProjectKey   string
	Number       int64
	Title, State string
	StateIcon    string
	CanEdit      bool
}

// The labels name the values, such as a status or a person. IsCurrent says that the item still has the new value, and
// ChangedSince that anyone changed any field of the item later. Comments, reactions and what kam notes by itself don't count.
type OwnChange struct {
	ID                 int64
	Field              string
	OldValue, NewValue string
	OldLabel, NewLabel string
	IsCurrent          bool
	At                 time.Time
	ChangedSince       bool
}

type PersonName struct {
	ID   uuid.UUID
	Name string
}

type Project struct {
	Key, Name string
	StateID   uuid.UUID
}

type Choice struct {
	Field string
	ID    uuid.UUID
	Name  string
}

type Details struct {
	Links     []Link
	Relations []Relation
	Files     []File
	Children  []Child
	Activity  []Activity
}

type Link struct{ URL, Title string }

type File struct {
	ID   uuid.UUID
	Name string
}

// Outgoing says the item is the source, as in "blocks".
type Relation struct {
	Kind     string
	Outgoing bool
	OtherID  uuid.UUID
	OtherKey string
	Number   int64
	Title    string
}

// Total counts all of them, of which the first ten are given.
type Child struct {
	ID                uuid.UUID
	Number            int64
	Title             string
	State, StateGroup string
	StateIcon         string
	Total             int32
}

// Total counts all of them, of which the latest five are given.
type Activity struct {
	Field        string
	At           pgtype.Timestamptz
	Name         string
	Comment      string
	ChangedState string
	ChangedIcon  string
	Total        int32
}

type Name struct{ Kind, Name string }

type ListQuery struct {
	Status, Module, Cycle string
	Hints                 []string
	Offset                int32
}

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

// Parent is the ID of its parent, or "".
type NewItem struct {
	Key            string
	State          uuid.UUID
	Title          string
	Classification string
	Parent         string
}

// A nil Description or Due keeps it; Email is the assignee's, or "".
type ItemEdit struct {
	Title       string
	Description *string
	Priority    string
	// A person to add to the assignees, by id.
	Assignee pgtype.UUID
	Due      *string
}

// BlockedWork is why an item may not be completed: the open work that blocks it, and whether the project only warns
// ("warn") or refuses ("strict").
type BlockedWork struct {
	Rule     string
	Message  string
	Blockers []Blocker
}

type Blocker struct{ Key, Title string }

func (b *BlockedWork) Error() string { return b.Message }
