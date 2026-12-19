package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
)

// The lines of an answer as it is written (application/x-ndjson): ChatQuiet, ChatText, ChatStep and last ChatEnd.
type (
	// ChatQuiet keeps a quiet connection open while the model thinks.
	ChatQuiet struct{}
	// ChatText is the next piece of the answer's text.
	ChatText struct {
		Text string `json:"text"`
	}
	// ChatStep is a lookup, while it runs and again when it is done.
	ChatStep struct {
		Step    assistant.Step `json:"step"`
		Running bool           `json:"running,omitempty"`
	}
	// ChatEnd is the last line. Ending is empty for a finished answer.
	ChatEnd struct {
		End     bool   `json:"end"`
		Ending  string `json:"ending" enum:",stopped,limit,declined,cut_off,failed"`
		Message string `json:"message"`
	}
)

// One answer, with all its lookups. AISpend counts a longer one as abandoned.
const AnswerTimeout = 5 * time.Minute

// Research is the longer work of finding a cause or making a plan. It has its own limits.
const (
	Research        = "research"
	ResearchTimeout = 20 * time.Minute
	researchLookups = 60
	researchRead    = 500_000
	// researchTokens is input and output tokens. After that, Pilot finishes with what it has.
	researchTokens = 2_000_000
	researchChat   = 1_200_000
	// moreRounds is how often it may still prepare a card after a limit.
	moreRounds = 3
)

// ErrStopped means that the person pressed Stop.
var ErrStopped = errors.New("stopped by the person")

// MaxChat is the size of a whole conversation, in bytes.
func MaxChat(research string) int {
	if research != "" {
		return researchChat
	}
	return assistant.MaxChat
}

// Answer holds what one running answer needs.
type Answer struct {
	Service   Service
	Who       assistant.Caller
	Chat      uuid.UUID
	Providers assistant.Providers
	Usage     int64
	// Used is what the finished calls used.
	Used    assistant.Usage
	Model   string
	History []assistant.Message
	Web     assistant.Web
	Sources assistant.Sources
	Outside *pilotOutside
	// NoLookups makes it answer at once, with what it was given.
	NoLookups bool
	// Research is the kind of longer work this chat is for, or empty.
	Research string
	Emit     func(any)
	// final is the text of the last message, without what was said between lookups.
	Final string
}

// Run goes back and forth with the model until it has answered. Each finished round is saved as it happens.
// An unfinished round returns its text, and the tokens to keep when it is unknown whether the call was billed.
func (a *Answer) Run(ctx context.Context) (partial string, held int64, err error) {
	lookups, read, pauses, after := 0, 0, 0, 0
	mayLook, mayRead := assistant.MaxLookups, assistant.MaxRead
	if a.Research != "" {
		mayLook, mayRead = researchLookups, researchRead
		a.Providers.Deep = true
	}
	full := func() bool {
		return lookups >= mayLook || read >= mayRead || a.Research != "" && a.Used.Tokens() >= researchTokens
	}
	said := ""
	for round := 0; ; round++ {
		estimate := a.Providers.ReserveChat(a.History, a.Web, a.Outside.Offers)
		if round > 0 {
			if err := a.Service.growAI(ctx, a.Usage, a.Used.Tokens()+estimate); err != nil {
				return "", 0, err
			}
		}
		last := a.NoLookups || full()
		if last && a.Research != "" {
			// A plan is worth little without its card, so that may still be prepared.
			after++
			last = after > moreRounds
		}
		reply, err := a.Providers.Chat(ctx, a.History, a.Web, a.Outside.Offers, last, func(text string) { a.Emit(ChatText{Text: text}) },
			func(step assistant.Step, running bool) { a.Emit(ChatStep{Step: step, Running: running}) })
		read += reply.Read
		a.Used = a.Used.Add(reply.Usage)
		if reply.Model != "" {
			a.Model = reply.Model
		}
		if err != nil {
			if reply.Model == "" && !assistant.Unbilled(err) && ctx.Err() == nil {
				held = estimate
			}
			return reply.Text, held, err
		}
		spoken := assistant.Message{Role: "assistant", Content: reply.Content}
		if reply.Paused {
			// The model stopped in the middle of reading pages. It goes on when it gets its own words back.
			if pauses++; pauses > 5 {
				return reply.Text, 0, assistant.ErrCutOff
			}
			if err := a.save(ctx, nil, nil, spoken); err != nil {
				return reply.Text, 0, err
			}
			a.History, said = append(a.History, spoken), strings.TrimSpace(said+"\n\n"+reply.Final)
			continue
		}
		if len(reply.Calls) == 0 {
			a.Final = strings.TrimSpace(said + "\n\n" + reply.Final)
			return "", 0, a.save(ctx, nil, nil, spoken)
		}
		seen := map[string]bool{}
		who := a.Who
		who.Seen = func(project string) { seen[project] = true }
		var results []assistant.Result
		var made []prepared
		var ready []assistant.Step
		for _, call := range reply.Calls {
			who.Suggest = func(suggestions []assistant.Suggestion) { made = append(made, prepared{call.ID, suggestions}) }
			var media []assistant.Media
			who.Show = func(one assistant.Media) { media = append(media, one) }
			a.Emit(ChatStep{Step: assistant.Describe(call, nil), Running: true})
			result := assistant.Result{Call: call, Failed: true, Text: "The limit for this question is reached. Answer with what you have, and say what you did not read."}
			if !full() || a.Research != "" && strings.HasPrefix(call.Name, "suggest_") {
				var known bool
				if result.Text, result.Failed, known = a.Outside.use(ctx, call); !known {
					result.Text, result.Failed = assistant.Tools{Queries: a.Service.Queries, DB: a.Service.DB, Sources: a.Sources}.Run(ctx, who, call.Name, call.Input)
				}
				result.Text, result.Media = assistant.Clip(result.Text), media
			}
			lookups++
			read += len(result.Text) + assistant.Weight(result.Media)
			if ctx.Err() != nil {
				return reply.Text, 0, ctx.Err()
			}
			if step := assistant.Describe(call, &result); step.Suggests {
				// Its card can only be used once it is saved.
				ready = append(ready, step)
			} else {
				a.Emit(ChatStep{Step: step})
			}
			results = append(results, result)
		}
		projects := make([]string, 0, len(seen))
		for key := range seen {
			projects = append(projects, key)
		}
		// Images and PDFs go to the model for this answer only. The saved chat says that they were shown.
		found, kept := assistant.Results(results)
		// A request and its results are saved together, because the model refuses one without the other.
		if err := a.save(ctx, projects, made, spoken, kept); err != nil {
			return reply.Text, 0, err
		}
		for _, step := range ready {
			a.Emit(ChatStep{Step: step})
		}
		a.History = append(a.History, spoken, found)
	}
}

