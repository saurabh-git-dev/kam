// Package assistant is what Pilot, kam's AI, offers the rest of kam as a service, such as kam's bot in a chat service
// asking about a message its rules could not read. Core owns it; internal/core/pilot answers it.
package assistant

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service interface {
	// Ready says whether AI is on in this kam and has a model. tx may be nil.
	Ready(ctx context.Context, tx pgx.Tx) (bool, error)
	// Ask starts an answer by Pilot, which is also a private chat of the person in kam. It is a Refusal when AI is
	// off. The returned func writes the answer, which can take long, and hands it to deliver.
	Ask(ctx context.Context, question Question, deliver func(context.Context, Answer)) (func(context.Context), error)
}

type Question struct {
	Asker Asker
	Text  string
	Where Surface
	// Category is what the chat is listed under in kam, chosen by whoever asks. The chat starts archived.
	Category string
}

// Surface is a place outside kam's pages where a question is asked. Only the asker sees the answer there, kept short,
// with a link to the same chat in kam below it.
type Surface struct {
	Kind string // What the AI used is counted under, such as the kind of a chat provider.
	Name string // Told to Pilot, such as the name of the chat service.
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
}

type Refusal struct{ Message string }

func (r Refusal) Error() string { return r.Message }
