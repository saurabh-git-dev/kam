package pilot

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/ai"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
)

// The lines of an answer as it is written (application/x-ndjson): SessionQuiet, SessionThinking, SessionThought, SessionText, SessionStep and last SessionEnd.
type (
	SessionQuiet struct{}
	// SessionThinking says that the model starts to think, or stops.
	SessionThinking struct {
		Thinking bool `json:"thinking"`
	}
	// SessionThought is a piece of the summary of what it thinks.
	SessionThought struct {
		Thought string `json:"thought"`
	}
	SessionText struct {
		Text string `json:"text"`
	}
	SessionStep struct {
		Step    engine.Step `json:"step"`
		Running bool        `json:"running,omitempty"`
	}
	// SessionEnd is the last line. Ending is empty for a finished answer.
	SessionEnd struct {
		End     bool   `json:"end"`
		Ending  string `json:"ending" enum:",stopped,limit,declined,cut_off,failed,empty"`
		Message string `json:"message"`
	}
)

// One answer, with all its lookups. A model can take most of it for one long reply. AISpend counts a longer one as
// abandoned.
const AnswerTimeout = 10 * time.Minute

const (
	// ResearchTimeout is an answer in research mode.
	ResearchTimeout = 15 * time.Minute
	// ChatSurface is an ordinary chat, which a person starts.
	ChatSurface = "chat"
	// CommentSurface is the chat behind an answer to @Pilot in a comment.
	CommentSurface = "comment"
	// researchLookups is the least an answer in research mode may look up, whatever the team's budget for an answer.
	researchLookups = 40
	// defaultWindow is the window of a model whose own is not known, in tokens.
	defaultWindow = 128_000
	// moreRounds is how often it may still prepare a card after a limit.
	moreRounds = 3
	// goesOn is how often an answer that reached the limit of a reply goes on in another one.
	goesOn = 2
)

var ErrStopped = errors.New("stopped by the person")

// ErrEmpty is an answer that only looked things up and then twice said nothing.
var ErrEmpty = errors.New("the model ended without an answer after its lookups")

type Answer struct {
	Service   Service
	Who       engine.Caller
	Chat      uuid.UUID
	Providers engine.Providers
	Asking    *Asking
	Used      engine.Usage
	History   []engine.Message
	Web       engine.Web
	Sources   engine.Sources
	Outside   *pilotOutside
	NoLookups bool
	Research  bool
	// Thoughts asks for a summary of what the model thinks. It can quote anything Pilot read, so it is only for the
	// private chat of the person who asked, never for a comment, a page or a chat service.
	Thoughts bool
	Emit     func(any)
	Final    string
	// Calls are the tools the model called in this answer.
	Calls []engine.Call
	// Did hears of what the tools did, for a surface's buttons.
	Did func(pilotpoint.Action)
	// Offer hears of the answers Pilot offered the person to choose from.
	Offer func([]string)
	// Items hears of the work items the answer is about, where the place shows them.
	Items func(keys []string, total int)
	// Greet hears that the answer is only a reaction to a greeting.
	Greet func(kind string)
	// Origin is where the question was written, in the words of the provider that handed it over.
	Origin json.RawMessage
	// Audience is who the messages of this answer are for: public in the part of a comment's answer that is posted.
	Audience string
	// Taken are the messages of the person that waited for this answer, saved already; the last is the question.
	Taken []int64
	// Trigger is what started the answer: message, choice, schedule or again.
	Trigger string
	// Window is the context window of the chat's model, in tokens, when known. Past most of it, the chat before this question is
	// summarised once while the answer goes on.
	Window int32
	// CompactAt is how many tokens the chat may hold on its model before it is summarised, also inside one answer.
	CompactAt int32
	// Model is the session's own model, which a sub session of a web chat has.
	Model *Chosen
	// Sub is an answer in a sub session, which opens none of its own.
	Sub bool
	// Collector is a sub session that gathers facts for the answer that sent it: it only reads, asks the collector
	// list and may fill more of its window.
	Collector bool
	// briefs are those this answer sent collectors already.
	briefs []string
	// Kind is the kind of question the model said it was asked.
	Kind      string
	compacted bool
}

