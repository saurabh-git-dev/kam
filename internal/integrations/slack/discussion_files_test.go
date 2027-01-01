package slack

import (
	"io"
	"net/http"
	"strings"
	"testing"

	kit "kam/internal/libs/slack"
)

// A file of a message is opened with the bot token, or is gone, or Slack asks to wait.
func TestMessageFile(t *testing.T) {
	busy := false
	before := kit.Client
	t.Cleanup(func() { kit.Client = before })
	kit.Client = &http.Client{Transport: fakeSlack(func(req *http.Request) (*http.Response, error) {
		status, kind, body := http.StatusOK, "application/json", `{"ok":false,"error":"file_not_found"}`
		switch {
		case busy:
			status = http.StatusTooManyRequests
		case req.URL.Host == "files.slack.com" && req.Header.Get("Authorization") == "Bearer xoxb-test":
			kind, body = "application/pdf", "%PDF-1.7 plan"
		case req.URL.Host == "files.slack.com":
			kind, body = "text/html", "<html>Sign in</html>"
		case req.URL.Query().Get("file") == "F0001":
			body = `{"ok":true,"file":{"id":"F0001","mode":"hosted","mimetype":"application/pdf","url_private_download":"https://files.slack.com/files-pri/T1-F0001/plan.pdf"}}`
		case req.URL.Query().Get("file") == "F0002":
			body = `{"ok":true,"file":{"id":"F0002","mode":"tombstone"}}`
		case req.URL.Query().Get("file") == "F0003":
			body = `{"ok":true,"file":{"id":"F0003","mode":"external","url_private":"https://files.slack.com/board"}}`
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	reader := workspaceReader{team: "T1", bot: "BKAM", token: "xoxb-test"}

	file, err := reader.file(t.Context(), "F0001")
	if err != nil || file.Content == nil {
		t.Fatalf("a file opens: %v %+v", err, file)
	}
	defer file.Content.Close()
	if content, err := io.ReadAll(file.Content); err != nil || string(content) != "%PDF-1.7 plan" {
		t.Fatalf("its content: %q %v", content, err)
	}
	for _, id := range []string{"F0002", "F0003", "F0404"} {
		if file, err := reader.file(t.Context(), id); err != nil || !file.Gone || file.Content != nil {
			t.Errorf("%s has nothing in Slack: %v %+v", id, err, file)
		}
	}
	if file, err := (workspaceReader{token: "expired"}).file(t.Context(), "F0001"); err == nil {
		t.Errorf("Slack's sign-in page is not the file: %+v", file)
	}
	busy = true
	if file, err := reader.file(t.Context(), "F0001"); err != nil || file.Wait != slackWait || file.Gone || file.Content != nil {
		t.Errorf("Slack asks to wait: %v %+v", err, file)
	}
}
