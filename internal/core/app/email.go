package app

import (
	"context"
	"log"
	"strings"

	"kam/internal/platform/email"
)

// SendEmail sends a message and remembers the last failure for the settings page.
func (s *App) SendEmail(ctx context.Context, m email.Message) error {
	err := s.Email.Send(ctx, m)
	failure := ""
	if err != nil {
		failure = strings.ToValidUTF8(strings.ReplaceAll(err.Error(), "\x00", ""), "")
		if len(failure) > 300 {
			failure = strings.ToValidUTF8(failure[:300], "")
		}
	}
	if note := s.Shared().NoteEmail(ctx, failure); note != nil {
		log.Printf("The email status could not be saved: %v", note)
	}
	s.NoteError(ctx, "email", "Sending an email", err)
	return err
}