// Run goes back and forth with the model until it has answered. Each finished round is saved as it happens.
// An unfinished round returns its text.
func (a *Answer) Run(ctx context.Context) (partial string, err error) {
	// Every place starts an answer its own way; what every answer needs is checked here, where all of them pass.
	if a.Window == 0 {
		a.Window = cmp.Or(a.Providers.Window, defaultWindow)
	}
	if a.CompactAt == 0 {
		a.CompactAt = cmp.Or(a.Providers.CompactAt, ai.CompactAt(nil, &a.Window))
	}
	if missing := a.lacks(); len(missing) > 0 {
		return "", fmt.Errorf("an answer lacks %s", strings.Join(missing, ", "))
	}
	budgets, err := a.Service.Queries.AnswerBudgets(ctx)
	if err != nil {
		return "", err
	}
	lookups, read, pauses, after := 0, 0, 0, 0
	mayLook := int(budgets.AnswerLookups)
	switch {
	case a.Sub:
		mayLook = int(budgets.SubSessionLookups)
	case a.Research:
		mayLook = max(mayLook, researchLookups)
	}
	// The lookups of one answer may fill half the model's window; the question and the chat before it need the rest.
	// Past that, older results are shortened and the answer goes on.
	mayRead := int(a.Window) / 2 * bytesPerToken
	if a.Collector {
		mayRead = int(float64(a.Window)*collectorRead) * bytesPerToken
	}
	// showing are the files that the model sees now, also those of an earlier part of this answer.
	showing := engine.ShowingIn(a.History)
	// readFull is when shortening older results frees nothing more.
	readFull := false
	full := func() bool {
		return lookups >= mayLook || a.Used.Input-a.Used.CacheRead+a.Used.Output >= budgets.AnswerTokens || readFull
	}
	text := written{gap: "\n\n"}
	var question string
	// told is whether the model heard that its lookups are used up, and reasked whether an empty answer was asked again.
	told, reasked := false, false
	for round := 0; ; round++ {
		if round > 0 {
			if err := a.Asking.Within(ctx); err != nil {
				return "", err
			}
		}
		last := a.NoLookups || full() || reasked
		if last && a.Research && !reasked {
			// A plan is worth little without its card, so that may still be prepared.
			after++
			last = after > moreRounds
		}
		// Without a word, the model can't tell why its tools are gone, and may end with none of its findings.
		if n := len(a.History) - 1; full() && !told && !a.NoLookups && a.History[n].Role == "user" {
			told = true
			a.History[n] = engine.UsedUp(a.History[n], a.Research && !last)
		}
		hears := engine.Hears{
			Said:   func(text string) { a.Emit(SessionText{Text: text}) },
			Thinks: func(now bool) { a.Emit(SessionThinking{Thinking: now}) },
			Looked: func(step engine.Step, running bool) { a.Emit(SessionStep{Step: step, Running: running}) },
		}
		// Between two halves of a sentence, it would only be in the way.
		if a.Thoughts && !engine.AsksToGoOn(a.History[len(a.History)-1]) {
			hears.Thought = func(text string) { a.Emit(SessionThought{Thought: text}) }
		}
		reply, err := a.Providers.Chat(ctx, a.History, a.Web, a.Outside.Offers, last, hears)
		read += reply.Read
		a.Used = a.Used.Add(reply.Usage)
		if err != nil && engine.TooLong(err) && ctx.Err() == nil {
			// The model could not read it all: the chat before this question is summarised, and it is asked again.
			if done, cerr := a.compact(ctx); cerr != nil {
				return reply.Text, cerr
			} else if done {
				continue
			}
		}
		if errors.Is(err, engine.ErrNothing) && round > 0 && ctx.Err() == nil {
			// After lookups only, no words say nothing: the model is asked once more for what it found.
			if found := cmp.Or(strings.TrimSpace(text.said), question); found == "" && engine.OnlyLooked(a.Calls) {
				if reasked {
					// What it noted on the way is what it found.
					notes, err := a.Service.Queries.SessionNotes(ctx, a.Chat)
					if err != nil || len(notes) == 0 {
						return "", cmp.Or(err, ErrEmpty)
					}
					a.Final = NotesAnswer(notes)
					return "", nil
				}
				reasked = true
				n := len(a.History) - 1
				a.History[n] = engine.AskFindings(a.History[n])
				continue
			}
			// After changes, an answer may end without words: what it did is all there is to show.
			a.Final = cmp.Or(strings.TrimSpace(text.said), question)
			return "", nil
		}
		if err != nil {
			a.logEarly(ctx, reply, err)
			if reply.Full && ctx.Err() == nil {
				if another, err := a.goOn(ctx, reply, &text); err != nil {
					return reply.Text, err
				} else if another {
					continue
				}
			}
			return reply.Text, err
		}
		text.tried = false
		spoken := engine.Message{Role: "assistant", Content: reply.Content}
		if reply.Paused {
			// The model stopped in the middle of reading pages. It goes on when it gets its own words back.
			if pauses++; pauses > 5 {
				a.logEarly(ctx, reply, engine.ErrCutOff)
				return reply.Text, engine.ErrCutOff
			}
			if err := a.save(ctx, nil, nil, spoken); err != nil {
				return reply.Text, err
			}
			a.History = append(a.History, spoken)
			text.add(reply.Final, "\n\n")
			continue
		}
		if len(reply.Calls) == 0 {
			a.Final = cmp.Or(strings.TrimSpace(text.said+text.gap+reply.Final), question)
			return "", a.save(ctx, nil, nil, spoken)
		}
		// The question that comes with its choices is the answer when nothing follows them.
		if slices.ContainsFunc(reply.Calls, func(call engine.Call) bool { return call.Name == "offer_choices" }) {
			question = strings.TrimSpace(reply.Final)
		}
		a.Calls = append(a.Calls, reply.Calls...)
		if text.gap == "" {
			// The rest of that text came with these lookups, and only the text after them is the answer.
			text = written{gap: "\n\n", more: text.more}
		}
		seen := map[string]bool{}
		who := a.Who
		who.Via, who.Did, who.Offer, who.ShowItems, who.Greet, who.Session = "pilot", a.Did, a.Offer, a.Items, a.Greet, a.Chat
		who.Refer = func(ctx context.Context, session uuid.UUID, until int64, text string) error {
			return a.Service.Queries.AddReference(ctx, queries.AddReferenceParams{SessionID: a.Chat, RequestID: a.Asking.Request(), Text: text, Refers: session, Until: until})
		}
		if !who.Shared {
			who.Sent = sentFiles{s: a.Service, person: who.Person}
		}
		// A sub session's result goes where the person asked: not in a comment, nor in a run while they are away.
		if !a.Sub && !who.Shared && !who.Scheduled && a.Audience == "" {
			who.Subs = subSessions{s: a.Service, parent: a.Chat, person: who.Person, origin: a.Origin, reach: who.Reach.Surfaces()}
		}
		sends := who.Subs != nil
		// A collector gathers facts; judging them is for the answer that sent it.
		if !a.Collector {
			who.Advise = advisor{s: a.Service, who: a.Who, session: a.Chat, request: a.Asking.Request()}
		}
		who.Seen = func(project string) { seen[project] = true }
		who.Kind = func(kind string) {
			if a.Kind == "" && a.Asking != nil {
				if err := a.Service.Queries.SetQuestionKind(ctx, queries.SetQuestionKindParams{ID: a.Asking.Number, Kind: kind}); err != nil {
					log.Print("The kind of a question could not be kept")
				}
			}
			a.Kind = kind
		}
		who.Reads = a.Providers.AnswererReads()
		// The newest step is never shortened, so its files have to fit by themselves.
		var shown engine.Showing
		who.Fits = func(size int64) bool { return shown.Fits(size) }
		var results []engine.Result
		var made []prepared
		var ready []engine.Step
		for _, call := range reply.Calls {
			who.Suggest = func(suggestions []engine.Suggestion) { made = append(made, prepared{call.ID, suggestions}) }
			if len(who.Acts) > 0 {
				who.Do = func(ctx context.Context, suggestions []engine.Suggestion) ([]string, string, error) {
					return a.act(ctx, call.ID, suggestions)
				}
			}
			if sends {
				who.Collect = collectors{s: a.Service, parent: a.Chat, person: who.Person, origin: a.Origin, sent: &a.briefs, request: a.Asking.Request(),
					started: func(sessions []uuid.UUID) {
						step := engine.Describe(call, nil)
						for _, session := range sessions {
							step.Subs = append(step.Subs, session.String())
						}
						a.Emit(SessionStep{Step: step, Running: true})
					}}
			}
			var media []engine.Media
			who.Show = func(one engine.Media) { media = append(media, one) }
			quiet := engine.Quiet(call.Name)
			if !quiet {
				a.Emit(SessionStep{Step: engine.Describe(call, nil), Running: true})
			}
			result := engine.Result{Call: call, Failed: true, Text: "The limit for this question is reached. Answer with what you have, and say what you did not read."}
			if a.Collector && !engine.ReadOnly(call.Name) {
				result.Text = "A collector only reads. Gather the facts, and leave changes and conclusions to the main model."
			} else if !full() || a.Research && strings.HasPrefix(call.Name, "suggest_") {
				var known bool
				if result.Text, result.Failed, known = a.Outside.use(ctx, call); !known {
					result.Text, result.Failed = engine.Tools{Queries: a.Service.Queries, DB: a.Service.DB, Sources: a.Sources, Reminders: a.Service.Reminders, Inbox: a.Service.Inbox, Discussions: a.Service.Discussions}.Run(ctx, who, call.Name, call.Input)
				}
				result.Text, result.Media = engine.Clip(result.Text), media
			}
			if !quiet {
				lookups++
			}
			read += len(result.Text) + engine.Weight(result.Media)
			shown = shown.Add(result.Media)
			if ctx.Err() != nil {
				return reply.Text, ctx.Err()
			}
			switch step := engine.Describe(call, &result); {
			case quiet:
			case step.Suggests:
				// Its card can only be used once it is saved.
				ready = append(ready, step)
			default:
				a.Emit(SessionStep{Step: step})
			}
			results = append(results, result)
		}
		projects := make([]string, 0, len(seen))
		for key := range seen {
			projects = append(projects, key)
		}
		// Files go to the model for this answer only. The saved chat says that they were shown.
		found, kept := engine.Results(results)
		// A request and its results are saved together, because the model refuses one without the other.
		if err := a.save(ctx, projects, made, spoken, kept); err != nil {
			return reply.Text, err
		}
		for _, step := range ready {
			a.Emit(SessionStep{Step: step})
		}
		a.History = append(a.History, spoken, found)
		showing = showing.Plus(shown)
		if read >= mayRead || showing.Over() {
			if read, err = a.shorten(ctx); err != nil {
				return "", err
			}
			showing = shown
			readFull = read >= mayRead
		}
		if reply.Usage.Input+reply.Usage.Output >= int64(a.CompactAt) {
			if _, err := a.compact(ctx); err != nil {
				return "", err
			}
		}
	}
}

