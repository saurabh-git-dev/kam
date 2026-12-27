package settings

import (
	"context"
	"errors"
	"strings"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/platform/email"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var kindNames = map[string]string{app.Transactional: "account email", app.Notifications: "notification email"}

func (s Handlers) ShowEmail(c *gin.Context) {
	ctx := c.Request.Context()
	all, err := s.LoadEmail(ctx, s.Shared())
	unreadable := errors.Is(err, app.ErrUnreadable)
	if err != nil && !unreadable {
		base.SettingsError(c, err)
		return
	}
	status, err := s.Queries.EmailStatus(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	answer := ShowEmailAnswer{On: s.EmailOn(ctx, app.Transactional), Failure: status.EmailFailure, FailedAt: status.EmailFailedAt}
	for kind, one := range all {
		shown := shownEmail(one, unreadable)
		switch kind {
		case app.Transactional:
			answer.Transactional = &shown
		case app.Notifications:
			answer.Notifications = &shown
		}
	}
	c.JSON(200, answer)
}

// shownEmail leaves the secrets out and says only whether each is saved.
func shownEmail(one email.Settings, unreadable bool) EmailSettings {
	return EmailSettings{Provider: one.Provider, From: one.From, Unreadable: unreadable,
		SMTP: EmailSMTP{Addr: one.SMTP.Addr, TLS: one.SMTP.TLS, User: one.SMTP.User, HasPassword: one.SMTP.Password != ""},
		SES: EmailSES{Region: one.SES.Region, Endpoint: one.SES.Endpoint, AccessKey: one.SES.AccessKey,
			HasSecretKey: one.SES.SecretKey != "", HasSessionToken: one.SES.SessionToken != ""}}
}

// SaveEmail saves the settings of one kind of mail. A secret left empty keeps the one saved, unless the field that
// goes with it is emptied too.
func (s Handlers) SaveEmail(c *gin.Context) {
	var input SaveEmailInput
	if !base.Bind(c, &input) {
		return
	}
	next := email.Settings{Provider: input.Provider, From: strings.TrimSpace(input.From)}
	switch input.Provider {
	case email.ProviderSMTP:
		next.SMTP = email.SMTP{Addr: strings.TrimSpace(input.SMTP.Addr), TLS: input.SMTP.TLS, User: strings.TrimSpace(input.SMTP.User), Password: input.SMTP.Password}
	case email.ProviderSES:
		next.SES = email.SES{Region: strings.TrimSpace(input.SES.Region), Endpoint: strings.TrimSpace(input.SES.Endpoint), AccessKey: strings.TrimSpace(input.SES.AccessKey),
			SecretKey: input.SES.SecretKey, SessionToken: input.SES.SessionToken}
	}
	if s.SettingsChange(c, "Saved the "+kindNames[input.Kind]+" settings", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Shared().WithTx(tx)
		all, err := s.LoadEmail(ctx, q)
		if err != nil && !errors.Is(err, app.ErrUnreadable) {
			return "", err
		}
		if all == nil {
			all = app.EmailSettings{}
		}
		before := all[input.Kind]
		if !errors.Is(err, app.ErrUnreadable) && before.Provider == next.Provider {
			keepSecrets(&next, before, input)
		}
		if _, err := email.New(next); err != nil {
			return "", support.Kept(upperFirst(err.Error()) + ".")
		}
		if errors.Is(err, app.ErrUnreadable) {
			// What can't be read is lost anyway; the other kind is saved again without it.
			for kind, one := range all {
				if kind != input.Kind {
					one.SMTP.Password, one.SES.SecretKey, one.SES.SessionToken = "", "", ""
					all[kind] = one
				}
			}
		}
		all[input.Kind] = next
		return next.Provider + " · " + next.From, s.StoreEmail(ctx, q, all)
	}) {
		c.Status(204)
	}
}

func keepSecrets(next *email.Settings, before email.Settings, input SaveEmailInput) {
	if input.SMTP.Password == "" && next.SMTP.User != "" && next.SMTP.User == before.SMTP.User {
		next.SMTP.Password = before.SMTP.Password
	}
	if input.SES.SecretKey == "" && next.SES.AccessKey == before.SES.AccessKey {
		next.SES.SecretKey = before.SES.SecretKey
	}
	if input.SES.SessionToken == "" && next.SES.AccessKey == before.SES.AccessKey {
		next.SES.SessionToken = before.SES.SessionToken
	}
}

func upperFirst(text string) string {
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// RemoveEmail removes the settings of one kind of mail. Without notification settings, notifications go the
// transactional way; without either, no mail goes out.
func (s Handlers) RemoveEmail(c *gin.Context) {
	var input RemoveEmailInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Removed the "+kindNames[input.Kind]+" settings", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Shared().WithTx(tx)
		all, err := s.LoadEmail(ctx, q)
		if errors.Is(err, app.ErrUnreadable) {
			for kind, one := range all {
				one.SMTP.Password, one.SES.SecretKey, one.SES.SessionToken = "", "", ""
				all[kind] = one
			}
		} else if err != nil {
			return "", err
		}
		delete(all, input.Kind)
		return "", s.StoreEmail(ctx, q, all)
	}) {
		c.Status(204)
	}
}

