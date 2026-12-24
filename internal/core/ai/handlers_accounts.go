package ai

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"

	"kam/internal/core/ai/queries"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var keyShape = regexp.MustCompile(`^[\x21-\x7e]{20,300}$`)

func refuse(c *gin.Context, err error) {
	var refusal Refusal
	switch {
	case errors.As(err, &refusal) && refusal.Status == 404:
		base.Problem(c, base.NotFound, "")
	case errors.As(err, &refusal):
		base.Status(c, refusal.Status, refusal.Message)
	default:
		base.SettingsError(c, err)
	}
}

func (s Handlers) ListAccounts(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	rows, err := s.Queries.AIAccounts(c.Request.Context(), kind)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]Account, len(rows))
	for i, row := range rows {
		list[i] = Account{ID: row.ID, Provider: row.Provider, Name: row.Name, KeyHint: row.KeyHint, AllModels: row.AllModels, Models: row.Models,
			Enabled: row.Enabled, Failure: row.Failure, FailedAt: row.FailedAt}
	}
	base.List(c, list, "")
}

// account reads an account and refuses what could not be saved. A new one needs its key.
func (s Handlers) account(c *gin.Context, adding bool) (in AccountInput, ok bool) {
	problems, ok := base.Read(c, &in, 32768)
	if !ok {
		return in, false
	}
	in.Name, in.Key = strings.Join(strings.Fields(in.Name), " "), strings.TrimSpace(in.Key)
	if in.Name == "" || len([]rune(in.Name)) > 40 {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give the account a name of up to 40 characters."})
	}
	if (adding || in.Key != "") && !keyShape.MatchString(in.Key) {
		problems = append(problems, base.FieldError{Pointer: "#/key", Detail: "Paste the key as it is, without spaces."})
	}
	slices.SortFunc(in.Models, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	in.Models = slices.Compact(in.Models)
	return in, !base.Refuse(c, problems...)
}

func (s Handlers) AddAccount(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	in, ok := s.account(c, true)
	if !ok {
		return
	}
	if err := s.Service.CheckKey(c.Request.Context(), kind, in.Key); err != nil {
		refuse(c, err)
		return
	}
	var id uuid.UUID
	if s.SettingsChange(c, "Added an AI account", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		var err error
		id, err = q.AddAIAccount(ctx, queries.AddAIAccountParams{Provider: kind, Name: in.Name, SealedKey: s.Service.seal(kind, in.Key),
			KeyHint: in.Key[len(in.Key)-4:], AllModels: in.AllModels, Enabled: in.Enabled})
		if err == nil {
			err = setModels(ctx, q, id, in.Models)
		}
		return ProviderName(kind) + ": " + in.Name, err
	}) {
		base.Created(c, "/api/v1/integrations/ai/accounts/"+kind+"/"+id.String(), AddAccountAnswer{ID: id})
	}
}

func (s Handlers) ChangeAccount(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	id, ok := base.SettingsID(c, "account")
	if !ok {
		return
	}
	in, ok := s.account(c, false)
	if !ok {
		return
	}
	row := queries.ChangeAIAccountParams{ID: id, Provider: kind, Name: in.Name, AllModels: in.AllModels, Enabled: in.Enabled}
	if in.Key != "" {
		if err := s.Service.CheckKey(c.Request.Context(), kind, in.Key); err != nil {
			refuse(c, err)
			return
		}
		hint := in.Key[len(in.Key)-4:]
		row.SealedKey, row.KeyHint = s.Service.seal(kind, in.Key), &hint
	}
	if s.SettingsChange(c, "Changed an AI account", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		name, err := q.ChangeAIAccount(ctx, row)
		if err == nil {
			err = setModels(ctx, q, id, in.Models)
		}
		return ProviderName(kind) + ": " + name, err
	}) {
		c.Status(204)
	}
}

// CheckAccount asks the provider whether it still takes the saved key, and clears or sets the account's failure.
func (s Handlers) CheckAccount(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	id, ok := base.SettingsID(c, "account")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	key, err := s.Service.Key(ctx, s.Queries, kind, id)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	failure := ""
	check := s.Service.CheckKey(ctx, kind, key)
	if refusal, ok := errors.AsType[Refusal](check); ok && refusal.Status == 422 {
		failure = "key"
	}
	if check == nil || failure != "" {
		if err := s.Queries.ReportAIAccount(ctx, queries.ReportAIAccountParams{ID: id, Failure: failure}); err != nil {
			base.SettingsError(c, err)
			return
		}
	}
	if check != nil {
		refuse(c, check)
		return
	}
	c.Status(204)
}

func (s Handlers) RemoveAccount(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	id, ok := base.SettingsID(c, "account")
	if !ok {
		return
	}
	if s.SettingsChange(c, "Removed an AI account", func(ctx context.Context, tx pgx.Tx) (string, error) {
		name, err := s.Queries.WithTx(tx).RemoveAIAccount(ctx, queries.RemoveAIAccountParams{ID: id, Provider: kind})
		return ProviderName(kind) + ": " + name, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) OrderAccounts(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	var in OrderAccountsInput
	if !base.Bind(c, &in) {
		return
	}
	if s.SettingsChange(c, "Changed the order of AI accounts", func(ctx context.Context, tx pgx.Tx) (string, error) {
		return ProviderName(kind), s.Queries.WithTx(tx).OrderAIAccounts(ctx, queries.OrderAIAccountsParams{Provider: kind, Ids: in.Accounts})
	}) {
		c.Status(204)
	}
}
