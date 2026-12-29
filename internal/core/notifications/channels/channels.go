// Package channels registers core's own notification channels on the same point as the providers' channels: the
// inbox, email and web push, each in its own folder with what it declares and how it sends.
package channels

import (
	"sync"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/notifications/channels/email"
	"kam/internal/core/notifications/channels/inbox"
	"kam/internal/core/notifications/channels/web"
)

var once sync.Once

// Register registers core's channels once per process, however many kams it runs.
func Register() {
	once.Do(func() {
		notification.Channels.Implement(inbox.Kind, inbox.Channel)
		notification.Channels.Implement(email.Kind, email.Channel)
		notification.Channels.Implement(web.Kind, web.Channel)
	})
}
