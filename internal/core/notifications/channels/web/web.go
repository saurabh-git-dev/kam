// Package web is web push as a channel, with the notices of an open page of kam: both claim the same deliveries, which
// core's notifications area hands to the page and to the browsers' push services.
package web

import (
	"context"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/contracts/provider"
)

const Kind = "web"

// Keys is what web push asks of core: whether this kam has the keys of web push.
type Keys interface {
	PushReady(ctx context.Context) (bool, error)
}

var Channel = notify.Channel{Name: "Web push",
	Timing:   notify.Timing{Gather: 10 * time.Second, Bundle: notify.All, Expire: 2 * time.Minute},
	Defaults: []notify.Rule{{Events: []string{"mention watched", "reminder", "due date"}}},
	Ready: func(p *provider.Plug) func(context.Context) (bool, error) {
		return provider.CoreOf[Keys](p).PushReady
	},
}
