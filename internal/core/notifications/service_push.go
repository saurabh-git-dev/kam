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
	"net/url"
	"strings"
	"time"

	"kam/internal/contracts/provider"
	"kam/internal/core/app"
	"kam/internal/core/inbox"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"kam/internal/core/notifications/queries"
	"kam/internal/platform/product"
)

func pushMessage(rows []inbox.Entry) []byte {
	first := rows[0]
	key := func(n inbox.Entry) string { return fmt.Sprintf("%s-%d", n.ProjectKey, n.Number) }
	short := func(s string, limit int) string {
		r := []rune(strings.Join(strings.Fields(s), " "))
		if len(r) > limit {
			return string(r[:limit]) + "…"
		}
		return string(r)
	}
	seen := map[string]bool{}
	var previews []inbox.Entry
	for _, n := range rows {
		if !seen[key(n)] {
			previews = append(previews, n)
			seen[key(n)] = true
		}
	}
	title := fmt.Sprintf("%d updates across %d items", len(rows), len(previews))
	target := "/inbox"
	single := len(previews) == 1
	if single {
		title = key(first) + " · " + short(first.Title, 80)
		target = "/projects/" + url.PathEscape(first.ProjectKey) + "?item=" + url.QueryEscape(key(first))
		previews = rows
	}
	var lines []string
	for _, n := range previews[:min(2, len(previews))] {
		action := LegacyWebAction(n)
		line := n.ActorName + " " + strings.ToLower(action[:1]) + action[1:]
		if !single {
			line = key(n) + " · " + line
		}
		lines = append(lines, short(line, 120))
	}
	if more := len(rows) - len(lines); more > 0 {
		lines = append(lines, fmt.Sprintf("+%d more in Inbox", more))
	}
	body, _ := json.Marshal(map[string]string{"title": title, "body": strings.Join(lines, "\n"), "path": target, "tag": fmt.Sprintf(product.Name+"-%d", first.ActivityID)})
	return body
}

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
		s.NoteError(ctx, "push", "Sending a notification", fmt.Errorf("the push service answered with status %d", status))
	}
	s.NoteError(ctx, "push", "Sending a notification", err)
	return status, err
}

func (s Service) PushBatch(ctx context.Context, client *http.Client, group queries.DuePushRow) error {
	user := group.PersonID
	scope := queries.PushDevicesParams{PersonID: user}
	devices, err := s.Queries.PushDevices(ctx, scope)
	if err != nil || len(devices) == 0 {
		return err
	}
	rows, err := s.ClaimAlerts(ctx, user, true)
	if err != nil || len(rows) == 0 {
		return err
	}
	body := pushMessage(rows)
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
