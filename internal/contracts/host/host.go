// Package host is what the core of kam offers its providers, whatever extension points they join: small services,
// each handed only to a provider that names it in About().Uses. A provider takes one out with
// provider.CoreOf[host.Items] and asks it with the person of kam whose rights apply.
package host

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The names a provider gives in About().Uses, one for each service.
const (
	UsesPeople    = "people"
	UsesItems     = "items"
	UsesEdits     = "edits"
	UsesFiles     = "files"
	UsesReminders = "reminders"
	UsesBrand     = "brand"
)

// People is who the people of kam are and what they may do.
type People interface {
	// Can says whether a person has a right of the workspace, such as integrations.manage.
	Can(ctx context.Context, person uuid.UUID, permission string) (bool, error)
	// Sender is a person, whose account in the service the provider knows, while they are active in kam, with
	// whether their role includes Pilot AI. It is pgx.ErrNoRows for anyone else. In tx, the person stays as they are
	// until it ends; tx may be nil.
	Sender(ctx context.Context, tx pgx.Tx, person uuid.UUID) (Sender, error)
	ActivePeople(ctx context.Context, tx pgx.Tx, people []uuid.UUID) ([]PersonName, error)
	// Names are the names of people, whether or not they are active.
	Names(ctx context.Context, people []uuid.UUID) ([]PersonName, error)
	// Mentions are the Markdown that mentions each of these people in a text of the project, and tells them. Whoever may
	// not open the project has none, and must stay plain text.
	Mentions(ctx context.Context, tx pgx.Tx, key string, people []uuid.UUID) (map[uuid.UUID]string, error)
	// Assignable says whether the person may give assignee work in the project, as pgx.ErrNoRows when not.
	Assignable(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, assignee uuid.UUID) error
}

type Sender struct {
	ID     uuid.UUID
	MayAsk bool
}

// Brand is how this kam looks to the people of a service.
type Brand interface {
	// AppIcon is the picture that stands for this kam, a square PNG of 512 pixels: its logo, or the product's icon.
	AppIcon(ctx context.Context) ([]byte, error)
	// SquareIcon makes such a picture from a PNG or JPEG file whose longer side is at most 4096 pixels.
	SquareIcon(file []byte) ([]byte, error)
}
