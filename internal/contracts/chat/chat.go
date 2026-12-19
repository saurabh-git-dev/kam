// Package chat is the extension point of the services where people talk, such as Slack. Its provider is all of the
// service in kam: the app there, sign-in with it and people's own accounts, and Pilot there with its commands,
// cards, replies and notifications. What it reads and changes in kam, and how Pilot understands and answers, it asks
// of core through Core.
package chat

import (
	"context"
	"io"
	"os"
	"time"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Kind is one chat service: its kind and what people call it.
type Kind struct{ ID, Name string }

// Family is what a provider of the point gives it.
type Family struct {
	// Kind is the service the provider connects.
	Kind Kind
	// FetchFile, when set, fetches one file that people asked to keep from the service, with the Plug of this kam.
	// It says whether there was one. Core runs it with its own file work, while this kam stores files.
	FetchFile func(p *provider.Plug) func(ctx context.Context) (bool, error)
	// Connected, when set, says whether the service is connected to this kam, for the settings of notifications.
	Connected func(p *provider.Plug) func(ctx context.Context) (bool, error)
	// Forget, when set, removes in tx what the service keeps of a person whose account is deleted: their account there
	// and what they had started. Core forgets the rest of them in the same transaction.
	Forget func(p *provider.Plug) func(ctx context.Context, tx pgx.Tx, person uuid.UUID) error
	// Reacted, when set, passes on a reaction made in kam to the messages of the comment in the service, when there
	// are any. Core calls it after the change is saved.
	Reacted func(p *provider.Plug) func(ctx context.Context, reaction Reaction) error
}

// Families is the extension point of chat services. Each chat integration in internal/integrations implements it, in the order of
// integrations/all.
var Families = extension.Point[Family]{Name: "chat"}

// Lookup finds the family of a kind.
func Lookup(kind string) (Family, bool) {
	for _, one := range Families.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Family{}, false
}

// Core is what a chat provider asks of the core of kam, handed in provider.Plug.Core: the provider takes it out with
// provider.CoreOf[chat.Core]. Who a person is in the service, the provider knows from its own store; core is asked
// about the person of kam.
type Core interface {
	// Addresses are where the service reaches this kam.
	Addresses() Addresses
	// Can says whether a person has a right of the workspace, such as integrations.manage.
	Can(ctx context.Context, person uuid.UUID, permission string) (bool, error)

	// Pilot: how it reads a message and answers a question (pilot.go).
	Pilot

	// Notifications. Core decides what to tell whom; the provider renders and posts it.

	// LeaseNotifications takes the due notifications of one person about one item, and sets their next attempt.
	LeaseNotifications(ctx context.Context) ([]Delivery, error)
	// Notification is the changes of activities as the person may see them now: none of an item they may no longer
	// read. Pending keeps those still waiting for the service and not seen in kam.
	Notification(ctx context.Context, person uuid.UUID, activities []int64, pending bool) ([]Change, error)
	// FinishNotifications drops the deliveries of these activities to the person: sent, or not to be sent any more.
	FinishNotifications(ctx context.Context, person uuid.UUID, activities []int64) error
	// NotificationsLater tries the deliveries again soon, without counting this attempt: the service asked to slow
	// down.
	NotificationsLater(ctx context.Context, person uuid.UUID, activities []int64) error
	// DropNotifications drops, in tx, everything waiting for the person, who turned the service's messages off.
	DropNotifications(ctx context.Context, tx pgx.Tx, person uuid.UUID) error

	// Thread posts.

	// ThreadChanges are the changes of an item to post to a thread, each only while the person who turned updates on
	// or shared it may still edit the item.
	ThreadChanges(ctx context.Context, item uuid.UUID, posts []ThreadPost) ([]ThreadChange, error)

	// Files that people asked to keep from the service.

	// FileLimits are the largest file kam keeps and the longest a download may take.
	FileLimits() (size int64, wait time.Duration)
	// ValidFileName says whether kam keeps a file under this name.
	ValidFileName(name string) bool
	// LeaveOutSecrets is the text without what looks like a password or key, by the rules of Pilot.
	LeaveOutSecrets(text string) string
	// ReceiveFile keeps what is read in a temporary file, with its size, media type and checksum.
	ReceiveFile(body io.Reader) (ReceivedFile, error)
	// PutFile stores a received file and gives its ID; DeleteObject removes one that was stored.
	PutFile(ctx context.Context, file ReceivedFile) (uuid.UUID, error)
	DeleteObject(ctx context.Context, id uuid.UUID) error
	// Attach adds a stored file to an item, or to its comment, in the provider's transaction. It is false, and
	// nothing is added, when the person may no longer edit the item.
	Attach(ctx context.Context, tx pgx.Tx, file Attachment) (bool, error)
	// ItemKey is the key and number of an item, such as ATL and 42.
	ItemKey(ctx context.Context, item uuid.UUID) (string, int64, error)
	// StoresFiles says whether this kam keeps files, so files from the service can be attached.
	StoresFiles() bool

	// People.

	// Sender is a person, whose account in the service the provider knows, while they are active in kam, with
	// whether their role includes Pilot. It is pgx.ErrNoRows for anyone else. In tx, the person stays as they are
	// until it ends; tx may be nil.
	Sender(ctx context.Context, tx pgx.Tx, person uuid.UUID) (Sender, error)
	// ActivePeople are the names of those of the people who are active in kam.
	ActivePeople(ctx context.Context, tx pgx.Tx, people []uuid.UUID) ([]PersonName, error)
	// Names are the names of people, whether or not they are active.
	Names(ctx context.Context, people []uuid.UUID) ([]PersonName, error)

	// Work items, as the person may see and change them. A tx is the provider's transaction, or nil for none.

	// Item is an item of a project by its number, while the person may read it.
	Item(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (Item, error)
	// ItemNumber is the number of an item of a project by its ID, while the person may read it.
	ItemNumber(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID) (int64, error)
	// ReadableItems are those of the items that the person may read, by their key and number.
	ReadableItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, items []uuid.UUID) ([]Found, error)
	// ItemsByNumber are the items, not archived, with this number in the projects the person may read, the most
	// recently changed first.
	ItemsByNumber(ctx context.Context, tx pgx.Tx, person uuid.UUID, number int64) ([]Found, error)
	// SimilarItems are the items, not archived, that the person may read and whose words are like the search, the best
	// match first. With recent, the most recently changed comes first among those that match the title as well.
	SimilarItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, search string, limit int32, recent bool) ([]Found, error)
	// WritableItem is the ID of an item that the person may edit, locked until tx ends.
	WritableItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (uuid.UUID, error)
	// CanEdit says whether the person may edit an item.
	CanEdit(ctx context.Context, tx pgx.Tx, person, item uuid.UUID) (bool, error)
	// ItemAccess is what the person may do with an item of a project, for the provider's addresses about the item. It
	// is pgx.ErrNoRows when the item is not of the project.
	ItemAccess(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (ItemAccess, error)
	// ItemActivities are the IDs of the activity of an item of a project, its comments among it, while the person may
	// read the item.
	ItemActivities(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]int64, error)
	// IsComment says whether an activity is a comment of an item.
	IsComment(ctx context.Context, item uuid.UUID, activity int64) (bool, error)
	// WritableItems are the items, not archived, that the person may edit, best match first. With filter false
	// the search only orders them.
	WritableItems(ctx context.Context, person uuid.UUID, search string, filter bool, limit int32) ([]ItemChoice, error)
	// SearchItems are the cards of up to five items that the person, while active, finds by key or title.
	SearchItems(ctx context.Context, person uuid.UUID, search string) ([]Card, error)
	// Details are the links, relations, files, sub-items and recent activity of an item that the person may read.
	Details(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (Details, error)
	// BoardStates are the statuses of a project's board, with whether the person may edit there.
	BoardStates(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]State, error)
	// Labels are the labels of a project that the person may read.
	Labels(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]Label, error)
	// WritableProjects are the projects where the person may create work, or the one of key when it is set.
	WritableProjects(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string) ([]Project, error)
	// Choices are the values of the fields of a project where the person may create work: of one field, or of all
	// when field is "", whose names have search in them, up to limit of each.
	Choices(ctx context.Context, tx pgx.Tx, person uuid.UUID, key, field, search string, limit int32) ([]Choice, error)
	// AssigneeEmail is the email of a person who may be assigned in a project where the person may create work.
	AssigneeEmail(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, assignee uuid.UUID) (string, error)
	// ListNames are the names among candidates of the statuses, modules and cycles that the person can read.
	ListNames(ctx context.Context, person uuid.UUID, candidates []string) ([]Name, error)
	// ListItems is a page of the work the person can read, up to one more item than a page shows.
	ListItems(ctx context.Context, person uuid.UUID, query ListQuery) ([]ListItem, error)

	// MarkChange marks the changes made in tx as made in the service, as their activity shows.
	MarkChange(ctx context.Context, tx pgx.Tx) error
	// AddItem creates an item and gives its ID and number.
	AddItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, item NewItem) (uuid.UUID, int64, error)
	// EditItem changes the fields of an item.
	EditItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, edit ItemEdit) error
	// BulkEdit changes the priority, the assignee and the due date of an item, as the board does for many, and counts
	// what changed. An empty priority keeps it.
	BulkEdit(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, priority string, setAssignee bool, email string, due *string) (int32, error)
	// PlanItem sets the module and the cycle of an item.
	PlanItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, module, cycle pgtype.UUID) error
	// AddLabel adds a label to an item. It is pgx.ErrNoRows when the label is not of the project.
	AddLabel(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, label uuid.UUID) error
	// RemoveLabel takes a label off an item.
	RemoveLabel(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, label uuid.UUID) error
	// SetAssignee assigns a person to an item, or unassigns them.
	SetAssignee(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, assignee uuid.UUID, assigned bool) error
	// MoveItem gives an item a status and counts what moved. It is a *BlockedWork when open work blocks it, and
	// anyway completes it where the project only warns.
	MoveItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, state uuid.UUID, anyway bool) (int32, error)
	// Comment adds a comment to an item and gives its ID.
	Comment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, body string) (int64, error)
	// React puts the person's reaction on a comment, or takes it off, as made in the service, and says whether that
	// changed anything. It is pgx.ErrNoRows when the person may not read the comment's item, and false for an emoji
	// that kam does not keep.
	React(ctx context.Context, tx pgx.Tx, person uuid.UUID, comment int64, emoji string, added bool) (bool, error)

	// What the person changed, and taking it back.

	// OwnChanges are the person's own comments and changes of an item's fields: those of ids, or without ids what tx
	// just recorded. Each says whether the item still has the value it set.
	OwnChanges(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, ids []int64) ([]OwnChange, error)
	// DeleteOwnComment deletes a comment of the person, while they may edit the item.
	DeleteOwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64) error
	// DeleteUntouched deletes an item that the person created, while nothing else has happened to it, and counts what
	// it deleted.
	DeleteUntouched(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (int64, error)
	// CancelUndone drops the notifications of undone changes, and of the changes that undid them for whoever was not
	// told of the first. Reassigning back is never announced.
	CancelUndone(ctx context.Context, tx pgx.Tx, undone, reverted []int64) error

	// The rules of what a field takes, as everywhere in kam.

	// ValidProjectKey says whether a text is a project key, such as ATL.
	ValidProjectKey(key string) bool
	// ValidDay says whether a day such as 2026-12-31 is one; nil and "" are.
	ValidDay(day *string) bool
	// ValidPriority says whether a text is a priority.
	ValidPriority(priority string) bool
	// WrongDates says whether a change failed because the due date was before the start date.
	WrongDates(err error) bool
}

