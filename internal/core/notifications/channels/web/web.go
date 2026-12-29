// Package web is web push as a channel, with the notices of an open page of kam: both claim the same deliveries. Its
// round pushes what the page has not shown, in a few words, to the browsers people allowed.
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"kam/internal/contracts/points/notification"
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
	// HasBrowser says whether the person allowed push in a browser that is still signed in.
	HasBrowser(ctx context.Context, person uuid.UUID) (bool, error)
	DuePush(ctx context.Context) ([]uuid.UUID, error)
	Push(ctx context.Context, person uuid.UUID, message func([]notification.Notice) []byte) error
	// PushNote pushes one message to every browser of the person, and says whether any took it.
	PushNote(ctx context.Context, person uuid.UUID, body []byte) (bool, error)
}

// noteAttempts is how often a note is pushed before it is dropped.
const noteAttempts = 3

var Channel = notification.Channel{Name: "Web push", Words: []string{"push", "push notification", "browser"},
	Can:      []notification.Capability{notification.Notes},
	Timing:   notification.Timing{Gather: 10 * time.Second, Bundle: notification.All, Expire: 2 * time.Minute},
	Defaults: []notification.Rule{{Events: []string{"mention watched", "due_reminder", "overdue_reminder", "due date"}}},
	Ready: func(p *provider.Plug) func(context.Context) (bool, error) {
		return provider.CoreOf[Push](p).PushReady
	},
	Reaches: func(p *provider.Plug) func(context.Context, uuid.UUID) (string, error) {
		push := provider.CoreOf[Push](p)
		return func(ctx context.Context, person uuid.UUID) (string, error) {
			if has, err := push.HasBrowser(ctx, person); has || err != nil {
				return "", err
			}
			return "Push isn't turned on in any of your browsers. Turn it on in your notification settings, in the browser you want it in.", nil
		}
	},
	Deliver: func(p *provider.Plug) func(context.Context) error {
		return func(ctx context.Context) error { return deliver(ctx, provider.CoreOf[Push](p)) }
	},
	SendNote: func(p *provider.Plug) func(context.Context, uuid.UUID, notification.Note) notification.Outcome {
		push := provider.CoreOf[Push](p)
		return func(ctx context.Context, person uuid.UUID, note notification.Note) notification.Outcome {
			taken, err := push.PushNote(ctx, person, NoteMessage(note))
			switch {
			case taken:
				return notification.Sent()
			case err != nil && note.Attempts < noteAttempts:
				return notification.Later(0, err)
			}
			// No browser takes it: nothing to wait for.
			return notification.Failed(err)
		}
	},
}

// NoteMessage is a note's title and the start of its text, opening its path.
func NoteMessage(note notification.Note) []byte {
	// A map of strings always marshals.
	body, _ := json.Marshal(map[string]string{"title": say.Cut(note.Title, 90), "body": say.Cut(note.Markdown, 120), "path": note.Path,
		"tag": product.Name + "-note-" + note.Path})
	return body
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
func Message(notices []notification.Notice) []byte {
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
