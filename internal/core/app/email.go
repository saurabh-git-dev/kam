package app

import (
	"context"
	"errors"
	"log"
	"strings"

	"kam/internal/platform/email"
)

// ErrNoEmail is an email asked for while this server has no email set up.
var ErrNoEmail = errors.New("email is not set up on this server")

func (s *App) SendEmail(ctx context.Context, m email.Message) error {
	if s.Email == nil {
		return ErrNoEmail
	}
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
