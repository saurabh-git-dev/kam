package ai

import (
	"context"
	"encoding/json"
	"log"
	"time"

	aipoint "kam/internal/contracts/points/ai"
	"kam/internal/core/ai/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// Available is a model that can answer now, with what a caller needs to choose it. A limit or an ability that is nil
// is not known.
type Available struct {
	ID              uuid.UUID               `json:"id"`
	Provider        string                  `json:"provider" enum:"@ai"`
	Model           string                  `json:"model" doc:"The name the provider knows it by."`
	Name            string                  `json:"name"`
	ContextWindow   *int32                  `json:"contextWindow" nullable:"true"`
	MaxInputTokens  *int32                  `json:"maxInputTokens" nullable:"true"`
	MaxOutputTokens *int32                  `json:"maxOutputTokens" nullable:"true"`
	CompactAt       int32                   `json:"compactAt" doc:"Tokens a chat on it may hold before it is summarised. 0 when neither it nor the window is known."`
	EffortLevels    []string                `json:"effortLevels" nullable:"true" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Null when not known, empty when the model has none."`
	Tools           *bool                   `json:"tools" nullable:"true"`
	Reads           []aipoint.ReadableFiles `json:"reads" nullable:"true" doc:"The files it can be shown. Null when not known: it is then shown text only."`
	// Web lists the web tools the provider runs for it, such as web_search. Empty when it has none or they are not known.
	Web []string `json:"web" enum:"web_search,web_fetch"`
}

// compactShare and compactMost say where a chat is summarised on a model that has no value of its own: at this share
// of its window, and no later than this many tokens, since every question reads the whole chat again.
const (
	compactShare = 0.6
	compactMost  = 200_000
)

// CompactAt is how many tokens a chat on a model may hold before it is summarised: what the model says, held to its
// window, or the default for its window. 0 when nothing is known.
func CompactAt(set, window *int32) int32 {
	known := window != nil && *window > 0
	switch {
	case set != nil && *set > 0 && known:
		return min(*set, *window)
	case set != nil && *set > 0:
		return *set
	case known:
		return min(int32(compactShare*float64(*window)), compactMost)
	}
	return 0
}

// AvailableModels lists the models that are turned on and that an account which is on may use, of the providers this
// kam has. It is what other areas choose from.
func AvailableModels(ctx context.Context, db queries.DBTX) ([]Available, error) {
	rows, err := queries.New(db).AvailableAIModels(ctx)
	if err != nil {
		return nil, err
	}
	list := []Available{}
	for _, row := range rows {
		if _, ok := aipoint.Lookup(row.Provider); !ok {
			continue
		}
		one := Available{ID: row.ID, Provider: row.Provider, Model: row.Model, Name: row.Name, ContextWindow: row.ContextWindow,
			CompactAt: CompactAt(row.CompactAt, row.ContextWindow), MaxInputTokens: row.MaxInputTokens, MaxOutputTokens: row.MaxOutputTokens, Tools: row.Tools, Reads: readableFiles(row.Reads), Web: []string{}}
		for _, tool := range readBuiltins(row.BuiltinTools) {
			if tool.Name == aipoint.WebSearch || tool.Name == aipoint.WebFetch {
				one.Web = append(one.Web, tool.Name)
			}
		}
		if row.EffortLevels != nil {
			one.EffortLevels = []string{}
			_ = json.Unmarshal(row.EffortLevels, &one.EffortLevels)
		}
		list = append(list, one)
	}
	return list, nil
}

// Seat is an account that may run a model, with its key opened.
type Seat struct {
	Account             uuid.UUID
	Name, Provider, Key string
	// Failed is whether it could not answer last time.
	Failed bool
}

// Seats are the accounts to ask a model through, in the order to try them. An account whose saved key no longer
// opens is marked and left out.
func (s Service) Seats(ctx context.Context, model uuid.UUID) ([]Seat, error) {
	rows, err := s.Queries.AIAccountsFor(ctx, model)
	if err != nil {
		return nil, err
	}
	var seats []Seat
	for _, row := range rows {
		key, err := s.IntegrationCipher.Open(nil, nil, row.SealedKey, KeyScope(row.Provider))
		if err != nil {
			log.Printf("The saved key of an AI account of %s could not be opened", row.Provider)
			s.SaveIntegrationError(ctx, row.Provider, "Opening the saved API key", err)
			if row.Failure != "key" {
				s.Report(ctx, row.ID, "key")
			}
			continue
		}
		seats = append(seats, Seat{Account: row.ID, Name: row.Name, Provider: row.Provider, Key: string(key), Failed: row.Failure != ""})
	}
	return seats, nil
}

// Report saves why an account could not answer, or with nothing that it answers again. It goes on when the request
// was cancelled.
func (s Service) Report(ctx context.Context, account uuid.UUID, failure string) {
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := s.Queries.ReportAIAccount(save, queries.ReportAIAccountParams{ID: account, Failure: failure}); err != nil {
		log.Print("The state of an AI account could not be saved")
	}
}

// DB is the database or a transaction of the caller.
type DB = queries.DBTX

// Called is one call to a provider: through which account, which model, how hard it thought and what it used.
type Called struct {
	Account  uuid.UUID
	Provider string
	// Model is the model in the registry. Answered is the name the provider gave, or the one that was asked.
	Model    uuid.UUID
	Answered string
	Effort   string
	// Status is done, failed or stopped. Failure says why one failed, such as balance, and Detail what the provider
	// said of it.
	Status, Failure, Detail string
	// Reported is false when the provider said nothing of the tokens.
	Reported bool
	Usage    aipoint.Usage
	Duration time.Duration
}

// Record writes a call down, with what it cost by the model's prices of now, and returns its number. The database
// may be the caller's transaction, so that what asked can name the call with it.
func (s Service) Record(ctx context.Context, db DB, called Called) (int64, error) {
	row := queries.RecordAIUsageParams{Provider: called.Provider, Model: called.Answered, AiAccountID: support.Maybe(called.Account),
		Effort: called.Effort, Status: called.Status, Failure: called.Failure, FailureDetail: called.Detail, DurationMs: called.Duration.Milliseconds()}
	if called.Reported {
		used := called.Usage
		row.InputTokens, row.OutputTokens, row.CacheReadTokens, row.CacheWriteTokens = &used.Input, &used.Output, &used.CacheRead, &used.CacheWrite
		if len(used.Calls) > 0 {
			row.ToolCalls, _ = json.Marshal(used.Calls)
		}
		// A model that was removed meanwhile has no prices, and the cost of its call stays unknown.
		if prices, err := queries.New(db).AIModelPrices(ctx, called.Model); err == nil {
			if r := rates(prices, used); r != nil {
				tools := toolCost(prices.BuiltinTools, used.Calls)
				cost := r.Cost(used) + tools
				row.InputPrice, row.OutputPrice, row.CacheReadPrice, row.CacheWritePrice, row.Cost = &r.Input, &r.Output, &r.CacheRead, &r.CacheWrite, &cost
				if len(used.Calls) > 0 {
					row.ToolCost = &tools
				}
			}
		}
	}
	return queries.New(db).RecordAIUsage(ctx, row)
}

// SpentThisMonth is what every call cost this month, in dollars.
func SpentThisMonth(ctx context.Context, db DB) (float64, error) {
	return queries.New(db).AISpentThisMonth(ctx)
}
