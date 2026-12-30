package app

import (
	"context"
	"log"
)

// deliveryRound runs the rounds of the channels that claim what is due themselves, such as web push.
func (s Jobs) deliveryRound(ctx context.Context) {
	for _, channel := range s.Notifications.Channels() {
		if channel.Impl.Deliver == nil {
			continue
		}
		err := s.Notifications.Deliver(ctx, channel.Kind, channel.Impl)
		if err != nil && ctx.Err() == nil {
			log.Printf("Delivering %s notifications failed", channel.Kind)
		}
		s.saveRun(ctx, channel.Kind, failed("Sending a notification", err))
	}
}
