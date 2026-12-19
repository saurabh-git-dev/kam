package notifications

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"net/mail"
	"strings"

	"kam/internal/core/access"
	"kam/internal/core/base"
	"kam/internal/core/notifications/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// deliveryStatus is how notifications can reach people. Slack is whether a chat service is connected, which its
// provider says.
func (s Handlers) deliveryStatus(c *gin.Context) (queries.DeliveryStatusRow, error) {
	d, err := s.Queries.DeliveryStatus(c.Request.Context(), grantOf(c))
	if err == nil {
		d.Slack, err = s.Chat.Connected(c.Request.Context())
	}
	return d, err
}

// grantOf is the sign-in that a request belongs to. A browser gets push messages for as long as it lasts.
func grantOf(c *gin.Context) uuid.UUID {
	return base.Me(c).GrantID
}

func (s Handlers) GetDelivery(c *gin.Context) {
	d, err := s.deliveryStatus(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if !access.Can(base.Me(c).Permissions, "integrations.manage") {
		d.Contact = ""
	}
	c.JSON(200, GetDeliveryAnswer{Settings: d})
}

func (s Handlers) SetDelivery(c *gin.Context) {
	var input SetDeliveryInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	contact := strings.TrimSpace(input.Contact)
	if addr, e := mail.ParseAddress(contact); input.Provider == "web" && input.Enabled != nil && *input.Enabled &&
		(e != nil || addr.Address != contact || len(contact) > 254 || strings.ContainsAny(contact, "?#&%")) {
		problems = append(problems, base.FieldError{Pointer: "#/contact", Detail: "Use an email address that people can write to."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	old, err := s.deliveryStatus(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	enabled := *input.Enabled
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	switch input.Provider {
	case "web":
		params := queries.ConfigurePushParams{PushEnabled: enabled, Contact: contact, SealedKey: []byte{}}
		if enabled && old.PublicKey == "" {
			key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if e != nil {
				base.ItemError(c, e)
				return
			}
			raw, e := key.Bytes()
			if e != nil {
				base.ItemError(c, e)
				return
			}
			pub, e := key.PublicKey.ECDH()
			if e != nil {
				base.ItemError(c, e)
				return
			}
			params.PublicKey = Push64.EncodeToString(pub.Bytes())
			params.SealedKey = s.IntegrationCipher.Seal(nil, nil, raw, PushKeyScope())
		}
		err = q.ConfigurePush(ctx, params)
	default:
		base.Fields(c, "", base.FieldError{Pointer: "#/provider", Detail: "Use web."})
		return
	}
	if err == nil && (!enabled || input.Provider == "web" && !old.Push) {
		err = q.ClearProviderQueue(ctx, input.Provider)
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) PushDevice(c *gin.Context) {
	var input PushDeviceInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	p := input.Subscription
	switch {
	case input.Disconnect:
	case p == nil:
		problems = append(problems, base.FieldError{Pointer: "#/subscription", Detail: "Give the browser's push subscription."})
	default:
		if _, _, err := p.Validate(); err != nil {
			problems = append(problems, base.FieldError{Pointer: "#/subscription", Detail: "This browser's push service can't be used."})
		}
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	if input.Disconnect {
		if err := s.Queries.RemoveDevice(ctx, grantOf(c)); err != nil {
			base.ItemError(c, err)
			return
		}
		c.Status(204)
		return
	}
	actor := base.Me(c)
	raw, err := json.Marshal(p)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	sealed := s.IntegrationCipher.Seal(nil, nil, raw, PushDeviceScope(actor.ID))
	count, err := s.Queries.SaveDevice(ctx, queries.SaveDeviceParams{GrantID: grantOf(c), PersonID: actor.ID, PublicKey: input.PublicKey, EndpointHash: support.Digest(p.Endpoint), Subscription: sealed})
	if err != nil || count != 1 {
		base.Problem(c, base.Conflict, "")
		return
	}
	c.Status(204)
}

// A manual test bypasses batching and never consumes a real Inbox alert.
func (s Handlers) TestPush(c *gin.Context) {
	ctx := c.Request.Context()
	scope := queries.PushDevicesParams{PersonID: base.Me(c).ID, GrantID: pgtype.UUID{Bytes: grantOf(c), Valid: true}}
	devices, err := s.Queries.PushDevices(ctx, scope)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if len(devices) != 1 {
		base.Problem(c, base.Conflict, "")
		return
	}
	payload, _ := json.Marshal(map[string]string{"title": product.Name + " · Test notification", "body": "Web Push is working on this browser.", "tag": product.Name + "-test", "path": "/settings/notifications"})
	status, err := s.Service.DeliverDevice(ctx, s.Service.PushClient(), scope, devices[0], payload)
	switch {
	case err != nil:
		base.Problem(c, base.Upstream, "")
	case status == 404 || status == 410:
		base.Problem(c, base.Gone, "")
	case status == 429:
		base.Problem(c, base.RateLimited, "")
	case status/100 != 2:
		base.Problem(c, base.Upstream, "")
	default:
		c.Status(204)
	}
}

// SetDeliveryInput is what SetDelivery reads.
type SetDeliveryInput struct {
	Provider string `json:"provider" check:"required" enum:"web"`
	Contact  string `json:"contact,omitempty" check:"max=300"`
	Enabled  *bool  `json:"enabled" check:"required"`
}

// PushDeviceInput is what PushDevice reads.
type PushDeviceInput struct {
	Subscription *PushSubscription `json:"subscription,omitempty"`
	PublicKey    string            `json:"publicKey,omitempty" check:"max=200"`
	Disconnect   bool              `json:"disconnect,omitempty"`
}

// GetDeliveryAnswer is how the person is told outside kam.
type GetDeliveryAnswer struct {
	Settings queries.DeliveryStatusRow `json:"settings"`
}
