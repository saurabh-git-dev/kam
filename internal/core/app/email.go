package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"strings"

	"kam/internal/contracts/provider"
	"kam/internal/core/app/queries"
	"kam/internal/platform/email"
	"kam/internal/platform/product"
)

// ErrNoEmail is an email asked for while this server has no email set up.
var ErrNoEmail = errors.New("email is not set up on this server")

// The kinds of mail, each with its own email settings. Transactional mail is about the account itself: sign-in codes,
// invitations and password links. Notifications are what the inbox, its rules and digests send; without settings of
// their own they go the transactional way.
const (
	Transactional = "transactional"
	Notifications = "notifications"
)

// EmailSettings are the saved settings of each kind of mail that has its own, with their secrets.
type EmailSettings map[string]email.Settings

func emailScope() []byte { return []byte("email:" + SealScope) }

// emailSecrets are the passwords and keys of one kind of mail, kept apart from the rest and sealed.
type emailSecrets struct {
	Password     string `json:"password,omitempty"`
	SecretKey    string `json:"secretKey,omitempty"`
	SessionToken string `json:"sessionToken,omitempty"`
}

// LoadEmail reads the email settings with their secrets. They are read on each use, so a change counts at once on
// every server.
func (s *App) LoadEmail(ctx context.Context, q *queries.Queries) (EmailSettings, error) {
	row, err := q.EmailSettings(ctx)
	if err != nil {
		return nil, err
	}
	all := EmailSettings{}
	if err := json.Unmarshal(row.EmailSettings, &all); err != nil {
		return nil, err
	}
	if len(row.SealedEmailSecrets) == 0 {
		return all, nil
	}
	plain, err := s.IntegrationCipher.Open(nil, nil, row.SealedEmailSecrets, emailScope())
	if err != nil {
		return all, err
	}
	secrets := map[string]emailSecrets{}
	if err := json.Unmarshal(plain, &secrets); err != nil {
		return nil, err
	}
	for kind, one := range all {
		kept := secrets[kind]
		one.SMTP.Password, one.SES.SecretKey, one.SES.SessionToken = kept.Password, kept.SecretKey, kept.SessionToken
		all[kind] = one
	}
	return all, nil
}

// StoreEmail keeps the settings with their secrets sealed. The caller checks them first.
func (s *App) StoreEmail(ctx context.Context, q *queries.Queries, all EmailSettings) error {
	open, secrets := EmailSettings{}, map[string]emailSecrets{}
	for kind, one := range all {
		kept := emailSecrets{Password: one.SMTP.Password, SecretKey: one.SES.SecretKey, SessionToken: one.SES.SessionToken}
		if kept != (emailSecrets{}) {
			secrets[kind] = kept
		}
		one.SMTP.Password, one.SES.SecretKey, one.SES.SessionToken = "", "", ""
		open[kind] = one
	}
	settings, err := json.Marshal(open)
	if err != nil {
		return err
	}
	var sealed []byte
	if len(secrets) > 0 {
		plain, err := json.Marshal(secrets)
		if err != nil {
			return err
		}
		sealed = s.IntegrationCipher.Seal(nil, nil, plain, emailScope())
	}
	return q.SaveEmailSettings(ctx, queries.SaveEmailSettingsParams{Settings: settings, Sealed: sealed})
}

// EmailSealed are the saved secrets of email, for the check of KAM_SECRET_KEY.
func (s *App) EmailSealed(ctx context.Context) ([]provider.Sealed, error) {
	row, err := s.Shared().EmailSettings(ctx)
	if err != nil || len(row.SealedEmailSecrets) == 0 {
		return nil, err
	}
	return []provider.Sealed{{What: "The password or keys of email", Value: row.SealedEmailSecrets, Scope: emailScope()}}, nil
}

// EmailOn says whether mail of this kind can go out: it or the transactional settings are saved.
func (s *App) EmailOn(ctx context.Context, kind string) bool {
	if s.Email != nil {
		return true
	}
	row, err := s.Shared().EmailSettings(ctx)
	if err != nil {
		log.Printf("The email settings could not be read: %v", err)
		return false
	}
	all := EmailSettings{}
	if err := json.Unmarshal(row.EmailSettings, &all); err != nil {
		log.Printf("The email settings could not be read: %v", err)
		return false
	}
	_, own := all[kind]
	_, transactional := all[Transactional]
	return own || transactional
}

func (s *App) emailSender(ctx context.Context, kind string) (email.Sender, error) {
	if s.Email != nil {
		return s.Email, nil
	}
	all, err := s.LoadEmail(ctx, s.Shared())
	if err != nil {
		return nil, err
	}
	settings, ok := all[kind]
	if !ok {
		settings, ok = all[Transactional]
	}
	if !ok {
		return nil, ErrNoEmail
	}
	return email.New(settings)
}

// Brand is the name this kam goes by in what it sends: the name it was given, or the product's.
func (s *App) Brand(ctx context.Context) string {
	name, err := s.Shared().InstanceName(ctx)
	if err != nil {
		log.Printf("The name of this server could not be read: %v", err)
	}
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	return product.Name
}

// brandIcon is the workspace's logo, or the product's own, which the web app serves without a session.
const brandIcon = "/icon-192.png"

// SendLetter sends transactional mail in the shared layout.
func (s *App) SendLetter(ctx context.Context, to, subject string, letter email.Letter) error {
	return s.SendLetterOf(ctx, Transactional, to, subject, letter)
}

// SendLetterOf sends mail of one kind in the shared layout, under this kam's name and logo.
func (s *App) SendLetterOf(ctx context.Context, kind, to, subject string, letter email.Letter) error {
	letter.Brand, letter.Logo = s.Brand(ctx), s.Origin+brandIcon
	if at, err := url.Parse(s.Origin); err == nil {
		letter.Site = at.Host
	}
	html, text, err := letter.Render()
	if err != nil {
		return err
	}
	return s.SendEmailOf(ctx, kind, email.Message{To: to, Subject: subject, Text: text, HTML: html, FromName: letter.Brand})
}

// SendEmailOf sends mail of one kind, with that kind's settings.
func (s *App) SendEmailOf(ctx context.Context, kind string, m email.Message) error {
	sender, err := s.emailSender(ctx, kind)
	if errors.Is(err, ErrNoEmail) {
		return err
	}
	if err == nil {
		err = sender.Send(ctx, m)
	}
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
