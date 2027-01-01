package host

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Discussions is what a provider keeps of its service in kam, with no person's rights: what of it is linked to work
// items, and the messages and members of the channels kam syncs. Each call is about the provider it was handed to.
type Discussions interface {
	// Count is how many conversations of the provider are linked to work items.
	Count(ctx context.Context) (int64, error)
	// Synced says whether the messages of a channel, or of a thread of it, are stored: the check for a message that
	// comes in.
	Synced(ctx context.Context, channel, thread string) (bool, error)
	// SaveMessages stores new and edited messages of a channel, each with its text as Markdown and its files. Core
	// scrubs secrets from the text and the names of the files first, and fetches the files afterwards.
	SaveMessages(ctx context.Context, channel string, messages []DiscussionMessage) error
	// DeleteMessage removes a message that was deleted in the service.
	DeleteMessage(ctx context.Context, channel, message string) error
	// AddMember and RemoveMember follow someone joining and leaving a channel in the service.
	AddMember(ctx context.Context, channel string, member DiscussionPerson) error
	RemoveMember(ctx context.Context, channel string, member DiscussionPerson) error
	// SetMembers replaces the members the provider reported for a channel with its full list. People added in kam stay.
	SetMembers(ctx context.Context, channel string, members []DiscussionPerson) error
}

// DiscussionsInTx is Discussions in a unit of work, from Tx.Discussions.
type DiscussionsInTx interface {
	Discussions
	// Clear forgets every conversation of the provider, as when its service's data is removed.
	Clear(ctx context.Context) error
	// Archive is for a provider that was removed, or whose workspace was replaced: its channels with stored messages
	// become read-only, and the others go with their links and subscriptions.
	Archive(ctx context.Context) error
	// SetPerson says which kam person owns an account of the service, in the unit that links or unlinks it. With no
	// owner, the account keeps the name of the one it had.
	SetPerson(ctx context.Context, account DiscussionPerson, owner pgtype.UUID) error
}

// ActingDiscussions keeps which conversations of the provider's service are linked to work items, as the
// acting person may, and core posts the changes of an item into those with updates on, through the provider's
// discussion.Driver.Post. Each call is about the provider it was handed to, and checks the person's right on
// the item itself. These read; ActingDiscussionsInTx changes, in a unit of work.
type ActingDiscussions interface {
	// LinkedItems are the items linked to a conversation that the person may read.
	LinkedItems(ctx context.Context, place DiscussionPlace) ([]Found, error)
	// Links are the conversations linked to an item of a project, with the comments shared into each, while the person
	// is active and may read the item.
	Links(ctx context.Context, key string, item uuid.UUID) ([]DiscussionLink, error)
	// WritableLink is the conversation of a link of an item that the person may edit, or pgx.ErrNoRows.
	WritableLink(ctx context.Context, key string, item uuid.UUID, link int64) (DiscussionPlace, error)
	// SubscribedItems are the items whose changes are posted in a channel itself, that the person may read.
	SubscribedItems(ctx context.Context, channel string) ([]Found, error)
}

// ActingDiscussionsInTx is ActingDiscussions in a unit of work, with what changes the links.
type ActingDiscussionsInTx interface {
	ActingDiscussions
	// Link links a conversation to an item that the person may edit, and says whether it did. With updates, the
	// item's changes are posted there as the person; without, a link that exists keeps its updates.
	Link(ctx context.Context, item uuid.UUID, place DiscussionPlace, updates bool) (bool, error)
	// Unlink removes the link of an item that the person may edit, and says whether there was one.
	Unlink(ctx context.Context, item uuid.UUID, place DiscussionPlace) (bool, error)
	// StopSync stops storing the messages of a whole channel, as who manages discussions may, and says whether they
	// were stored. The channel's linked threads stay synced. It is pgx.ErrNoRows when the person may not.
	StopSync(ctx context.Context, channel string) (bool, error)
	// Share posts a comment of the item into a linked conversation now, as the person, and says whether it was not
	// shared there before.
	Share(ctx context.Context, key string, item uuid.UUID, link int64, comment int64) (bool, error)
	// Subscribe has the changes of an item that the person may edit posted in a channel, or in a thread of it, as
	// the person, and says whether it was not subscribed there before. With comments, new comments are posted too.
	// In a channel core posts the item's card first, through discussion.Driver.PostCard. It is pgx.ErrNoRows when the
	// person may not edit the item.
	Subscribe(ctx context.Context, item uuid.UUID, place DiscussionPlace, comments bool) (bool, error)
	// Unsubscribe ends that for an item that the person may edit, and says whether it was subscribed. The provider
	// says so in the channel itself.
	Unsubscribe(ctx context.Context, item uuid.UUID, place DiscussionPlace) (bool, error)
}

// DiscussionPlace is a channel of the service in the workspace that the provider is connected to, a thread of it, or
// one message.
type DiscussionPlace struct {
	// Thread is empty for the channel itself.
	Channel, Thread string
	// Message is empty for the channel or the thread itself.
	Message string
}

// What a DiscussionPerson is.
const (
	DiscussionPersonKind = "person"
	DiscussionAppKind    = "app"
	// DiscussionSelfKind is kam's own app in the service.
	DiscussionSelfKind = "self"
)

// DiscussionPerson is an author or a member as the service knows them: a person, or an app. It is no kam account.
type DiscussionPerson struct {
	// Workspace is the provider's workspace the account is in, such as a Slack team; Key names the account in it.
	Workspace, Key string
	// Kind is DiscussionPersonKind, DiscussionAppKind or DiscussionSelfKind.
	Kind string
	Name string
}

// DiscussionMessage is a message of a channel, as the service has it now.
type DiscussionMessage struct {
	// Key names the message in its channel. Thread is the key of the message that started its thread, its own key for
	// that one.
	Key, Thread string
	Author      DiscussionPerson
	// Text is Markdown in kam's own form, whatever the service's own markup: the provider converts it, and escapes
	// what was typed and would read as a mark. A mention is the plain name, such as @Meera, never a person of kam.
	Text   string
	SentAt time.Time
	// EditedAt is zero for a message that was not edited.
	EditedAt time.Time
	// Files are all the files of the message as it is now, in order: one that an edit leaves out goes from kam too.
	// Text does not name them.
	Files []DiscussionFile
}

// DiscussionFile is a file of a message, as the service describes it with the message. Core scrubs its name, decides
// whether kam keeps it, and then asks the provider for its content (discussion.Driver.File).
type DiscussionFile struct {
	// Key names the file in the service.
	Key, Name string
	// Size is in bytes, 0 when the service does not say.
	Size      int64
	MediaType string
	// Gone says that the service has no content of it to give, such as a file that was deleted there or is only a link
	// to another service.
	Gone bool
}

type DiscussionLink struct {
	// ID names the link of this item.
	ID int64
	DiscussionPlace
	LinkedAt time.Time
	LinkedBy pgtype.UUID
	Updates  bool
	// Shared are the comments shared into the conversation.
	Shared []int64
}
