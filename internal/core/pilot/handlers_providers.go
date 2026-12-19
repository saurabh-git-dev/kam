package pilot

import (
	"context"
	"slices"
	"strings"
	"time"

	"kam/internal/core/base"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) ListAIProviders(c *gin.Context) {
	rows, err := s.Queries.AIProviders(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	list := make([]AIProvider, len(rows))
	for i, row := range rows {
		list[i] = AIProvider{Kind: row.Kind, KeyHint: row.KeyHint, Model: row.Model, Enabled: row.Enabled, Failure: row.Failure, FailedAt: row.FailedAt}
		if fixed := assistant.FixedModel(row.Kind); fixed != "" {
			list[i].Model = fixed
		}
	}
	base.List(c, list, "")
}

// ProviderInput is an AI provider's key and model, as an admin types them. Without a key the saved one stays.
type ProviderInput struct {
	Key     string `json:"key,omitempty" check:"max=400" doc:"20 to 300 characters without spaces, once outer spaces are left out."`
	Model   string `json:"model,omitempty" check:"max=200"`
	Enabled bool   `json:"enabled,omitempty"`
}

// provider reads what was typed. Without a new key it uses the saved one.
func (s Handlers) provider(c *gin.Context) (in ProviderInput, one assistant.Provider, ok bool) {
	one.Kind = c.Param("kind")
	if ProviderName(one.Kind) == "" {
		base.Problem(c, base.NotFound, "")
		return in, one, false
	}
	problems, ok := base.Read(c, &in, 4096)
	if !ok {
		return in, one, false
	}
	in.Key, in.Model = strings.TrimSpace(in.Key), strings.TrimSpace(in.Model)
	if in.Key != "" && !claudeKey.MatchString(in.Key) {
		problems = append(problems, base.FieldError{Pointer: "#/key", Detail: "Paste the key as it is, without spaces."})
	}
	if len(in.Model) > 200 || strings.ContainsFunc(in.Model, func(r rune) bool { return r <= 32 || r > 126 }) {
		problems = append(problems, base.FieldError{Pointer: "#/model", Detail: "Use the name of the model, such as it is in the list."})
	}
	if base.Refuse(c, problems...) {
		return in, one, false
	}
	if one.Key = in.Key; one.Key == "" {
		rows, err := s.Queries.AIProviders(c.Request.Context())
		if err != nil {
			base.ItemError(c, err)
			return in, one, false
		}
		i := slices.IndexFunc(rows, func(row queries.AiProvider) bool { return row.Kind == one.Kind })
		if i < 0 {
			aiError(c, Refusal{Status: 409, Message: "Add an API key first."})
			return in, one, false
		}
		key, err := s.IntegrationCipher.Open(nil, nil, rows[i].SealedKey, KeyScope(one.Kind))
		if err != nil {
			base.ItemError(c, err)
			return in, one, false
		}
		one.Key = string(key)
		if in.Model == "" {
			in.Model = rows[i].Model
		}
	}
	// A provider with one model has nothing to choose.
	if assistant.FixedModel(one.Kind) != "" {
		in.Model = ""
	}
	one.Model = in.Model
	return in, one, true
}

func (s Handlers) SaveAIProvider(c *gin.Context) {
	in, one, ok := s.provider(c)
	if !ok {
		return
	}
	if assistant.FixedModel(one.Kind) == "" && one.Model == "" {
		// The saved model counts too, so this is checked after the database.
		detail := "Choose a model."
		base.Fields(c, detail, base.FieldError{Pointer: "#/model", Detail: detail})
		return
	}
	// Turning it off has to work without the provider.
	if in.Enabled || in.Key != "" {
		if err := s.Service.CheckProvider(c.Request.Context(), one); err != nil {
			aiError(c, err)
			return
		}
	}
	if s.SettingsChange(c, "Changed an AI provider", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return ProviderName(one.Kind), q.SaveAIProvider(ctx, queries.SaveAIProviderParams{Kind: one.Kind, SealedKey: s.IntegrationCipher.Seal(nil, nil, []byte(one.Key), KeyScope(one.Kind)),
			KeyHint: one.Key[len(one.Key)-4:], Model: one.Model, Enabled: in.Enabled})
	}) {
		c.Status(204)
	}
}

func (s Handlers) AIProviderModels(c *gin.Context) {
	_, one, ok := s.provider(c)
	if !ok {
		return
	}
	if assistant.FixedModel(one.Kind) != "" {
		base.Problem(c, base.NotFound, "")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 12*time.Second)
	defer cancel()
	list, err := assistant.Providers{HTTP: s.ClaudeHTTP}.Models(ctx, one)
	if err != nil {
		aiError(c, ProviderError(one.Kind, err))
		return
	}
	base.List(c, list, "")
}

func (s Handlers) CheckAIProvider(c *gin.Context) {
	_, one, ok := s.provider(c)
	if !ok {
		return
	}
	if err := s.Service.CheckProvider(c.Request.Context(), one); err != nil {
		aiError(c, err)
		return
	}
	if err := s.Queries.ReportAIProvider(c.Request.Context(), queries.ReportAIProviderParams{Kind: one.Kind}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) RemoveAIProvider(c *gin.Context) {
	if s.SettingsChange(c, "Removed an AI provider", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		count, err := q.RemoveAIProvider(ctx, c.Param("kind"))
		if err == nil && count == 0 {
			err = pgx.ErrNoRows
		}
		return ProviderName(c.Param("kind")), err
	}) {
		c.Status(204)
	}
}

func (s Handlers) OrderAIProviders(c *gin.Context) {
	var in OrderAIProvidersInput
	if !base.Bind(c, &in) {
		return
	}
	if s.SettingsChange(c, "Changed the order of AI providers", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return strings.Join(in.Kinds, ", "), q.OrderAIProviders(ctx, in.Kinds)
	}) {
		c.Status(204)
	}
}

// OrderAIProvidersInput is the providers by kind, the first tried first.
type OrderAIProvidersInput struct {
	Kinds []string `json:"kinds,omitempty" check:"max=100"`
}

// AIProvider is a provider whose key is saved. Failure says why its last request failed.
type AIProvider struct {
	Kind     string             `json:"kind" enum:"@inference"`
	KeyHint  string             `json:"keyHint"`
	Model    string             `json:"model"`
	Enabled  bool               `json:"enabled"`
	Failure  string             `json:"failure" enum:",key,balance,busy,model,down"`
	FailedAt pgtype.Timestamptz `json:"failedAt"`
}
