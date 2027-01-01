package engine

import (
	"context"
	"errors"
	"kam/internal/contracts/points/ai"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Provider is one way to ask: a model through one account of its provider.
type Provider struct {
	// Kind is the provider's kind in ai.Models, as its provider registered it.
	Kind, Key string
	// Model is the name the provider knows the model by.
	Model string
	// Effort is how hard the model thinks, or empty when it has no such setting.
	Effort string
	// Account and ModelID say whose key it is and which model of the registry, for what is written down of the call.
	Account, ModelID uuid.UUID
	// MaxOutput is the longest reply the model can write, from the registry; 0 when it does not say.
	MaxOutput int64
}

func (p Provider) settings(client *http.Client) ai.Settings {
	return ai.Settings{HTTP: client, Key: p.Key, Model: p.Model}
}

func (p Provider) model() ai.Model {
	if model, ok := ai.Lookup(p.Kind); ok {
		return model
	}
	return unknown{}
}

type unknown struct{}

var errUnknown = errors.New("no provider of this kind")

func (unknown) Chat(context.Context, ai.Settings, ai.Turn) (ai.Reply, error) {
	return ai.Reply{}, errUnknown
}
func (unknown) Complete(context.Context, ai.Settings, ai.Request) (ai.Answer, error) {
	return ai.Answer{}, errUnknown
}
func (unknown) Check(context.Context, ai.Settings) error { return errUnknown }
func (unknown) Models(context.Context, ai.Settings) ([]ai.ModelInfo, error) {
	return nil, errUnknown
}
func (unknown) Defaults() []ai.ModelInfo { return nil }

// Providers are asked in order. The next one is asked only when one cannot answer at all, and never because of what it said.
// The order is Pilot's: the models of the task, and for each the accounts that may run it.
type Providers struct {
	HTTP         *http.Client
	List         []Provider
	Instructions string
	// Window is the context window of the first model, in tokens; 0 when it is not known.
	Window int32
	// CompactAt is how many tokens a conversation on the first model may hold before it is summarised; 0 when not known.
	CompactAt int32
	// Reads are the files that each model of the list can be shown, by its ID in the registry.
	Reads map[uuid.UUID][]ai.ReadableFiles
	// Report hears how each one did. The error is nil when it answered. The failure is empty when another one would not help.
	Report func(one Provider, failure string, err error)
	// Used hears of every call that was made, with the model that answered, what it used and how long it took, also
	// when it failed.
	Used func(ctx context.Context, one Provider, model string, used ai.Usage, took time.Duration, err error)
}

// AnswererReads are the files that the model which is asked next can be shown. One that failed went to the end of the
// list.
func (p Providers) AnswererReads() []ai.ReadableFiles {
	if len(p.List) == 0 {
		return nil
	}
	return p.Reads[p.List[0].ModelID]
}

// try asks one after the other until one answers. Ask returns whether the person has read something of the answer already.
func (p Providers) try(ctx context.Context, ask func(Provider) (begun bool, err error)) (err error) {
	err = errors.New("there is no AI provider")
	for _, one := range slices.Clone(p.List) {
		var begun bool
		if begun, err = ask(one); ctx.Err() != nil {
			return err
		}
		failure := Failure(err)
		if p.Report != nil && (err == nil || failure != "" || ai.Refused(err)) {
			p.Report(one, failure, err)
		}
		if failure == "" || begun {
			return err
		}
		// An answer takes several calls. The next one does not wait for this one again.
		i := slices.Index(p.List, one)
		copy(p.List[i:], p.List[i+1:])
		p.List[len(p.List)-1] = one
	}
	return err
}

func (p Providers) used(ctx context.Context, one Provider, model string, used ai.Usage, began time.Time, err error) {
	if p.Used != nil {
		p.Used(ctx, one, model, used, time.Since(began), err)
	}
}

// maxTokens is the most that one reply of a chat may use: all the model can write, thinking included.
func maxTokens(one Provider) int64 {
	if one.MaxOutput > 0 {
		return one.MaxOutput
	}
	// A provider needs some limit, and the registry does not know this model's.
	return unknownOutput
}

// Hears is told what happens while a reply is written.
type Hears struct {
	Said func(text string)
	// Thinks hears when the model starts to think and when it stops.
	Thinks func(bool)
	// Thought hears a summary of what it thinks. It is only for the person who asked, so without it none is asked for.
	Thought func(text string)
	Looked  func(step Step, running bool)
}

// Chat asks for the next reply and passes its text on as it arrives. With `last`, the model must answer without more lookups.
// A reply that ended early still returns its text and its usage.
func (p Providers) Chat(ctx context.Context, history []Message, web Web, offers []Offer, last bool, hears Hears) (reply Reply, err error) {
	var before ai.Usage
	turn := ai.Turn{Rules: instructed(chatRules, p.Instructions), History: history, Tools: tools, Offers: offerTurn(offers),
		Web: ai.Web{On: web.On, Sites: web.Sites}, Last: last, Thinks: hears.Thinks, Thought: hears.Thought}
	err = p.try(ctx, func(one Provider) (bool, error) {
		begun := false
		turn.Said = func(text string) { begun = true; hears.Said(text) }
		turn.Looked = func(step Step, running bool) { begun = true; hears.Looked(step, running) }
		var err error
		turn.Effort, turn.MaxTokens = one.Effort, maxTokens(one)
		turn.History = readableBy(p.Reads[one.ModelID], history)
		began := time.Now()
		reply, err = one.model().Chat(ctx, one.settings(p.HTTP), turn)
		p.used(ctx, one, reply.Model, reply.Usage, began, err)
		// What an earlier one used before it failed belongs to this reply too.
		reply.Usage.Provider = one.Kind
		before = before.Add(reply.Usage)
		reply.Usage = before
		return begun, err
	})
	return reply, err
}

// Complete asks one question. A declined or cut-off answer still returns its usage.
func (p Providers) Complete(ctx context.Context, request Request) (answer Answer, err error) {
	var before ai.Usage
	err = p.try(ctx, func(one Provider) (bool, error) {
		var err error
		request.Effort = one.Effort
		began := time.Now()
		answer, err = one.model().Complete(ctx, one.settings(p.HTTP), request)
		p.used(ctx, one, answer.Model, answer.Usage, began, err)
		answer.Usage.Provider = one.Kind
		before = before.Add(answer.Usage)
		answer.Usage = before
		return false, err
	})
	return answer, err
}