// prepared holds the suggestions from one tool request.
type prepared struct {
	call        string
	suggestions []assistant.Suggestion
}

func (a *Answer) save(ctx context.Context, projects []string, made []prepared, messages ...assistant.Message) error {
	// Finished work is kept even when the person stops at this moment.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return a.Service.Tx(ctx, func(tx pgx.Tx) error {
		q := a.Service.Queries.WithTx(tx)
		if len(projects) > 0 {
			if err := q.NoteChatProjects(ctx, queries.NoteChatProjectsParams{ChatID: a.Chat, Keys: projects}); err != nil {
				return err
			}
		}
		for _, message := range messages {
			if err := q.AddAIMessage(ctx, queries.AddAIMessageParams{ChatID: a.Chat, Role: message.Role, Content: message.Content}); err != nil {
				return err
			}
		}
		for _, p := range made {
			for i, suggestion := range p.suggestions {
				fields, err := json.Marshal(suggestion.Fields)
				if err != nil {
					return err
				}
				if err := q.AddSuggestion(ctx, queries.AddSuggestionParams{ID: uuid.New(), ChatID: a.Chat, CallID: p.call, Position: int32(i), ItemID: suggestion.Item, Fields: fields, Key: suggestion.Project}); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ChatHistory returns the conversation to send, and who spoke last. A retry leaves out the answer that ended early.
func (s Service) ChatHistory(ctx context.Context, chat, person uuid.UUID, retry bool) (history []assistant.Message, last string, err error) {
	rows, err := s.Queries.AIMessages(ctx, queries.AIMessagesParams{ChatID: chat, Actor: person})
	if err != nil {
		return nil, "", err
	}
	if n := len(rows); retry && n > 0 && rows[n-1].Ending != "" {
		rows = rows[:n-1]
	}
	for _, row := range rows {
		last = row.Role
		// An answer that was stopped before its first word has nothing to send.
		if string(row.Content) != "[]" {
			history = append(history, assistant.Message{Role: row.Role, Content: row.Content})
		}
	}
	return history, last, nil
}

func ChatTitle(question string) string {
	title := []rune(strings.Join(strings.Fields(question), " "))
	if len(title) > 80 {
		return strings.TrimSpace(string(title[:79])) + "…"
	}
	return string(title)
}

// growAI holds the tokens of the finished calls and the next one of an answer that is already running.
func (s Service) growAI(ctx context.Context, usage, tokens int64) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if _, err := q.LockAISettings(ctx); errors.Is(err, pgx.ErrNoRows) {
			return Refusal{409, "AI was turned off in this " + product.Name + "."}
		} else if err != nil {
			return err
		}
		count, err := q.GrowAIUsage(ctx, queries.GrowAIUsageParams{ID: usage, Tokens: tokens})
		if err == nil && count == 0 {
			err = Refusal{429, "The AI limit was reached before this answer was finished. A workspace admin can raise it."}
		}
		return err
	})
}

// KeepResearching says that longer work is still going on, and calls stop when the person ended it. The returned function
// ends that.
func (s Service) KeepResearching(ctx context.Context, chat uuid.UUID, usage int64, stop func()) func() {
	over := make(chan struct{})
	gone := make(chan struct{})
	go func() {
		defer close(gone)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-over:
				return
			case <-ticker.C:
			}
			look, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			count, err := s.Queries.KeepResearching(look, queries.KeepResearchingParams{ID: chat, Usage: usage})
			cancel()
			// When the database does not answer for a moment, the next look decides.
			if err == nil && count == 0 {
				stop()
				return
			}
		}
	}()
	return func() {
		close(over)
		<-gone
		end, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := s.Queries.EndResearch(end, queries.EndResearchParams{ID: chat, Usage: usage}); err != nil {
			log.Printf("Research could not be ended: %v", err)
		}
	}
}
