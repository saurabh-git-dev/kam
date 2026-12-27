package accounts

import (
	"context"
	"errors"
	"log"

	"kam/internal/core/app"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Welcome greets a person by email the first time they sign in to the web app. Whoever signs in first while email
// is not set up is not greeted later.
func (s Service) Welcome(ctx context.Context, person uuid.UUID) {
	row, err := s.Queries.TakeWelcome(ctx, person)
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err != nil {
		log.Printf("Whether to welcome someone could not be found out: %v", err)
		return
	}
	if s.EmailOn(ctx, app.Transactional) {
		// Sending notes its own failure for the email settings to show, and the sign-in goes on.
		_ = s.SendLetter(ctx, row.Email, welcomeLetter(s.Brand(ctx), s.Origin, row.Name))
	}
}
