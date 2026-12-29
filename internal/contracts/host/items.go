package host

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// What a provider reads and chooses of work items. Every call names the person whose rights apply, and core checks
// them in SQL as it does for the web app. A tx is the provider's transaction, or nil for none.
type Items interface {
	Item(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (Item, error)
	ItemKey(ctx context.Context, item uuid.UUID) (string, int64, error)
	ItemNumber(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID) (int64, error)
	// ItemAccess is what the person may do with an item of a project, for the provider's addresses about the item. It
	// is pgx.ErrNoRows when the item is not of the project.
	ItemAccess(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (ItemAccess, error)
	ReadableItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, items []uuid.UUID) ([]Found, error)
	// ItemsByNumber are the items, not archived, with this number in the projects the person may read, the most
	// recently changed first.
	ItemsByNumber(ctx context.Context, tx pgx.Tx, person uuid.UUID, number int64) ([]Found, error)
	// SimilarItems are the items, not archived, that the person may read and whose words are like the search, the best
	// match first. With recent, the most recently changed comes first among those that match the title as well.
	SimilarItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, search string, limit int32, recent bool) ([]Found, error)
	// SearchItems are the cards of up to five items that the person, while active, finds by key or title.
	SearchItems(ctx context.Context, person uuid.UUID, search string) ([]Card, error)
	Details(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (Details, error)
	// ItemActivities are the IDs of the activity of an item of a project, its comments among it, while the person may
	// read the item.
	ItemActivities(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]int64, error)
	IsComment(ctx context.Context, item uuid.UUID, activity int64) (bool, error)
	// ListItems is a page of the work the person can read, up to one more item than a page shows.
	ListItems(ctx context.Context, person uuid.UUID, query ListQuery) ([]ListItem, error)
	ListNames(ctx context.Context, person uuid.UUID, candidates []string) ([]Name, error)
	// Refer makes a link of each #KEY-1 in a text to an item that the person may open.
	Refer(ctx context.Context, tx pgx.Tx, person uuid.UUID, text string) (string, error)
	// ThreadChanges are the changes of an item to post to a thread, each only while the person who turned updates on
	// or shared it may still edit the item.
	ThreadChanges(ctx context.Context, item uuid.UUID, posts []ThreadPost) ([]ThreadChange, error)

	// WritableProjects are the projects where the person may create work, or the one of key when it is set.
	WritableProjects(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]Project, error)
	// WritableItem is the ID of an item that the person may edit, locked until tx ends.
	WritableItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (uuid.UUID, error)
	// WritableItems are the items, not archived, that the person may edit, best match first. With filter false
	// the search only orders them.
	WritableItems(ctx context.Context, person uuid.UUID, search string, filter bool, limit int32) ([]ItemChoice, error)
	CanEdit(ctx context.Context, tx pgx.Tx, person, item uuid.UUID) (bool, error)
	BoardStates(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]State, error)
	Labels(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]Label, error)
	// Choices are the values of the fields of a project where the person may create work: of one field, or of all
	// when field is "", whose names have search in them, up to limit of each.
	Choices(ctx context.Context, tx pgx.Tx, person uuid.UUID, key, field, search string, limit int32) ([]Choice, error)

	ValidProjectKey(key string) bool
	// ValidDay says whether a day such as 2026-12-31 is one; nil and "" are.
	ValidDay(day *string) bool
	ValidPriority(priority string) bool
	// WrongDates says whether a change failed because the due date was before the start date.
	WrongDates(err error) bool
}

type ItemAccess struct {
	Read, Edit, Active bool
}

type ThreadPost struct {
	Activity int64
	Sharer   uuid.UUID
}

type ThreadChange struct {
	ItemID          uuid.UUID
	ProjectKey      string
	Number          int64
	Title           string
	ActivityID      int64
	Field           string
	At              pgtype.Timestamptz
	ActorName       string
	ChangedState    string
	ChangedGroup    string
	ChangedIcon     string
	OldState        string
	OldGroup        string
	OldIcon         string
	ChangedAssignee string
	SelfAssigned    bool
	Comment         string
}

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