// lacks names the basics that an answer was started without.
func (a *Answer) lacks() []string {
	var missing []string
	for name, has := range map[string]bool{
		"a model": len(a.Providers.List) > 0, "its request": a.Asking != nil, "a question": len(a.History) > 0,
		"a place to reach": a.Who.Reach.Surface != "", "its sources": a.Sources != nil, "its outside tools": a.Outside != nil,
		"a way to show steps": a.Emit != nil,
	} {
		if !has {
			missing = append(missing, name)
		}
	}
	slices.Sort(missing)
	return missing
}

// shorten replaces the older lookup results in what is sent to the model by a short record, keeping the newest round
// whole, and tells the model so with the session's notes. It returns how much of the lookups is read now.
func (a *Answer) shorten(ctx context.Context) (int, error) {
	history, freed := engine.Shorten(a.History, 2)
	last := len(history) - 1
	if freed == 0 {
		return engine.Size(history[last]), nil
	}
	notes, err := a.Service.Queries.SessionNotes(ctx, a.Chat)
	if err != nil {
		return 0, err
	}
	history[last] = engine.Shortened(history[last], notes)
	a.History = history
	a.Emit(SessionStep{Step: engine.Step{ID: "shorten", Text: "Made room by shortening older lookups"}})
	return engine.Size(history[last]), nil
}

