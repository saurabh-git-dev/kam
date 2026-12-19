package webhooks

import (
	"context"
	"net/url"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/webhooks/queries"
	"kam/internal/platform/outside"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"kam/internal/platform/product"
)

func (s Handlers) ListWebhooks(c *gin.Context) {
	rows, err := s.Queries.Webhooks(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]Webhook, len(rows))
	for i, one := range rows {
		list[i] = webhookOf(one)
	}
	base.List(c, list, "")
}

// GetWebhook is one webhook, as the list shows it. A new webhook's 201 points here.
func (s Handlers) GetWebhook(c *gin.Context) {
	rows, err := s.Queries.Webhooks(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	for _, one := range rows {
		if one.ID.String() == c.Param("webhook") {
			c.JSON(200, webhookOf(one))
			return
		}
	}
	base.Problem(c, base.NotFound, "")
}

// webhookOf is a webhook as the API shows it. The address itself often works as a key, so others only see the machine.
func webhookOf(one queries.WebhooksRow) Webhook {
	address := one.Url
	if u, err := url.Parse(one.Url); err == nil && !one.Mine {
		address = u.Host
	}
	return Webhook{ID: one.ID, Name: one.Name, URL: address, Events: nonNil(one.Events), Texts: one.Texts, Enabled: one.Enabled, AllProjects: one.AllProjects,
		Projects: nonNil(one.ProjectKeys), Stopped: one.Stopped, FailingSince: one.FailingSince, Mine: one.Mine, Owner: one.OwnerName, OwnerActive: one.OwnerActive}
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// readWebhook reads a new webhook (adding) or new settings for one, and answers every wrong field at once. A new one
// also needs an address, which cannot change later.
func readWebhook(c *gin.Context, adding bool) (in WebhookInput, address string, ok bool) {
	var change WebhookChange
	problems, ok := base.Read(c, &change, 64<<10)
	if !ok {
		return in, "", false
	}
	in = change.input()
	in.Name = strings.Join(strings.Fields(in.Name), " ")
	if in.Name == "" || len([]rune(in.Name)) > 40 {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give it a name of up to 40 characters."})
	}
	if len(in.Events) == 0 {
		problems = append(problems, base.FieldError{Pointer: "#/events", Detail: "Choose at least one event."})
	}
	if !in.AllProjects && len(in.Projects) == 0 {
		problems = append(problems, base.FieldError{Pointer: "#/projects", Detail: "Choose at least one project."})
	}
	if adding {
		var err error
		if address, err = outside.Address(in.URL); err != nil {
			problems = append(problems, base.FieldError{Pointer: "#/url", Detail: "Use a full address, such as https://n8n.example.com/webhook/" + product.Name + "."})
		}
	}
	return in, address, !base.Refuse(c, problems...)
}

func (s Handlers) AddWebhook(c *gin.Context) {
	in, address, ok := readWebhook(c, true)
	if !ok {
		return
	}
	id := uuid.New()
	secret, sealed := s.Service.NewWebhookSecret(id)
	if s.SettingsChange(c, "Added a webhook", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if err := q.AddWebhook(ctx, queries.AddWebhookParams{ID: id, Owner: base.Me(c).ID, Name: in.Name, Url: address, SealedSecret: sealed,
			Events: in.Events, Texts: in.Texts, AllProjects: in.AllProjects}); err != nil {
			return "", err
		}
		return in.Name, SaveWebhookProjects(ctx, q, id, in)
	}) {
		base.Created(c, "/api/v1/webhooks/"+id.String(), WebhookSecret{ID: id, Secret: secret})
	}
}

func (s Handlers) ChangeWebhook(c *gin.Context) {
	id, ok := base.SettingsID(c, "webhook")
	if !ok {
		return
	}
	in, _, ok := readWebhook(c, false)
	if !ok {
		return
	}
	if s.SettingsChange(c, "Changed a webhook", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		count, err := q.ChangeWebhook(ctx, queries.ChangeWebhookParams{ID: id, Owner: base.Me(c).ID, Name: in.Name, Events: in.Events,
			Texts: in.Texts, AllProjects: in.AllProjects, Enabled: in.Enabled})
		if err != nil {
			return "", err
		}
		if count == 0 {
			return "", pgx.ErrNoRows
		}
		return in.Name, SaveWebhookProjects(ctx, q, id, in)
	}) {
		c.Status(204)
	}
}

// Anyone who manages integrations can turn a webhook off or remove it, whoever added it.
func (s Handlers) StopWebhook(c *gin.Context) {
	if id, ok := base.SettingsID(c, "webhook"); ok && s.SettingsChange(c, "Turned off a webhook", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return q.StopWebhook(ctx, id)
	}) {
		c.Status(204)
	}
}

func (s Handlers) RemoveWebhook(c *gin.Context) {
	if id, ok := base.SettingsID(c, "webhook"); ok && s.SettingsChange(c, "Removed a webhook", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return q.RemoveWebhook(ctx, id)
	}) {
		c.Status(204)
	}
}

func (s Handlers) RenewWebhookSecret(c *gin.Context) {
	id, ok := base.SettingsID(c, "webhook")
	if !ok {
		return
	}
	secret, sealed := s.Service.NewWebhookSecret(id)
	if s.SettingsChange(c, "Made a new secret for a webhook", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return q.SetWebhookSecret(ctx, queries.SetWebhookSecretParams{ID: id, Owner: base.Me(c).ID, SealedSecret: sealed})
	}) {
		c.JSON(200, WebhookSecret{ID: id, Secret: secret})
	}
}

func (s Handlers) TestWebhook(c *gin.Context) {
	id, ok := base.SettingsID(c, "webhook")
	if !ok {
		return
	}
	found(c, func() (int64, error) {
		return s.Queries.TestWebhook(c.Request.Context(), queries.TestWebhookParams{ID: id, Owner: base.Me(c).ID})
	})
}

func (s Handlers) RepeatWebhookDelivery(c *gin.Context) {
	id, ok := base.SettingsID(c, "webhook")
	if !ok {
		return
	}
	delivery, ok := base.SettingsID(c, "delivery")
	if !ok {
		return
	}
	found(c, func() (int64, error) {
		return s.Queries.RepeatWebhookDelivery(c.Request.Context(), queries.RepeatWebhookDeliveryParams{Delivery: delivery, ID: id, Owner: base.Me(c).ID})
	})
}

func found(c *gin.Context, work func() (int64, error)) {
	count, err := work()
	if err == nil && count == 0 {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) WebhookDeliveries(c *gin.Context) {
	id, ok := base.SettingsID(c, "webhook")
	if !ok {
		return
	}
	createdBefore, after, ok := base.TimeCursor(c)
	if !ok {
		return
	}
	rows, err := s.Queries.WebhookDeliveries(c.Request.Context(), queries.WebhookDeliveriesParams{ID: id, Owner: base.Me(c).ID, CreatedBefore: createdBefore, AfterID: after})
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	next := ""
	if len(rows) == 20 {
		next = base.NextTime(true, rows[len(rows)-1].CreatedAt, rows[len(rows)-1].ID)
	}
	list := make([]Delivery, len(rows))
	for i, row := range rows {
		list[i] = Delivery{ID: row.ID, Event: row.Event, CreatedAt: base.UTC(row.CreatedAt), DueAt: row.DueAt, Attempts: row.Attempts, Status: row.Status,
			Problem: row.Problem, SentAt: row.SentAt, Item: row.Item}
	}
	base.List(c, list, next)
}
