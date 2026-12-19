package assistant

import (
	"kam/internal/contracts/inference"
	"context"
	"errors"
	"net/http"
	"slices"
)

// Provider is one company that can answer, with the key this kam set for it.
type Provider struct {
	// Kind is the provider's kind in inference.Models, such as claude, openai or openrouter.
	Kind, Key string
	// Model is set by an admin. A provider with a fixed model does not use it.
	Model string
}

func (p Provider) settings(client *http.Client) inference.Settings {
	return inference.Settings{HTTP: client, Key: p.Key, Model: p.Model}
}

// model is the provider's implementation. An unknown kind answers nothing.
func (p Provider) model() inference.Model {
	if model, ok := inference.Lookup(p.Kind); ok {
		return model
	}
	return unknown{}
}

// unknown stands for a kind that no provider registered, such as one taken out of kam.
type unknown struct{}

var errUnknown = errors.New("no provider of this kind")

func (unknown) Chat(context.Context, inference.Settings, inference.Turn) (inference.Reply, error) {
	return inference.Reply{}, errUnknown
}
func (unknown) Complete(context.Context, inference.Settings, inference.Request) (inference.Answer, error) {
	return inference.Answer{}, errUnknown
}
func (unknown) Check(context.Context, inference.Settings) error { return errUnknown }
func (unknown) Models(context.Context, inference.Settings) ([]inference.ModelInfo, error) {
	return nil, errUnknown
}
func (unknown) Fixed() string { return "" }

// Providers are asked in order. The next one is asked only when one cannot answer at all, and never because of what it said.
type Providers struct {
	HTTP *http.Client
	List []Provider
	// Instructions are what this kam adds to the rules for chats.
	Instructions string
	// Deep lets a model that can think do so longer, for research.
	Deep bool
	// Report hears how each one did. The error is nil when it answered. The failure is empty when another one would not help.
	Report func(kind, failure string, err error)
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
		if p.Report != nil && (err == nil || failure != "" || inference.Refused(err)) {
			p.Report(one.Kind, failure, err)
		}
		if failure == "" || begun {
			return err
		}
		// An answer takes several calls. The next one does not wait for this provider again.
		i := slices.IndexFunc(p.List, func(other Provider) bool { return other.Kind == one.Kind })
		copy(p.List[i:], p.List[i+1:])
		p.List[len(p.List)-1] = one
	}
	return err
}

// ReserveChat is the most tokens that the next call may use, to hold back before it.
func (p Providers) ReserveChat(history []Message, web Web, offers []Offer) int64 {
	size := len(instructed(chatRules, p.Instructions)) + 17000 + offerSize(offers) // The own tools are about that long.
	for _, message := range history {
		encoded, weight := mediaSize(message.Content)
		size += len(message.Content) - encoded + weight
	}
	return int64(size)/3 + web.extra() + chatTokens
}

// Reserve is the most tokens that a call may use, to hold back before it. Three bytes per token is on the high side
// for text.
func Reserve(r Request) int64 {
	return int64(len(r.System)+len(r.Prompt))/3 + 200 + r.MaxTokens
}

// Chat asks for the next reply and passes its text on as it arrives. With `last`, the model must answer without more lookups.
// A reply that ended early still returns its text and its usage.
func (p Providers) Chat(ctx context.Context, history []Message, web Web, offers []Offer, last bool, said func(string), looked func(step Step, running bool)) (reply Reply, err error) {
	var before inference.Usage
	effort := "medium"
	if p.Deep {
		effort = "high"
	}
	turn := inference.Turn{Rules: instructed(chatRules, p.Instructions), History: history, Tools: tools, Offers: offerTurn(offers),
		Web: inference.Web{On: web.On, Sites: web.Sites}, Last: last, Effort: effort, MaxTokens: chatTokens}
	err = p.try(ctx, func(one Provider) (bool, error) {
		begun := false
		turn.Said = func(text string) { begun = true; said(text) }
		turn.Looked = func(step Step, running bool) { begun = true; looked(step, running) }
		var err error
		reply, err = one.model().Chat(ctx, one.settings(p.HTTP), turn)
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
	var before inference.Usage
	err = p.try(ctx, func(one Provider) (bool, error) {
		var err error
		answer, err = one.model().Complete(ctx, one.settings(p.HTTP), request)
		answer.Usage.Provider = one.Kind
		before = before.Add(answer.Usage)
		answer.Usage = before
		return false, err
	})
	return answer, err
}

// Check confirms that a key works and can use the model. It uses no tokens.
func (p Providers) Check(ctx context.Context) error {
	for _, one := range p.List {
		return one.model().Check(ctx, one.settings(p.HTTP))
	}
	return nil
}

// Models lists what can be chosen for a provider.
func (p Providers) Models(ctx context.Context, one Provider) ([]ModelInfo, error) {
	return one.model().Models(ctx, one.settings(p.HTTP))
}
