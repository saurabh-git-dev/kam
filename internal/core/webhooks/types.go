package webhooks

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// What the webhook addresses read and answer (ATL-225).

// Webhook is one address that kam calls when work changes.
type Webhook struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// The whole address for its owner; only the machine for others, since the address is often a key.
	URL          string             `json:"url" doc:"The whole address for its owner, only the machine for others."`
	Events       []string           `json:"events" enum:"item.created,item.changed,comment.created"`
	Texts        bool               `json:"texts" doc:"Whether calls carry the texts of items and comments."`
	Enabled      bool               `json:"enabled"`
	AllProjects  bool               `json:"allProjects"`
	Projects     []string           `json:"projects" doc:"Keys of the projects it is for, unless allProjects."`
	Stopped      string             `json:"stopped" enum:",gone,failing" doc:"Why kam turned it off, or empty."`
	FailingSince pgtype.Timestamptz `json:"failingSince"`
	Mine         bool               `json:"mine"`
	Owner        string             `json:"owner"`
	OwnerActive  bool               `json:"ownerActive"`
}

// WebhookChange is a new webhook, or new settings for one.
type WebhookChange struct {
	Name        string   `json:"name" check:"max=200" doc:"Up to 40 characters once spaces are tidied."`
	URL         string   `json:"url,omitempty" format:"uri" check:"max=2048" doc:"Only when adding one; it cannot change."`
	Events      []string `json:"events" enum:"item.created,item.changed,comment.created" check:"max=3" doc:"At least one."`
	Projects    []string `json:"projects,omitempty" check:"max=1000" doc:"Project keys; needed unless allProjects."`
	Texts       bool     `json:"texts,omitempty"`
	AllProjects bool     `json:"allProjects,omitempty"`
	Enabled     bool     `json:"enabled,omitempty"`
}

func (w WebhookChange) input() WebhookInput {
	return WebhookInput{Name: w.Name, URL: w.URL, Events: w.Events, Projects: w.Projects, Texts: w.Texts, AllProjects: w.AllProjects, Enabled: w.Enabled}
}

// Delivery is one call to a webhook, newest first.
type Delivery struct {
	ID        uuid.UUID          `json:"id"`
	Event     string             `json:"event" enum:"item.created,item.changed,comment.created,test"`
	CreatedAt time.Time          `json:"createdAt"`
	DueAt     pgtype.Timestamptz `json:"dueAt" doc:"When it is tried again, or null when it is done."`
	Attempts  int32              `json:"attempts"`
	Status    int32              `json:"status" doc:"The HTTP status of the last try, or 0."`
	Problem   string             `json:"problem"`
	SentAt    pgtype.Timestamptz `json:"sentAt"`
	Item      string             `json:"item" doc:"The key of the work item, such as ATL-42, or empty."`
}

// WebhookSecret is the secret that signs a webhook's calls. kam shows it once.
type WebhookSecret struct {
	ID     uuid.UUID `json:"id"`
	Secret string    `json:"secret"`
}
