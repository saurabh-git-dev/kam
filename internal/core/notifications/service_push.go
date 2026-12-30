package notifications

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/contracts/provider"
	"kam/internal/core/app"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"kam/internal/core/notifications/queries"
)

// PushKeyScope and PushDeviceScope are the contexts of the sealed push key and of each device's subscription.
func PushKeyScope() []byte { return []byte("push-key:" + app.SealScope) }

func PushDeviceScope(person uuid.UUID) []byte {
	return []byte("push-device:" + app.SealScope + ":" + person.String())
}

// Sealed are the saved secrets of web push. Turning web push off and on makes a new key.
func (s Service) Sealed(ctx context.Context) ([]provider.Sealed, error) {
	key, err := s.Queries.SealedPushKey(ctx)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && len(key) == 0 {
		return nil, nil
	}
	return []provider.Sealed{{What: "The key of web push (turn web push off and on, then people enable it again in their browsers)", Value: key, Scope: PushKeyScope()}}, err
}

// dropUnreadablePushKey makes room for a new key when KAM_SECRET_KEY does not open the saved one. Browsers have to
// subscribe again with it.
func (s Service) dropUnreadablePushKey(ctx context.Context, q *queries.Queries) (bool, error) {
	key, err := q.SealedPushKey(ctx)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && len(key) == 0 {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := s.IntegrationCipher.Open(nil, nil, key, PushKeyScope()); err == nil {
		return false, nil
	}
	return true, q.DropPushKey(ctx)
}

func (s Service) PushClient() *http.Client {
	return &http.Client{Transport: s.PushTransport, Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (s Service) DeliverDevice(ctx context.Context, client *http.Client, scope queries.PushDevicesParams, d queries.PushDevicesRow, body []byte) (int, error) {
	user := scope.PersonID
	raw, err := s.IntegrationCipher.Open(nil, nil, d.SealedKey, PushKeyScope())
	if err != nil {
		return 0, err
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return 0, err
	}
	data, err := s.IntegrationCipher.Open(nil, nil, d.Subscription, PushDeviceScope(user))
	var p PushSubscription
	if err != nil {
		return 0, err
	}
	if err = json.Unmarshal(data, &p); err != nil {
		return 0, err
	}
	status, err := sendPush(ctx, client, p, key, d.Contact, body)
	if status == 404 || status == 410 {
		if err = s.Queries.ExpireDevice(ctx, queries.ExpireDeviceParams{EndpointHash: d.EndpointHash, Subscription: d.Subscription}); err != nil {
			return 0, err
		}
		return status, nil
	}
	if err == nil && status/100 != 2 {
		s.SaveIntegrationError(ctx, "push", "Sending a notification", fmt.Errorf("the push service answered with status %d", status))
	}
	s.SaveIntegrationError(ctx, "push", "Sending a notification", err)
	return status, err
}

// PushNote pushes one message to each of the person's browsers, and says whether any took it.
func (s Service) PushNote(ctx context.Context, client *http.Client, user uuid.UUID, body []byte) (bool, error) {
	scope := queries.PushDevicesParams{PersonID: user}
	devices, err := s.Queries.PushDevices(ctx, scope)
	if err != nil {
		return false, err
	}
	taken, last := false, error(nil)
	for _, d := range devices {
		status, err := s.DeliverDevice(ctx, client, scope, d, body)
		switch {
		case err != nil:
			last = err
		case status/100 == 2:
			taken = true
		case status == 429 || status >= 500:
			last = fmt.Errorf("the push service answered with status %d", status)
		}
	}
	return taken, last
}

// PushTo pushes to the person's browsers what is due for them and the open page has not shown, worded by message.
func (s Service) PushTo(ctx context.Context, client *http.Client, user uuid.UUID, message func([]notification.Notice) []byte) error {
	scope := queries.PushDevicesParams{PersonID: user}
	devices, err := s.Queries.PushDevices(ctx, scope)
	if err != nil || len(devices) == 0 {
		return err
	}
	rows, err := s.ClaimAlerts(ctx, user, true)
	if err != nil || len(rows) == 0 {
		return err
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ActivityID
	}
	notices, err := s.notices(ctx, "", user, ids)
	if err != nil || len(notices) == 0 {
		return err
	}
	body := message(notices)
	accepted, temporary := false, false
	for _, d := range devices {
		status, err := s.DeliverDevice(ctx, client, scope, d, body)
		if status == 404 || status == 410 {
			continue
		}
		if err != nil || status/100 != 2 {
			temporary = temporary || err != nil || status == 429 || status >= 500
			log.Printf("Push service unavailable (status %d)", status)
		} else {
			accepted = true
		}
	}
	// Retry only when nobody received this batch. Avoid repeats on healthy devices.
	if temporary && !accepted {
		return nil
	}
	batch := queries.FinishWebNotificationsParams{PersonID: user}
	for _, row := range rows {
		batch.Ids = append(batch.Ids, row.ActivityID)
	}
	return s.Queries.FinishWebNotifications(ctx, batch)
}
