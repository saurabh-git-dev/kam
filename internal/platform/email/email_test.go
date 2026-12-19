package email

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"math/big"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"os"
	"strings"
	"testing"
	"time"

	"kam/internal/platform/config"
)

func TestFromEnv(t *testing.T) {
	for _, one := range []struct {
		env  string
		want string
	}{
		{"", ""},
		{"KAM_SMTP_ADDR=mail.example.test:465 KAM_SMTP_FROM=kam@example.test", "tls"},
		{"KAM_SMTP_ADDR=mail.example.test:587 KAM_EMAIL_FROM=kam@example.test KAM_SMTP_USER=a KAM_SMTP_PASSWORD=b", "starttls"},
		{"KAM_SMTP_ADDR=mail.example.test:25 KAM_EMAIL_FROM=kam@example.test KAM_SMTP_TLS=none", "none"},
		{"KAM_SMTP_ADDR=mail.example.test:25 KAM_EMAIL_FROM=kam@example.test KAM_SMTP_TLS=none KAM_SMTP_USER=a KAM_SMTP_PASSWORD=b", "error"},
		{"KAM_SMTP_ADDR=mail.example.test KAM_EMAIL_FROM=kam@example.test", "error"},
		{"KAM_SMTP_ADDR=mail.example.test:465", "error"},
		{"KAM_EMAIL_PROVIDER=ses KAM_EMAIL_FROM=kam@example.test KAM_SES_REGION=eu-west-1 KAM_SES_ACCESS_KEY=k KAM_SES_SECRET_KEY=s", "ses"},
		{"KAM_EMAIL_PROVIDER=ses KAM_EMAIL_FROM=kam@example.test", "error"},
		{"KAM_EMAIL_PROVIDER=pigeon KAM_EMAIL_FROM=kam@example.test", "error"},
	} {
		for _, pair := range os.Environ() {
			if name, _, _ := strings.Cut(pair, "="); strings.HasPrefix(name, "KAM_") {
				t.Setenv(name, "")
			}
		}
		for pair := range strings.FieldsSeq(one.env) {
			name, value, _ := strings.Cut(pair, "=")
			t.Setenv(name, value)
		}
		sender, err := New(config.FromEnv().Email)
		got := ""
		switch s := sender.(type) {
		case smtpSender:
			got = s.mode
		case *ses:
			got = "ses"
		}
		if err != nil {
			got = "error"
		}
		if got != one.want {
			t.Errorf("%s: got %s %v, want %s", one.env, got, err, one.want)
		}
	}
}

// mailServer takes one message. It offers STARTTLS only when asked to.
func mailServer(t *testing.T, offer bool) (string, *x509.CertPool, chan string) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	got := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		in, secure, log := bufio.NewReader(conn), false, ""
		say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
		say("220 ready")
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				got <- log
				return
			}
			if secure {
				log += line
			} else if !strings.HasPrefix(line, "EHLO") && !strings.HasPrefix(line, "STARTTLS") {
				log += "IN THE OPEN " + line
			}
			switch command := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(command, "EHLO"):
				if offer && !secure {
					say("250-hello\r\n250 STARTTLS")
				} else {
					say("250-hello\r\n250 AUTH PLAIN")
				}
			case command == "STARTTLS":
				say("220 go")
				conn = tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}})
				in, secure = bufio.NewReader(conn), true
			case strings.HasPrefix(command, "AUTH"):
				say("235 ok")
			case command == "DATA":
				say("354 go")
				for {
					line, err := in.ReadString('\n')
					if err != nil || line == ".\r\n" {
						break
					}
					log += line
				}
				say("250 ok")
			case command == "QUIT":
				say("221 bye")
				got <- log
				return
			default:
				say("250 ok")
			}
		}
	}()
	return listener.Addr().String(), pool, got
}

func TestStartTLS(t *testing.T) {
	addr, pool, got := mailServer(t, true)
	sender, err := newSMTP("kam@example.test", addr, "", "user", "secret")
	if err != nil {
		t.Fatal(err)
	}
	s := sender.(smtpSender)
	s.roots = pool
	text := "Grüße from a very long line " + strings.Repeat("x", 100) + "\n.\nafter a line with a dot"
	if err := s.Send(context.Background(), Message{To: "casey@example.test", Subject: "Prüfung\r\nBcc: other@example.test", Text: text}); err != nil {
		t.Fatal(err)
	}
	log := <-got
	if strings.Contains(log, "IN THE OPEN") || !strings.Contains(log, "AUTH PLAIN") {
		t.Fatal(log)
	}
	_, raw, _ := strings.Cut(log, "DATA\r\n")
	message, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err, raw)
	}
	subject, _ := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	body, _ := io.ReadAll(quotedprintable.NewReader(message.Body))
	if message.Header.Get("Bcc") != "" || !strings.HasPrefix(subject, "Prüfung") {
		t.Fatal("wrong headers", message.Header)
	}
	if got := strings.ReplaceAll(strings.TrimSuffix(string(body), "\r\nQUIT\r\n"), "\r\n", "\n"); strings.ReplaceAll(got, "\n..\n", "\n.\n") != text {
		t.Fatalf("%q", got)
	}

	// Without the offer, nothing is sent at all.
	addr, pool, got = mailServer(t, false)
	sender, _ = newSMTP("kam@example.test", addr, "", "user", "secret")
	s = sender.(smtpSender)
	s.roots = pool
	if err := s.Send(context.Background(), Message{To: "casey@example.test"}); err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatal(err)
	}
	if log := <-got; log != "" {
		t.Fatal(log)
	}
	if s.Send(context.Background(), Message{To: "casey@example.test>\r\nRCPT TO:<x@example.test"}) == nil {
		t.Fatal("took a wrong address")
	}
}

func TestSES(t *testing.T) {
	refuse := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			FromEmailAddress string
			Destination      struct{ ToAddresses []string }
			Content          struct {
				Simple struct {
					Subject struct{ Data string }
					Body    struct{ Text struct{ Data string } }
				}
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if r.URL.Path != "/v2/email/outbound-emails" || !strings.Contains(r.Header.Get("Authorization"), "/eu-west-1/ses/aws4_request") || body.Destination.ToAddresses[0] != "casey@example.test" || body.Content.Simple.Body.Text.Data != "Hello" {
			t.Error("wrong request", r.URL, r.Header, body)
		}
		if refuse {
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"message":"Email address is not verified."}`)
		}
	}))
	defer server.Close()
	sender, err := newSES("kam@example.test", "eu-west-1", server.URL, "key", "secret", "")
	if err != nil {
		t.Fatal(err)
	}
	message := Message{To: "casey@example.test", Subject: "Hi", Text: "Hello"}
	if err := sender.Send(context.Background(), message); err != nil {
		t.Fatal(err)
	}
	refuse = true
	if err := sender.Send(context.Background(), message); err == nil || !strings.Contains(err.Error(), "not verified") {
		t.Fatal(err)
	}
}