// compact summarises the chat before this question, once in an answer, so that its next rounds fit the model's
// window. The question and the rounds of this answer stay as they are. It says whether there was anything to
// summarise.
func (a *Answer) compact(ctx context.Context) (bool, error) {
	if a.compacted {
		return false, nil
	}
	a.compacted = true
	rows, err := a.Service.Queries.Messages(ctx, queries.MessagesParams{SessionID: a.Chat, Actor: a.Who.Person})
	if err != nil {
		return false, err
	}
	// This answer's messages are the last ones; the question is saved right before them, or is the last message when
	// nothing of the answer is saved yet.
	ours := slices.IndexFunc(rows, func(r queries.MessagesRow) bool { return r.RequestID != nil && *r.RequestID == *a.Asking.Request() })
	if ours < 0 {
		ours = len(rows)
	}
	question := ours - 1
	kept := len(rows) - question
	if question < 1 || rows[question-1].Role == "summary" || kept > len(a.History) {
		return false, nil
	}
	providers, err := a.Service.Providers(ctx, TaskSummary, "")
	if err != nil {
		return false, err
	}
	a.Asking.Track(&providers)
	a.Emit(SessionStep{Step: engine.Step{ID: "compact", Text: "Summarising the chat so far"}, Running: true})
	summary, err := a.Service.summarise(ctx, &providers, a.Asking, a.Chat, rows, rows[question-1].ID)
	if err != nil {
		return false, err
	}
	a.Emit(SessionStep{Step: engine.Step{ID: "compact", Text: "Summarised the chat so far"}})
	notes, err := a.Service.Queries.SessionNotes(ctx, a.Chat)
	if err != nil {
		return false, err
	}
	// The notes stay, whatever the summary kept of them.
	a.History = append(engine.WithNotes(engine.FromSummary(summary), notes), a.History[len(a.History)-kept:]...)
	return true, nil
}