// ItemAccess is what a person may do with an item: read it and edit it, and whether they are active in kam.
type ItemAccess struct {
	Read, Edit, Active bool
}

// Delivery is a change waiting to be sent to a person, and how often it was tried.
type Delivery struct {
	Person   uuid.UUID
	Activity int64
	Attempts int32
}

// Change is a change of a work item as a person may see it now, with the item as it is now.
type Change struct {
	ActivityID int64
	ItemID     uuid.UUID
	ProjectKey string
	Number     int64
	Title      string
	State      string
	StateGroup string
	StateIcon  string
	Priority   string
	// Labels are each the label's icon, a colon and the name.
	Labels   []string
	Assignee string
	DueDate  string
	Module   string
	Cycle    string
	// Field is what changed, as the person is told of it.
	Field         string
	ActorName     string
	At            pgtype.Timestamptz
	ChangedState  string
	ChangedIcon   string
	PriorPriority string
	NextPriority  string
	Comment       string
	Mentioned     bool
	CanEdit       bool
}

// ThreadPost is a change to post to a thread, and the person who turned updates on or shared it.
type ThreadPost struct {
	Activity int64
	Sharer   uuid.UUID
}

// ThreadChange is a change to post to a thread, with the item it is of.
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

// ReceivedFile waits in a temporary file, because its checksum must be known before it is stored.
type ReceivedFile struct {
	*os.File
	Size              int64
	MediaType, Digest string
}

// Discard removes the temporary file.
func (f ReceivedFile) Discard() {
	f.Close()
	os.Remove(f.Name())
}

// Attachment is a stored file for an item, and for one of its comments when Comment is set, added by a person.
type Attachment struct {
	ID, Item, By      uuid.UUID
	Comment           *int64
	Name              string
	Size              int64
	MediaType, Digest string
}

// Addresses are where the service reaches this kam, below each of which the provider has its own addresses: the
// origin that sign-in and installing come back to, the origin of its commands, and the origin of its interactions and
// events. Each is the origin of this kam, or of the relay that forwards to it in development, and is https:// once
// the service can reach it.
type Addresses struct {
	CallbackOrigin, CommandOrigin, InteractionOrigin string
}
