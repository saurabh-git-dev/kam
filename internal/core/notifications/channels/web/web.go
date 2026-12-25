// Package web is web push as a channel, with the notices of an open page of kam: both claim the same deliveries. Its
// round pushes what the page has not shown, in a few words, to the browsers people allowed.
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/contracts/provider"
	"kam/internal/core/notifications/channels/say"
	"kam/internal/platform/product"

	"github.com/google/uuid"
)

const Kind = "web"

// Push is what web push asks of core: whether this kam has its keys, who has something to push to a browser, and
// pushing it, worded by message.
type Push interface {
	PushReady(ctx context.Context) (bool, error)
	DuePush(ctx context.Context) ([]uuid.UUID, error)
	Push(ctx context.Context, person uuid.UUID, message func([]notify.Notice) []byte) error
}

var Channel = notify.Channel{Name: "Web push",
	Timing:   notify.Timing{Gather: 10 * time.Second, Bundle: notify.All, Expire: 2 * time.Minute},
	Defaults: []notify.Rule{{Events: []string{"mention watched", "due_reminder", "overdue_reminder", "due date"}}},
	Ready: func(p *provider.Plug) func(context.Context) (bool, error) {
		return provider.CoreOf[Push](p).PushReady
	},
	Deliver: func(p *provider.Plug) func(context.Context) error {
		return func(ctx context.Context) error { return deliver(ctx, provider.CoreOf[Push](p)) }
	},
}

func deliver(ctx context.Context, push Push) error {
	people, err := push.DuePush(ctx)
	if err != nil {
		return err
	}
	var last error
	for _, person := range people {
		if err := push.Push(ctx, person, Message); err != nil {
			last = err
		}
	}
	return last
}

// Message is short: one update says what it is and opens its item; several only count, and open the inbox.
func Message(notices []notify.Notice) []byte {
	first := notices[0]
	message := map[string]string{"title": product.Name, "body": fmt.Sprintf("%d new updates in your inbox", len(notices)),
		"path": "/inbox", "tag": fmt.Sprintf("%s-%d", product.Name, first.ActivityID)}
	if len(notices) == 1 {
		key := say.Key(first)
		message["title"] = say.Cut(key+" · "+first.Title, 90)
		message["body"] = say.Cut(say.What(first), 120)
		message["path"] = "/projects/" + url.PathEscape(first.ProjectKey) + "?item=" + url.QueryEscape(key)
	}
	// A map of strings always marshals.
	body, _ := json.Marshal(message)
	return body
}