// written is the text of an answer that takes several replies.
type written struct {
	said string
	// gap goes before the next text. It is empty when that goes on in the middle of a sentence.
	gap string
	// more counts how often it went on after the limit of a reply.
	more int
	// tried means that this reply is the second try.
	tried bool
}

func (w *written) add(text, gap string) {
	w.said, w.gap = w.said+w.gap+text, gap
}

// goOn prepares another reply after one that reached its limit. It reports false when there have been enough.
func (a *Answer) goOn(ctx context.Context, reply engine.Reply, text *written) (bool, error) {
	if reply.Content == nil {
		// Nothing of it can be used. A second try often thinks less.
		first := !text.tried
		text.tried = true
		return first, nil
	}
	if text.more == goesOn {
		return false, nil
	}
	spoken, next := engine.Message{Role: "assistant", Content: reply.Content}, engine.GoOn()
	if err := a.save(ctx, nil, nil, spoken, next); err != nil {
		return false, err
	}
	a.History = append(a.History, spoken, next)
	text.add(reply.Final, "")
	text.more, text.tried = text.more+1, false
	return true, nil
}

// logEarly says why a reply ended before it was finished, without any of its text. Pressing Stop is no reason to log.
func (a *Answer) logEarly(ctx context.Context, reply engine.Reply, err error) {
	if errors.Is(ctx.Err(), context.Canceled) {
		return
	}
	mode := "normal"
	if a.Research {
		mode = "research"
	}
	log.Printf("Pilot's reply ended early (%s, %s): stop reason %q, %s %s, %d input and %d output tokens",
		mode, engine.Reason(err), reply.Stop, reply.Usage.Provider, reply.Model, reply.Usage.Input, reply.Usage.Output)
}

type prepared struct {
	call        string
	suggestions []engine.Suggestion
}

