package accounts

import (
	"context"
	"errors"
	"strings"
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/auth"
	"kam/internal/core/accounts/queries"
	"kam/internal/platform/email"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s Service) SendReset(ctx context.Context, login string) error {
	person, err := s.Queries.PersonForReset(ctx, login)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	token := support.Token()
	if err := s.Queries.AddEmailLink(ctx, queries.AddEmailLinkParams{TokenHash: support.Digest(token), PersonID: person.ID, Minutes: 30}); err != nil {
		return err
	}
	brand := s.Brand(ctx)
	return s.SendLetter(ctx, person.Email, "Choose a new "+brand+" password", email.Letter{Kind: "Password", Meta: "link works for 30 minutes", Title: "Choose a new password",
		Parts:  []email.Part{{Text: "Hello " + person.Name + ", someone asked for a new password for your " + brand + " account."}},
		Button: email.Link{Label: "Choose a password", URL: s.Origin + "/password#" + token},
		After:  "The link works once. If you did not ask for this, ignore this message. Your password stays as it is.",
		Why:    "Sent to " + person.Email + " about your " + brand + " account."})
}

// LinkForEmail is PasswordLink for a link that kam emails. It counts as read in that mailbox, so it is too little for
// someone whose second step comes there as well.
func LinkForEmail(ctx context.Context, db queries.DBTX, origin string, person uuid.UUID, valid time.Duration) (string, error) {
	token := support.Token()
	q := queries.New(db)
	if err := q.DropPasswordLinks(ctx, person); err != nil {
		return "", err
	}
	if err := q.AddEmailLink(ctx, queries.AddEmailLinkParams{TokenHash: support.Digest(token), PersonID: person, Minutes: int32(valid / time.Minute)}); err != nil {
		return "", err
	}
	return origin + "/password#" + token, nil
}

// MinPassword and MaxPassword are the lengths a new password may have, in bytes.
const MinPassword, MaxPassword = 12, 1024

// ResetCheck says what stands in the way of the new password, for whoever runs a reset to know first.
type ResetCheck struct {
	// PasswordsOff: nobody signs in with a password on this kam. A reset leaves that as it is.
	PasswordsOff bool
	// AccountOff: this account may not have a password, such as one that signs in only through a provider. A reset
	// allows it one.
	AccountOff bool
}

// CheckReset finds the account that ResetAccount would reset, and says what stands in the way. Changes nothing.
func CheckReset(ctx context.Context, db queries.DBTX, email string) (ResetCheck, error) {
	q := queries.New(db)
	person, err := resetTarget(ctx, q, email)
	if err != nil {
		return ResetCheck{}, err
	}
	on, err := q.PasswordsAllowed(ctx)
	if err != nil {
		return ResetCheck{}, err
	}
	return ResetCheck{PasswordsOff: !on, AccountOff: !person.PasswordAllowed}, nil
}

// resetTarget is the active person with this email. Machine, bot and system accounts sign in without a password, so
// they are not found.
func resetTarget(ctx context.Context, q *queries.Queries, email string) (queries.Person, error) {
	person, err := q.PersonByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, pgx.ErrNoRows) {
		return person, errors.New("there is no person with that email address")
	}
	if err != nil {
		return person, err
	}
	if !person.Active {
		return person, errors.New("that account is deactivated")
	}
	return person, nil
}

// ResetAccount gives an existing account a new password and takes away its two-step sign-in, for someone who is locked
// out. Only someone with access to the server can run it. The account may have a password again, or the new one
// would not work; password sign-in for the whole kam stays as it is, and EnablePasswordLogin turns it on.
func ResetAccount(ctx context.Context, db queries.DBTX, email, password string) error {
	if len(password) < MinPassword || len(password) > MaxPassword {
		return errors.New("use a password of at least 12 characters")
	}
	q := queries.New(db)
	person, err := resetTarget(ctx, q, email)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	// The phone may be lost as well, and a broken provider may be the only other way in.
	if _, err := q.RemoveTwoStep(ctx, person.ID); err != nil {
		return err
	}
	if err := q.AllowPassword(ctx, queries.AllowPasswordParams{ID: person.ID, Allowed: true}); err != nil {
		return err
	}
	if err := q.DropPasswordLinks(ctx, person.ID); err != nil {
		return err
	}
	// Nobody may finish a sign-in that began with the old password, and every session ends.
	if err := q.DropSignInSteps(ctx, person.ID); err != nil {
		return err
	}
	if err := q.SetPersonPassword(ctx, queries.SetPersonPasswordParams{ID: person.ID, PasswordHash: hash}); err != nil {
		return err
	}
	if _, err := q.SignOutPerson(ctx, person.ID); err != nil {
		return err
	}
	return shared.New(db).AddHistory(ctx, shared.AddHistoryParams{Actor: "Server command", Action: "Reset someone's password and two-step sign-in", SubjectID: support.Maybe(person.ID)})
}

// EnablePasswordLogin turns password sign-in on for everyone, from the server, for when nobody can sign in to turn it
// on in the settings. It tells whether it was off.
func EnablePasswordLogin(ctx context.Context, db queries.DBTX) (bool, error) {
	q := queries.New(db)
	on, err := q.PasswordsAllowed(ctx)
	if err != nil || on {
		return false, err
	}
	if err := q.AllowPasswords(ctx); err != nil {
		return false, err
	}
	return true, shared.New(db).AddHistory(ctx, shared.AddHistoryParams{Actor: "Server command", Action: "Turned password sign-in on"})
}

// passwordWork limits how many passwords are checked at once. Each check needs 64 MB.
var passwordWork = make(chan struct{}, 4)

var noPassword, _ = auth.HashPassword("no account has this password")

func CheckPassword(ctx context.Context, password string, hash *string) bool {
	select {
	case passwordWork <- struct{}{}:
		defer func() { <-passwordWork }()
	case <-ctx.Done():
		return false
	}
	if hash == nil {
		// Takes as long as a real check, so the time does not tell whether an account exists.
		auth.CheckPassword(password, noPassword)
		return false
	}
	return auth.CheckPassword(password, *hash)
}

// PasswordLink makes a link to choose a password. Earlier links for that account stop working. db is the database
// or the transaction of the change.
func PasswordLink(ctx context.Context, db queries.DBTX, origin string, person uuid.UUID, valid time.Duration) (string, error) {
	token := support.Token()
	q := queries.New(db)
	if err := q.DropPasswordLinks(ctx, person); err != nil {
		return "", err
	}
	if err := q.AddPasswordLink(ctx, queries.AddPasswordLinkParams{TokenHash: support.Digest(token), PersonID: person, Minutes: int32(valid / time.Minute)}); err != nil {
		return "", err
	}
	// Browsers do not send the part after #, so it stays out of server logs.
	return origin + "/password#" + token, nil
}
