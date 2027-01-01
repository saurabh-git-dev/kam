package slack

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"kam/internal/contracts/points/pilot"
	kit "kam/internal/libs/slack"
)

func TestPilotFiles(t *testing.T) {
	var event struct{ Files []slackFile }
	if err := json.Unmarshal([]byte(`{"files":[{"id":"F0001","name":"image.png","size":134000,"mode":"hosted","mimetype":"image/png"},
 {"id":"F0002","title":"Plan","size":9,"mode":"hosted","mimetype":"application/pdf"},{"id":"F0003","mode":"tombstone"},{"id":"no ID","name":"x"}]}`), &event); err != nil {
		t.Fatal(err)
	}
	want := []pilot.File{{Key: "F0001", Name: "image.png", MediaType: "image/png", Size: 134000}, {Key: "F0002", Name: "Plan", MediaType: "application/pdf", Size: 9}, {Key: "F0003", Gone: true}}
	if got := pilotFiles(event.Files); !reflect.DeepEqual(got, want) {
		t.Errorf("the files of a message: %+v", got)
	}
	many := make([]slackFile, slackFileLimit+3)
	for i := range many {
		many[i].ID = fmt.Sprintf("F%04d", i)
	}
	if got := pilotFiles(many); len(got) != slackFileLimit {
		t.Errorf("%d files of one message", len(got))
	}
}

func TestOpenPilotFile(t *testing.T) {
	before := kit.Client
	t.Cleanup(func() { kit.Client = before })
	kit.Client = &http.Client{Transport: fakeSlack(func(req *http.Request) (*http.Response, error) {
		kind, body := "application/json", `{"ok":false,"error":"missing_scope"}`
		switch {
		case req.URL.Host == "files.slack.com":
			kind, body = "image/png", "\x89PNG picture"
		case req.URL.Query().Get("file") == "F0001":
			body = `{"ok":true,"file":{"id":"F0001","mode":"hosted","mimetype":"image/png","url_private_download":"https://files.slack.com/files-pri/T1-F0001/image.png"}}`
		case req.URL.Query().Get("file") == "F0002":
			body = `{"ok":false,"error":"file_deleted"}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	reader := workspaceReader{token: "xoxb-test"}
	file, err := reader.pilotFile(t.Context(), "F0001")
	if err != nil || file.Content == nil {
		t.Fatalf("a file opens: %v %+v", err, file)
	}
	defer file.Content.Close()
	if content, err := io.ReadAll(file.Content); err != nil || string(content) != "\x89PNG picture" {
		t.Errorf("its content: %q %v", content, err)
	}
	if file, err := reader.pilotFile(t.Context(), "F0002"); err != nil || !file.Gone || file.Content != nil {
		t.Errorf("a deleted file is gone: %v %+v", err, file)
	}
	if file, err := reader.pilotFile(t.Context(), "F0003"); err != nil || !file.NotAllowed || file.Content != nil {
		t.Errorf("without the scope kam may read no files: %v %+v", err, file)
	}
}
