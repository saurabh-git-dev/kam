package webhooks

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"kam/internal/contracts/provider"
	"kam/internal/core/webhooks/queries"
	"kam/internal/platform/outside"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// Webhooks tell another system that work changed. The messages follow Standard Webhooks, so a receiver can check the
// signature with a ready library.

// After this many tries a message is given up. The waits between them are in LeaseWebhookDeliveries.
const WebhookTries = 6

type WebhookInput struct {
	Name, URL                   string
	Events, Projects            []string
	Texts, AllProjects, Enabled bool
}

func (s Service) NewWebhookSecret(id uuid.UUID) (shown string, sealed []byte) {
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	return "whsec_" + base64.StdEncoding.EncodeToString(raw), s.IntegrationCipher.Seal(nil, nil, raw, webhookScope(id))
}

// Sealed are the saved secrets of webhooks.
func (s Service) Sealed(ctx context.Context) ([]provider.Sealed, error) {
	rows, err := s.Queries.SealedWebhookSecrets(ctx)
	sealed := make([]provider.Sealed, len(rows))
	for i, row := range rows {
		sealed[i] = provider.Sealed{What: "The signing secret of the webhook " + row.Name, Value: row.SealedSecret, Scope: webhookScope(row.ID)}
	}
	return sealed, err
}

func webhookScope(id uuid.UUID) []byte { return []byte("webhook:" + id.String()) }

func SaveWebhookProjects(ctx context.Context, q *queries.Queries, id uuid.UUID, in WebhookInput) error {
	if err := q.ClearWebhookProjects(ctx, id); err != nil || in.AllProjects {
		return err
	}
	if count, err := q.AddWebhookProjects(ctx, queries.AddWebhookProjectsParams{ID: id, Keys: in.Projects}); err != nil || count > 0 {
		return err
	}
	return support.Refusal("You cannot open any of these projects. Reload and choose again.")
}

// SendWebhooks sends what is due. One slow receiver holds up the others for one request at most.
func (s Service) SendWebhooks(ctx context.Context) error {
	due, err := s.Queries.LeaseWebhookDeliveries(ctx)
	if err != nil {
		return err
	}
	problems := make([]error, len(due))
	var all sync.WaitGroup
	for i, one := range due {
		all.Go(func() { problems[i] = s.sendWebhook(ctx, one.ID, int(one.Attempts)) })
	}
	all.Wait()
	return errors.Join(problems...)
}

func (s Service) sendWebhook(ctx context.Context, id uuid.UUID, attempt int) error {
	row, err := s.Queries.WebhookMessage(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		// Turned off, or its owner can no longer open the project.
		return s.Queries.DropWebhookDelivery(ctx, id)
	}
	if err != nil {
		return err
	}
	// A message that cannot be signed or written still ends: it is due again like a failed try, and given up after
	// the last one, instead of being taken every minute without end.
	unsent := func(problem string, err error) error {
		return errors.Join(err, s.Queries.FinishWebhookDelivery(ctx, queries.FinishWebhookDeliveryParams{ID: id, Problem: problem,
			Last: attempt >= WebhookTries || row.Event == "test"}))
	}
	secret, err := s.IntegrationCipher.Open(nil, nil, row.SealedSecret, webhookScope(row.WebhookID))
	if err != nil {
		return unsent(product.Name+" could not open the signing secret. Make a new secret for this webhook.", errors.New("a webhook secret could not be opened"))
	}
	body, err := json.Marshal(s.webhookBody(row))
	if err != nil {
		return unsent(product.Name+" could not write this message.", err)
	}
	status, err := outside.Post(ctx, row.Url, signWebhook(secret, id.String(), time.Now(), body), body)
	if ctx.Err() != nil {
		// kam is stopping. The message is due again in a minute.
		return nil
	}
	problem := ""
	if said, ok := errors.AsType[outside.Problem](err); ok {
		problem = string(said)
	} else if err != nil {
		problem = "There was no answer."
	}
	return s.Queries.FinishWebhookDelivery(ctx, queries.FinishWebhookDeliveryParams{ID: id, Status: int32(status), Problem: problem, Ok: status/100 == 2,
		Last: attempt >= WebhookTries || status == http.StatusGone || row.Event == "test", Gone: status == http.StatusGone})
}

// signWebhook is the signature of Standard Webhooks: over the ID, the time and the body, so none of them can be changed.
func signWebhook(secret []byte, id string, at time.Time, body []byte) []outside.Header {
	stamp := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "%s.%s.%s", id, stamp, body)
	return []outside.Header{{Name: "webhook-id", Value: id}, {Name: "webhook-timestamp", Value: stamp}, {Name: "webhook-signature", Value: "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))}}
}

func (s Service) webhookBody(row queries.WebhookMessageRow) support.H {
	if row.Event == "test" {
		return support.H{"type": "test", "timestamp": row.CreatedAt.Time.UTC(), "data": support.H{"message": "This is a test from " + product.Name + "."}}
	}
	day := func(d pgtype.Date) any {
		if !d.Valid {
			return nil
		}
		return d.Time.Format(time.DateOnly)
	}
	key := fmt.Sprintf("%s-%d", row.ProjectKey, row.Number)
	data := support.H{
		"project": support.H{"key": row.ProjectKey, "name": row.ProjectName},
		"actor":   support.H{"id": row.ActorID, "name": row.ActorName, "machine": row.ActorMachine},
		// How the item is now, which can be later than the change.
		"item": support.H{"key": key, "title": support.ScrubSecrets(row.Title), "url": s.Origin + "/projects/" + url.PathEscape(row.ProjectKey) + "?item=" + url.QueryEscape(key),
			"state": support.H{"name": row.State, "group": row.StateGroup}, "priority": row.Priority, "assignees": row.Assignees, "labels": row.Labels,
			"startDate": day(row.StartDate), "dueDate": day(row.DueDate), "archived": row.Archived},
	}
	switch row.Event {
	case "item.changed":
		data["change"] = support.H{"field": row.Field, "from": support.ScrubSecrets(row.ChangedFrom), "to": support.ScrubSecrets(row.ChangedTo)}
	case "comment.created":
		comment := support.H{"id": row.ActivityID}
		if row.Texts {
			comment["text"] = support.ScrubSecrets(row.Comment)
		}
		data["comment"] = comment
	}
	return support.H{"type": row.Event, "timestamp": row.At.Time.UTC(), "data": data}
}
