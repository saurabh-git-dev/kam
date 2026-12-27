package email

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type smtpSender struct {
	from, addr, host, mode, user, password string
	roots                                  *x509.CertPool // only set in tests
}

func newSMTP(from, addr, mode, user, password string) (Sender, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" {
		return nil, errors.New("the mail server must be host:port, such as smtp.example.org:587")
	}
	if (user == "") != (password == "") {
		return nil, errors.New("set both the user and the password, or neither")
	}
	if mode == "" {
		mode = "starttls"
		if port == "465" || port == "2465" {
			mode = "tls"
		}
	}
	switch mode {
	case "tls", "starttls":
	case "none":
		if user != "" {
			return nil, errors.New("without encryption the password would go in the open. Use TLS or STARTTLS")
		}
	default:
		return nil, errors.New("encryption must be tls, starttls or none")
	}
	return smtpSender{from: from, addr: addr, host: host, mode: mode, user: user, password: password}, nil
}

func (s smtpSender) About() About { return About{Provider: "SMTP", From: s.from, Server: s.addr} }

func (s smtpSender) Send(ctx context.Context, m Message) error {
	if err := address(m.To); err != nil {
		return err
	}
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		return err
	}
	secure := &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12, RootCAs: s.roots}
	if s.mode == "tls" {
		conn = tls.Client(conn, secure)
	}
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	if s.mode == "starttls" {
		// Never goes on without encryption, also when the server does not offer it.
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("the mail server does not offer STARTTLS")
		}
		if err := client.StartTLS(secure); err != nil {
			return err
		}
	}
	if s.user != "" {
		if err := client.Auth(smtp.PlainAuth("", s.user, s.password, s.host)); err != nil {
			return err
		}
	}
	if err := client.Mail(s.from); err != nil {
		return err
	}
	if err := client.Rcpt(m.To); err != nil {
		return err
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(s.format(m, time.Now())); err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

func (s smtpSender) format(m Message, now time.Time) []byte {
	var out bytes.Buffer
	_, domain, _ := strings.Cut(s.from, "@")
	fmt.Fprintf(&out, "From: %s\r\nTo: <%s>\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\n", m.from(s.from), m.To, mime.QEncoding.Encode("utf-8", m.Subject), now.Format(time.RFC1123Z), rand.Text(), domain)
	out.WriteString("MIME-Version: 1.0\r\nAuto-Submitted: auto-generated\r\n")
	if m.HTML == "" {
		part(&out, "plain", m.Text)
		return out.Bytes()
	}
	// The last part is the one a mail program prefers.
	boundary := rand.Text()
	out.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
	for _, one := range [][2]string{{"plain", m.Text}, {"html", m.HTML}} {
		out.WriteString("--" + boundary + "\r\n")
		part(&out, one[0], one[1])
	}
	out.WriteString("--" + boundary + "--\r\n")
	return out.Bytes()
}

func part(out *bytes.Buffer, subtype, body string) {
	out.WriteString("Content-Type: text/" + subtype + "; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	text := quotedprintable.NewWriter(out)
	_, _ = text.Write([]byte(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n") + "\r\n"))
	_ = text.Close()
}
