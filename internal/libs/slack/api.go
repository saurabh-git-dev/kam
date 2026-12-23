package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"
	"time"

	"kam/internal/platform/support"
)

var Client = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

var (
	MemberID = regexp.MustCompile(`^[UW][A-Z0-9]{3,31}$`)
	DMID     = regexp.MustCompile(`^D[A-Z0-9]{3,31}$`)
)

var (
	ErrBotToken = errors.New("Slack did not verify a workspace bot token")
	ErrMember   = errors.New("Slack member is unavailable in the connected workspace")
)

type APIResult struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	Metadata struct {
		// Slack names the field it refused, such as "[ERROR] must be less than 76 characters [json-pointer:/blocks/4/elements/0/text]".
		Messages []string `json:"messages"`
	} `json:"response_metadata"`
}

type APIError string

func (err APIError) Error() string { return string(err) }

func Call(ctx context.Context, client *http.Client, token, method, path string, payload, output any) error {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://slack.com/api/"+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return send(client, req, path, output)
}

// SetAppIcon gives an app its icon, a PNG of 512 to 2000 pixels. The token is one of the app's settings, not the bot's.
func SetAppIcon(ctx context.Context, client *http.Client, token, appID string, icon []byte) error {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("app_id", appID); err != nil {
		return err
	}
	file, err := form.CreateFormFile("file", "icon.png")
	if err != nil {
		return err
	}
	if _, err := file.Write(icon); err != nil {
		return err
	}
	if err := form.Close(); err != nil {
		return err
	}
	const path = "apps.icon.set"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://slack.com/api/"+path, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return send(client, req, path, nil)
}

func send(client *http.Client, req *http.Request, path string, output any) error {
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusTooManyRequests {
		return APIError("ratelimited")
	}
	if response.StatusCode != http.StatusOK {
		return errors.New("Slack linking API request failed")
	}
	var raw json.RawMessage
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&raw); err != nil {
		return err
	}
	var status APIResult
	if err := json.Unmarshal(raw, &status); err != nil {
		return err
	}
	if !status.OK {
		if len(status.Metadata.Messages) > 0 {
			log.Printf("Slack refused %s with %s: %s", path, status.Error, strings.Join(status.Metadata.Messages, "; "))
		}
		return APIError(status.Error)
	}
	if output != nil {
		return json.Unmarshal(raw, output)
	}
	return nil
}

type BotIdentity struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	TeamID   string `json:"team_id"`
	TeamName string `json:"team"`
	BotID    string `json:"bot_id"`
}

func CheckBot(ctx context.Context, client *http.Client, token string) (BotIdentity, error) {
	var identity BotIdentity
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://slack.com/api/auth.test", nil)
	if err != nil {
		return identity, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(req)
	if err != nil {
		return identity, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return identity, errors.New("Slack auth.test was unavailable")
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 32<<10)).Decode(&identity); err != nil {
		return identity, err
	}
	if !identity.OK {
		switch identity.Error {
		case "invalid_auth", "not_authed", "token_expired", "token_revoked", "account_inactive":
			return identity, ErrBotToken
		default:
			return identity, errors.New("Slack could not verify the bot token")
		}
	}
	if identity.TeamID == "" || identity.TeamName == "" || identity.BotID == "" {
		return identity, ErrBotToken
	}
	return identity, nil
}

func SendDM(ctx context.Context, client *http.Client, token, member string, message support.H) error {
	_, _, err := PostDM(ctx, client, token, member, message)
	return err
}

func PostDM(ctx context.Context, client *http.Client, token, member string, message support.H) (string, string, error) {
	var dm struct{ Channel struct{ ID string } }
	if err := Call(ctx, client, token, http.MethodPost, "conversations.open", support.H{"users": member}, &dm); err != nil {
		return "", "", err
	}
	if !DMID.MatchString(dm.Channel.ID) {
		return "", "", errors.New("Slack did not return a direct message channel")
	}
	message["channel"] = dm.Channel.ID
	var posted struct {
		TS string `json:"ts"`
	}
	err := Call(ctx, client, token, http.MethodPost, "chat.postMessage", message, &posted)
	return dm.Channel.ID, posted.TS, err
}

func RateLimited(err error) bool {
	var refused APIError
	return errors.As(err, &refused) && refused == "ratelimited"
}

func RecipientGone(err error) bool {
	var apiErr APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr {
	case "user_not_found", "user_disabled", "cannot_dm_bot", "users_not_found", "messages_tab_disabled", "is_archived":
		return true
	}
	return false
}
