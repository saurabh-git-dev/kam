package host

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ExternalConversations keeps which conversations of the provider's service are linked to work items, and core posts
// the changes of an item into those with updates on, through the provider's externalconversation.Family.Post. Each call
// is about the provider it was handed to, and checks the person's right on the item itself. A tx is the provider's
// transaction, or nil for none.
type ExternalConversations interface {
	// Link links a conversation to an item that the person may edit, and says whether it did. With updates, the
	// item's changes are posted there as the person; without, a link that exists keeps its updates.
	Link(ctx context.Context, tx pgx.Tx, person, item uuid.UUID, place ConversationPlace, updates bool) (bool, error)
	// Unlink removes the link of an item that the person may edit, and says whether there was one.
	Unlink(ctx context.Context, tx pgx.Tx, person, item uuid.UUID, place ConversationPlace) (bool, error)
	// LinkedItems are the items linked to a conversation that the person may read.
	LinkedItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, place ConversationPlace) ([]Found, error)
	// Links are the conversations linked to an item of a project, with the comments shared into each, while the person
	// is active and may read the item.
	Links(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]ConversationLink, error)
	// WritableLink is the conversation of a link of an item that the person may edit, or pgx.ErrNoRows.
	WritableLink(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64) (ConversationPlace, error)
	// SetUpdates turns the updates of a link on, as the person, or off, which drops the changes still waiting.
	// It is pgx.ErrNoRows when the person may not edit the item.
	SetUpdates(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64, on bool) error
	// Share posts a comment of the item into a linked conversation now, as the person, and says whether it was not
	// shared there before.
	Share(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64, comment int64) (bool, error)
	// Count is how many conversations of the provider are linked to work items.
	Count(ctx context.Context) (int64, error)
	// Clear forgets every conversation of the provider, as when its service's data is removed.
	Clear(ctx context.Context, tx pgx.Tx) error
}

// ConversationPlace is a conversation in the service, or one message of it.
type ConversationPlace struct {
	Channel, Thread string
	// Message is empty for the conversation itself.
	Message string
}

type ConversationLink struct {
	// ID names the link of this item.
	ID int64
	ConversationPlace
	LinkedAt time.Time
	LinkedBy pgtype.UUID
	Updates  bool
	// Shared are the comments shared into the conversation.
	Shared []int64
}
