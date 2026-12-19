package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"

	"kam/internal/platform/support"
)

var slackResponsePath = regexp.MustCompile(`^/(actions|commands)/([A-Z0-9]+)/[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)

func CardResponseURL(raw, team string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "hooks.slack.com" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil
	}
	parts := slackResponsePath.FindStringSubmatch(u.EscapedPath())
	if len(parts) != 3 || parts[2] != team {
		return nil
	}
	return u
}

func ReplaceCard(ctx context.Context, client *http.Client, destination *url.URL, message support.H) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, destination.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return errors.New("Slack did not replace the card")
	}
	return nil
}
