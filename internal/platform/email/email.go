// Package email sends plain messages. Another provider is another Sender and one more case in New.
package email

import (
	"context"
	"errors"
	"fmt"
	"net/mail"

	"kam/internal/platform/config"
)

type Message struct{ To, Subject, Text string }

type Sender interface {
	Send(ctx context.Context, m Message) error
	// About describes the provider on the instance page, without secrets.
	About() About
}

type About struct {
	Provider string `json:"provider"`
	From     string `json:"from"`
	Server   string `json:"server"`
}

// New returns nil when email is not set up.
func New(c config.Email) (Sender, error) {
	provider := c.Provider
	if provider == "" {
		if c.SMTP.Addr == "" {
			return nil, nil
		}
		provider = "smtp"
	}
	if err := address(c.From); err != nil {
		return nil, errors.New("KAM_EMAIL_FROM must be an email address")
	}
	switch provider {
	case "smtp":
		return newSMTP(c.From, c.SMTP.Addr, c.SMTP.TLS, c.SMTP.User, c.SMTP.Password)
	case "ses":
		return newSES(c.From, c.SES.Region, c.SES.Endpoint, c.SES.AccessKey, c.SES.SecretKey, c.SES.SessionToken)
	}
	return nil, fmt.Errorf("KAM_EMAIL_PROVIDER must be smtp or ses, not %q", provider)
}

// address accepts only a plain address, so nothing else can reach the headers of a message.
func address(value string) error {
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return errors.New("that is not an email address")
	}
	return nil
}