func (s Handlers) TestEmail(c *gin.Context) {
	var input TestEmailInput
	if !base.Bind(c, &input) {
		return
	}
	kind := input.Kind
	if kind == "" {
		kind = app.Transactional
	}
	ctx := c.Request.Context()
	if !s.EmailOn(ctx, kind) {
		base.SettingsRefusal(c, "Email is not set up on this server.")
		return
	}
	to := strings.TrimSpace(input.To)
	if !s.SettingsChange(c, "Sent a test message", func(context.Context, pgx.Tx) (string, error) { return kindNames[kind] + " · " + to, nil }) {
		return
	}
	brand := s.Brand(ctx)
	if err := s.SendLetterOf(ctx, kind, to, "Test message from "+brand, email.Letter{Kind: "Test", Title: "Email from " + brand + " works",
		Parts: []email.Part{{Text: "This server can send mail of this kind: " + kindNames[kind] + "."}},
		Why:   "Sent because someone asked for a test in the email settings of " + s.Origin + "."}); err != nil {
		base.Problem(c, base.Upstream, "The message could not be sent: "+err.Error())
		return
	}
	c.Status(204)
}

type TestEmailInput struct {
	To   string `json:"to,omitempty" check:"max=4000"`
	Kind string `json:"kind,omitempty" enum:"transactional,notifications" doc:"Which settings send it; transactional when left out"`
}

type SaveEmailInput struct {
	Kind     string        `json:"kind,omitempty" check:"required" enum:"transactional,notifications"`
	Provider string        `json:"provider,omitempty" check:"required" enum:"smtp,ses"`
	From     string        `json:"from,omitempty" check:"required,max=320"`
	SMTP     EmailSMTPForm `json:"smtp"`
	SES      EmailSESForm  `json:"ses"`
}

type EmailSMTPForm struct {
	Addr     string `json:"addr,omitempty" check:"max=300"`
	TLS      string `json:"tls,omitempty" enum:",tls,starttls,none" doc:"Empty is tls on ports 465 and 2465, else starttls"`
	User     string `json:"user,omitempty" check:"max=300"`
	Password string `json:"password,omitempty" check:"max=1000" doc:"Empty keeps the saved one while the user stays the same"`
}

type EmailSESForm struct {
	Region       string `json:"region,omitempty" check:"max=30"`
	Endpoint     string `json:"endpoint,omitempty" check:"max=300"`
	AccessKey    string `json:"accessKey,omitempty" check:"max=300"`
	SecretKey    string `json:"secretKey,omitempty" check:"max=1000" doc:"Empty keeps the saved one while the access key stays the same"`
	SessionToken string `json:"sessionToken,omitempty" check:"max=4000" doc:"Empty keeps the saved one while the access key stays the same"`
}

type RemoveEmailInput struct {
	Kind string `json:"kind,omitempty" check:"required" enum:"transactional,notifications"`
}

type ShowEmailAnswer struct {
	// Transactional sends mail about the account itself; Notifications, when set, sends what the inbox sends.
	Transactional *EmailSettings     `json:"transactional,omitempty"`
	Notifications *EmailSettings     `json:"notifications,omitempty"`
	FailedAt      pgtype.Timestamptz `json:"failedAt" nullable:"true"`
	Failure       string             `json:"failure"`
	On            bool               `json:"on"`
}

// EmailSettings are saved settings as the page shows them: each secret only as whether it is saved.
type EmailSettings struct {
	Provider string    `json:"provider" enum:"smtp,ses"`
	From     string    `json:"from"`
	SMTP     EmailSMTP `json:"smtp"`
	SES      EmailSES  `json:"ses"`
	// Unreadable secrets were sealed with another KAM_SECRET_KEY and have to be entered again.
	Unreadable bool `json:"unreadable"`
}

type EmailSMTP struct {
	Addr        string `json:"addr"`
	TLS         string `json:"tls"`
	User        string `json:"user"`
	HasPassword bool   `json:"hasPassword"`
}

type EmailSES struct {
	Region          string `json:"region"`
	Endpoint        string `json:"endpoint"`
	AccessKey       string `json:"accessKey"`
	HasSecretKey    bool   `json:"hasSecretKey"`
	HasSessionToken bool   `json:"hasSessionToken"`
}
