// Package assistant is what Pilot, kam's AI, offers the rest of kam as a service, such as kam's bot in a chat service
// asking about a message its rules could not read. Core owns it; internal/core/pilot answers it.
package assistant

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service interface {
	// Ready says whether AI is on in this kam and has a model. tx may be nil.
	Ready(ctx context.Context, tx pgx.Tx) (bool, error)
	// Ask starts an answer by Pilot, which is also a private chat of the person in kam. It is a Refusal when AI is
	// off. The returned func writes the answer, which can take long, and hands it to deliver.
	Ask(ctx context.Context, question Question, deliver func(context.Context, Answer)) (func(context.Context), error)
	// LastAnswer is the text of Pilot's last answer in one of the person's chats, such as to share it. Anyone else's
	// chat, or one that reads a project the person can no longer read, is pgx.ErrNoRows.
	LastAnswer(ctx context.Context, person, chat uuid.UUID) (string, error)
}

type Question struct {
	Asker Asker
	Text  string
	// Chat goes on in one of the asker's chats, such as with the choice they pressed. Zero starts a new one.
	Chat uuid.UUID
	// Where is the place it was asked. Its chat in kam starts archived.
	Where Surface
}

// Surface is a place outside kam's pages where a question is asked. Only the asker sees the answer there, kept short,
// with a link to the same chat in kam below it.
type Surface struct {
	Kind string // What the AI used is counted under, such as the kind of a chat provider.
	Name string // Told to Pilot, such as the name of the chat service.
	// Place is where a reminder asked for here can be posted for everyone there, as the notification channel of the
	// same kind reads it, such as a thread. Empty where it can't post. The model never writes it.
	Place json.RawMessage
}

// Asker is a person who asks Pilot, as core knows them. MayAsk says whether their role includes Pilot AI.
type Asker struct {
	ID                uuid.UUID
	Email, Name, Role string
	Permissions       []string
	MayAsk            bool
}

// Answer is what Pilot answered, in Markdown, in the person's chat in kam. When Failed, Text says why there is no
// answer, and the chat is gone.
type Answer struct {
	Chat   uuid.UUID
	Text   string
	Failed bool
	// Actions are what Pilot did while answering, which the surface may offer buttons for.
	Actions []Action
	// Choices are the answers Pilot offered to the question it ends with. The surface shows them as buttons, and one
	// pressed goes on in the same chat as the person's reply.
	Choices []string
}

// Action is a reminder Pilot made or changed for the person while answering.
type Action struct {
	Reminder uuid.UUID
	Once     bool     // It runs once, so it can move to later.
	Posted   bool     // It is posted where it was asked.
	OnlyMe   bool     // Only the person sees it there.
	Item     string   // The work item it is about, by key.
	Others   []string // Other work items Pilot considered when it guessed the item, by key.
}

type Refusal struct{ Message string }

func (r Refusal) Error() string { return r.Message }