func (a *Answer) save(ctx context.Context, projects []string, made []prepared, messages ...engine.Message) error {
	// Finished work is kept even when the person stops at this moment.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return a.Service.Tx(ctx, func(tx pgx.Tx) error {
		q := a.Service.Queries.WithTx(tx)
		if len(projects) > 0 {
			if err := q.AddSessionProjects(ctx, queries.AddSessionProjectsParams{SessionID: a.Chat, Keys: projects}); err != nil {
				return err
			}
		}
		for _, message := range messages {
			row := queries.AddMessageParams{SessionID: a.Chat, Role: message.Role, Content: message.Content, Audience: a.Audience}
			if message.Role == "assistant" {
				row.RequestID, row.Text = a.Asking.Request(), engine.TextOf(message)
			}
			if err := q.AddMessage(ctx, row); err != nil {
				return err
			}
		}
		for _, p := range made {
			ids := make([]uuid.UUID, len(p.suggestions))
			for i := range ids {
				ids[i] = uuid.New()
			}
			for i, suggestion := range p.suggestions {
				input, err := json.Marshal(suggestion.Fields)
				if err != nil {
					return err
				}
				needs := []uuid.UUID{}
				for _, n := range suggestion.Needs {
					needs = append(needs, ids[n])
				}
				if err := q.AddAction(ctx, queries.AddActionParams{ID: ids[i], SessionID: a.Chat, RequestID: a.Asking.Request(), CallID: p.call, Position: int32(i), ItemID: suggestion.Item,
					Kind: suggestion.Kind(), Input: input, Needs: needs, NeedsApproval: true, Reason: suggestion.Reason, Key: suggestion.Project}); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// SessionHistory returns the conversation to send, and who spoke last. It starts at the latest summary, which stands for
// the messages before it. A retry leaves out the answer that ended early,
// whose first message is drop. To go on with a cut-off answer, only a last part without any text is left out. With
// listing, the files of its messages are listed again for the model that answers now.
func (s Service) SessionHistory(ctx context.Context, chat, person uuid.UUID, retry, goOn bool, listing *fileListing) (history []engine.Message, last string, drop int64, err error) {
	rows, err := s.Queries.Messages(ctx, queries.MessagesParams{SessionID: chat, Actor: person})
	if err != nil {
		return nil, "", 0, err
	}
	if n := len(rows) - 1; goOn {
		if n < 0 || rows[n].Ending != "cut_off" {
			return nil, "", 0, Refusal{409, "There is nothing to continue."}
		}
		if string(rows[n].Content) == "[]" {
			rows, drop = rows[:n], rows[n].ID
		}
	} else if retry && n >= 0 && rows[n].Ending != "" {
		if rows[n].Ending == "cut_off" {
			n = firstPart(rows)
		}
		rows, drop = rows[:n], rows[n].ID
	}
	if listing != nil {
		if err := listing.listAgain(rows); err != nil {
			return nil, "", 0, err
		}
	}
	history, last = historyOf(rows)
	if slices.ContainsFunc(rows, func(row queries.MessagesRow) bool { return row.Role == "summary" }) {
		// The notes stay, whatever the summary kept of them.
		notes, err := s.Queries.SessionNotes(ctx, chat)
		if err != nil {
			return nil, "", 0, err
		}
		history = engine.WithNotes(history, notes)
	}
	return history, last, drop, nil
}

// NotesAnswer is the answer of a session that ended without one: the notes it kept on the way.
func NotesAnswer(notes []string) string {
	return "No answer was written. The notes kept on the way:\n\n" + engine.NoteList(notes)
}

// historyOf is what a model reads of these messages: from the latest summary on, which stands for those before it.
func historyOf(rows []queries.MessagesRow) (history []engine.Message, last string) {
	for _, row := range rows {
		// A message that waits for an answer, or is held, is not read until an answer takes it.
		if row.State != "" {
			continue
		}
		if row.Role == "summary" {
			history, last = engine.FromSummary(row.Content), "assistant"
			continue
		}
		// What an answer read of another session is in its lookup's result already.
		// A sub session's result is read like a message of the person.
		if row.Role == "reference" {
			if string(row.Content) != "[]" {
				history = append(history, engine.Message{Role: "user", Content: row.Content})
			}
			continue
		}
		last = row.Role
		// An answer that was stopped before its first word has nothing to send.
		if string(row.Content) != "[]" {
			history = append(history, engine.Message{Role: row.Role, Content: row.Content})
		}
	}
	return history, last
}

// firstPart finds where the last answer began when it went on after the limit of a reply.
func firstPart(rows []queries.MessagesRow) int {
	n := len(rows) - 1
	for n >= 2 && rows[n-2].Role == "assistant" && engine.AsksToGoOn(engine.Message{Role: rows[n-1].Role, Content: rows[n-1].Content}) {
		n -= 2
	}
	return n
}

func SessionTitle(question string) string {
	title := []rune(strings.Join(strings.Fields(question), " "))
	if len(title) > 80 {
		return strings.TrimSpace(string(title[:79])) + "…"
	}
	return string(title)
}

// RenewAnswerLease says that an answer is still being written, and calls stop when the person ended it. The returned function
// ends that.
func (s Service) RenewAnswerLease(ctx context.Context, session uuid.UUID, usage int64, stop func()) func() {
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
			count, err := s.Queries.RenewAnswerLease(look, queries.RenewAnswerLeaseParams{ID: session, Usage: usage})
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
		if err := s.Queries.EndWorking(end, queries.EndWorkingParams{ID: session, Usage: usage}); err != nil {
			log.Printf("An answer could not be ended: %v", err)
		}
	}
}

// answerTime is how long an answer may take: the team's minutes for an answer, or for a sub session, and at least the
// time of research mode for one in research mode.
func (s Service) answerTime(ctx context.Context, sub, research bool) time.Duration {
	budgets, err := s.Queries.AnswerBudgets(ctx)
	if err != nil {
		log.Printf("Pilot's time limits could not be read: %v", err)
		budgets.AnswerMinutes, budgets.SubSessionMinutes = int32(AnswerTimeout/time.Minute), int32(AnswerTimeout/time.Minute)
	}
	longest := time.Duration(budgets.AnswerMinutes) * time.Minute
	if sub {
		longest = time.Duration(budgets.SubSessionMinutes) * time.Minute
	}
	if research {
		longest = max(longest, ResearchTimeout)
	}
	return longest
}
