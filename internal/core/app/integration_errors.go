package app

import (
	"context"
	"errors"
	"log"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/core/app/queries"
	"kam/internal/platform/support"
)

var addressInText = regexp.MustCompile(`(https?://[^\s/"'?#]+)[^\s"']*`)

// ErrorText is what an admin may read about an error. Addresses can hold secrets, so only their host stays.
func ErrorText(err error) string {
	text := err.Error()
	if request, ok := errors.AsType[*url.Error](err); ok {
		text = request.Err.Error()
		if at, wrong := url.Parse(request.URL); wrong == nil && at.Host != "" {
			text = at.Host + ": " + text
		}
	}
	text = strings.ToValidUTF8(strings.ReplaceAll(text, "\x00", ""), "")
	text = strings.TrimSpace(addressInText.ReplaceAllString(support.ScrubSecrets(text), "$1"))
	if utf8.RuneCountInString(text) > 500 {
		text = support.Cut(text, 500)
	}
	return text
}

// NoteError keeps the last error of an integration for its settings page. Doing says what kam tried, such as "Sending a message".
func (s *App) NoteError(ctx context.Context, integration, doing string, err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	save, done := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer done()
	if err := s.Shared().NoteIntegrationError(save, queries.NoteIntegrationErrorParams{Integration: integration, Doing: doing, Message: ErrorText(err)}); err != nil {
		log.Printf("The error of an integration could not be saved: %v", err)
	}
}
