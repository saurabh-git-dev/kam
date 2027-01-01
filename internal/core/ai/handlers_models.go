package ai

import (
	"context"
	"mime"
	"slices"
	"strconv"
	"strings"

	"kam/internal/core/ai/queries"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const noPrice = "Set the input and output price first."

// kind is the provider in the address, which kam must have.
func kind(c *gin.Context) (string, bool) {
	kind := c.Param("kind")
	if ProviderName(kind) == "" {
		base.Problem(c, base.NotFound, "")
		return "", false
	}
	return kind, true
}

func (s Handlers) ListModels(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	rows, err := s.Queries.AIModels(c.Request.Context(), kind)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]Model, len(rows))
	for i, row := range rows {
		list[i] = modelOf(row)
	}
	base.List(c, list, "")
}

func notMediaType(name string) bool {
	parsed, _, err := mime.ParseMediaType(name)
	return err != nil || parsed != name || !strings.Contains(name, "/")
}

// input reads a model and refuses one that could not be saved, naming each wrong field.
func (s Handlers) input(c *gin.Context, adding bool) (in ModelInput, ok bool) {
	problems, ok := base.Read(c, &in, 16384)
	if !ok {
		return in, false
	}
	in.Model, in.Name = strings.TrimSpace(in.Model), strings.TrimSpace(in.Name)
	if adding && (in.Model == "" || strings.ContainsFunc(in.Model, func(r rune) bool { return r <= 32 || r > 126 })) {
		problems = append(problems, base.FieldError{Pointer: "#/model", Detail: "Use the name the provider knows the model by, without spaces."})
	}
	if in.CompactAt != nil && in.ContextWindow != nil && *in.CompactAt > *in.ContextWindow {
		problems = append(problems, base.FieldError{Pointer: "#/compactAt", Detail: "A chat cannot hold more than the model's context window."})
	}
	if in.Enabled && !Priced(in.info()) {
		problems = append(problems, base.FieldError{Pointer: "#/enabled", Detail: noPrice})
	}
	for i, tier := range in.PriceTiers {
		if tier.MinPromptTokens < 1 || tier.Input < 0 || tier.Output < 0 {
			problems = append(problems, base.FieldError{Pointer: "#/priceTiers/" + strconv.Itoa(i), Detail: "A price step needs a number of tokens above zero and prices that are not below zero."})
		}
	}
	for i, one := range in.Reads {
		if len(one.Types) == 0 || len(one.Types) > 20 || slices.ContainsFunc(one.Types, notMediaType) || one.MaxSize < 0 || one.MaxPages < 0 {
			problems = append(problems, base.FieldError{Pointer: "#/reads/" + strconv.Itoa(i), Detail: "Give media types such as image/png, and limits that are not below zero."})
		}
	}
	seen := map[string]bool{}
	for i, tool := range in.BuiltinTools {
		if seen[tool.Name] {
			problems = append(problems, base.FieldError{Pointer: "#/builtinTools/" + strconv.Itoa(i), Detail: "Each tool is listed once."})
		}
		seen[tool.Name] = true
	}
	return in, !base.Refuse(c, problems...)
}

func (s Handlers) AddModel(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	in, ok := s.input(c, true)
	if !ok {
		return
	}
	var id uuid.UUID
	if !s.SettingsChange(c, "Added an AI model", func(ctx context.Context, tx pgx.Tx) (string, error) {
		var err error
		id, err = Add(ctx, s.Queries.WithTx(tx), kind, in.info(), in.Enabled)
		return ProviderName(kind) + ": " + in.Model, err
	}) {
		return
	}
	if id == uuid.Nil {
		base.Problem(c, base.Conflict, ProviderName(kind)+" has this model already.")
		return
	}
	base.Created(c, "/api/v1/integrations/ai/registry/"+kind+"/models/"+id.String(), AddModelAnswer{ID: id})
}

func (s Handlers) ChangeModel(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	id, ok := base.SettingsID(c, "model")
	if !ok {
		return
	}
	in, ok := s.input(c, false)
	if !ok {
		return
	}
	if s.SettingsChange(c, "Changed an AI model", func(ctx context.Context, tx pgx.Tx) (string, error) {
		model, err := Change(ctx, s.Queries.WithTx(tx), kind, id, in.info(), in.Enabled)
		return ProviderName(kind) + ": " + model, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) RemoveModel(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	id, ok := base.SettingsID(c, "model")
	if !ok {
		return
	}
	if s.SettingsChange(c, "Removed an AI model", func(ctx context.Context, tx pgx.Tx) (string, error) {
		model, err := s.Queries.WithTx(tx).RemoveAIModel(ctx, queries.RemoveAIModelParams{ID: id, Provider: kind})
		return ProviderName(kind) + ": " + model, err
	}) {
		c.Status(204)
	}
}

func (s Handlers) LoadDefaultModels(c *gin.Context) {
	kind, ok := kind(c)
	if !ok {
		return
	}
	added := 0
	if s.SettingsChange(c, "Loaded the default AI models", func(ctx context.Context, tx pgx.Tx) (string, error) {
		var err error
		added, err = LoadDefaults(ctx, s.Queries.WithTx(tx), kind)
		return ProviderName(kind), err
	}) {
		c.JSON(200, LoadDefaultsAnswer{Added: added})
	}
}
