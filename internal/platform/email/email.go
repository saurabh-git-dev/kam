// Package email sends messages, each as a Letter in the one layout or as plain text. Another provider is another
// Sender and one more case in New.
package email

import (
	"context"
	"errors"
	"fmt"
	"net/mail"

	"kam/internal/platform/product"
)

// Message is one email. Text always goes out; with HTML, mail programs show that and keep the text for where HTML is
// not shown. FromName is the name beside the sender's address, the product's when empty.
type Message struct{ To, Subject, Text, HTML, FromName string }

// from is the sender as a header has it, with the name encoded where it needs to be.
func (m Message) from(address string) string {
	name := m.FromName
	if name == "" {
		name = product.Name
	}
	return (&mail.Address{Name: name, Address: address}).String()
}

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

// Settings say how to send: the provider, the sender and that provider's server and keys.
type Settings struct {
	Provider string `json:"provider"`
	From     string `json:"from"`
	SMTP     SMTP   `json:"smtp"`
	SES      SES    `json:"ses"`
}

type SMTP struct {
	Addr     string `json:"addr"`
	TLS      string `json:"tls"`
	User     string `json:"user"`
	Password string `json:"password,omitempty"`
}

type SES struct {
	Region       string `json:"region"`
	Endpoint     string `json:"endpoint"`
	AccessKey    string `json:"accessKey"`
	SecretKey    string `json:"secretKey,omitempty"`
	SessionToken string `json:"sessionToken,omitempty"`
}

// The providers New knows.
const (
	ProviderSMTP = "smtp"
	ProviderSES  = "ses"
)

// New checks the settings and returns their sender. Its errors name the field, never a secret.
func New(c Settings) (Sender, error) {
	if err := address(c.From); err != nil {
		return nil, errors.New("the sender must be an email address")
	}
	switch c.Provider {
	case ProviderSMTP:
		return newSMTP(c.From, c.SMTP.Addr, c.SMTP.TLS, c.SMTP.User, c.SMTP.Password)
	case ProviderSES:
		return newSES(c.From, c.SES.Region, c.SES.Endpoint, c.SES.AccessKey, c.SES.SecretKey, c.SES.SessionToken)
	}
	return nil, fmt.Errorf("the provider must be smtp or ses, not %q", c.Provider)
}

// address accepts only a plain address, so nothing else can reach the headers of a message.
func address(value string) error {
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return errors.New("that is not an email address")
	}
	return nil
}
