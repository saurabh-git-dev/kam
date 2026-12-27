package email

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"kam/internal/platform/awssign"
)

type ses struct {
	from, endpoint string
	credentials    awssign.Credentials
	client         http.Client
}

var regionName = regexp.MustCompile("^[a-z0-9-]{3,30}$")

func newSES(from, region, endpoint, key, secret, token string) (Sender, error) {
	if !regionName.MatchString(region) || key == "" || secret == "" {
		return nil, errors.New("set the region, the access key and the secret key")
	}
	if endpoint == "" {
		endpoint = "https://email." + region + ".amazonaws.com"
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || parsed.Scheme != "https" && parsed.Scheme != "http" || parsed.Path != "" || parsed.RawQuery != "" || parsed.User != nil {
		return nil, errors.New("the endpoint must be a service address without a path")
	}
	return &ses{from: from, endpoint: endpoint, credentials: awssign.Credentials{Region: region, Key: key, Secret: secret, Token: token},
		client: http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (s *ses) About() About {
	return About{Provider: "Amazon SES", From: s.from, Server: s.credentials.Region}
}

func (s *ses) Send(ctx context.Context, m Message) error {
	if err := address(m.To); err != nil {
		return err
	}
	type content struct {
		Data    string
		Charset string
	}
	parts := map[string]any{"Text": content{m.Text, "UTF-8"}}
	if m.HTML != "" {
		parts["Html"] = content{m.HTML, "UTF-8"}
	}
	body, err := json.Marshal(map[string]any{
		"FromEmailAddress": m.from(s.from),
		"Destination":      map[string]any{"ToAddresses": []string{m.To}},
		"Content":          map[string]any{"Simple": map[string]any{"Subject": content{m.Subject, "UTF-8"}, "Body": parts}},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint+"/v2/email/outbound-emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	hash := sha256.Sum256(body)
	awssign.Sign(req, "ses", s.credentials, hex.EncodeToString(hash[:]), time.Now().UTC())
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 == 2 {
		return nil
	}
	var reason struct{ Message string }
	_ = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&reason)
	return fmt.Errorf("Amazon SES refused the message with HTTP %d %s", res.StatusCode, reason.Message)
}
