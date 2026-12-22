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

// grantOf is the sign-in that a request belongs to. A browser gets push messages for as long as it lasts.
func grantOf(c *gin.Context) uuid.UUID {
	return base.Me(c).GrantID
}

func (s Handlers) GetDelivery(c *gin.Context) {
	d, err := s.Queries.DeliveryStatus(c.Request.Context(), grantOf(c))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if !access.Can(base.Me(c).Permissions, "integrations.manage") {
		d.Contact = ""
	}
	c.JSON(200, GetDeliveryAnswer{Settings: d})
}

// Channels lists the channels of this kam: what each can do, whether it is set up and whether Root turned it on.
func (s Handlers) Channels(c *gin.Context) {
	list, err := s.Service.ChannelList(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, base.Page[ChannelInfo]{Items: list})
}

// SetDelivery turns a channel on or off in this kam. Off, what waits in it is dropped. The inbox is always on.
func (s Handlers) SetDelivery(c *gin.Context) {
	var input SetDeliveryInput
	if !base.Bind(c, &input) {
		return
	}
	switched, err := s.Queries.SwitchChannel(c.Request.Context(), queries.SwitchChannelParams{Provider: input.Provider, Enabled: *input.Enabled})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if switched != 1 {
		base.Fields(c, "", base.FieldError{Pointer: "#/provider", Detail: "Use a channel that can be turned off."})
		return
	}
	c.Status(204)
}

// SetPush sets up web push: the address the browsers' push services may write to, and its key the first time.
func (s Handlers) SetPush(c *gin.Context) {
	var input SetPushInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	contact := strings.TrimSpace(input.Contact)
	if addr, e := mail.ParseAddress(contact); e != nil || addr.Address != contact || len(contact) > 254 || strings.ContainsAny(contact, "?#&%") {
		problems = append(problems, base.FieldError{Pointer: "#/contact", Detail: "Use an email address that people can write to."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	old, err := s.Queries.DeliveryStatus(ctx, grantOf(c))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	params := queries.ConfigurePushParams{Contact: contact, SealedKey: []byte{}}
	dropped, err := s.Service.dropUnreadablePushKey(ctx, q)
	if err == nil && (old.PublicKey == "" || dropped) {
		params.PublicKey, params.SealedKey, err = s.newPushKey()
	}
	if err == nil {
		err = q.ConfigurePush(ctx, params)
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

// newPushKey is a new key of web push: its public half, and the private one sealed.
func (s Handlers) newPushKey() (string, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", nil, err
	}
	raw, err := key.Bytes()
	if err != nil {
		return "", nil, err
	}
	pub, err := key.PublicKey.ECDH()
	if err != nil {
		return "", nil, err
	}
	return Push64.EncodeToString(pub.Bytes()), s.IntegrationCipher.Seal(nil, nil, raw, PushKeyScope()), nil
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

type SetDeliveryInput struct {
	Provider string `json:"provider" check:"required,max=40"`
	Enabled  *bool  `json:"enabled" check:"required"`
}

type SetPushInput struct {
	Contact string `json:"contact" check:"required,max=300"`
}

type PushDeviceInput struct {
	Subscription *PushSubscription `json:"subscription,omitempty"`
	PublicKey    string            `json:"publicKey,omitempty" check:"max=200"`
	Disconnect   bool              `json:"disconnect,omitempty"`
}

type GetDeliveryAnswer struct {
	Settings queries.DeliveryStatusRow `json:"settings"`
}
