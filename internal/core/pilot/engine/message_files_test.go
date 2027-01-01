package engine

import (
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/ai"

	"github.com/google/uuid"
)

const (
	pictureID = "3f2a9c1e-0000-4000-8000-000000000001"
	videoID   = "c47e0b19-0000-4000-8000-000000000002"
)

func sentWith() []MessageFile {
	return []MessageFile{{Key: "F1", Name: "image.png", Type: "image/png", Size: 134 << 10, ID: pictureID},
		{Key: "F2", Name: "error.log", Type: "text/plain", Size: 42 << 10, ID: videoID},
		{Key: "F3", Name: "demo.mp4", Type: "video/mp4", Size: 38 << 20, ID: videoID},
		{Key: "F4", Name: "build.zip", Type: "application/zip", Size: 120_000_000, Left: LeftTooLarge},
		{Key: "F5", Name: "notes.pdf", Left: LeftGone}}
}

func TestWithMessageFiles(t *testing.T) {
	parts, err := ai.Unpack(WithMessageFiles(Said("Create an item"), sentWith(), "Slack", claudeReads()).Content)
	if err != nil || len(parts) != 2 || parts[0].Text != "Create an item" {
		t.Fatalf("the list should be a block of its own: %+v %v", parts, err)
	}
	for _, want := range []string{"<files>\nThe person sent these files with the message in Slack.", "attach them there by their IDs, unless the person says not to",
		"\n- ID " + pictureID + " · image.png · image/png · 134 KB · read_file shows it\n", "· error.log · text/plain · 42 KB · read_file reads it\n",
		"· demo.mp4 · video/mp4 · 38.0 MB · can be attached, but not read: this model can't read this type of file\n", "\n- build.zip · application/zip · 114.4 MB · too large to attach here (100 MB at most), tell the person\n",
		"\n- notes.pdf · not available in Slack any more, tell the person\n</files>"} {
		if !strings.Contains(parts[1].Text, want) {
			t.Errorf("%q is missing in:\n%s", want, parts[1].Text)
		}
	}
	// With nothing to attach, the model is not told to.
	if text := TextOf(WithMessageFiles(Said("Hi"), sentWith()[3:], "Slack", nil)); strings.Contains(text, "attach them there") {
		t.Errorf("files kam leaves out can't be attached:\n%s", text)
	}
	if message := WithMessageFiles(Said("Hi"), nil, "Slack", nil); TextOf(message) != "Hi" {
		t.Errorf("a message without files: %s", message.Content)
	}
}

// A message shows its words and the files kept with it, whether an answer took it alone or with a later one.
func TestShowMessageFiles(t *testing.T) {
	now := time.Now()
	files := sentWith()
	said := WithMessageFiles(Said("first"), files, "Slack", nil)
	asked := WithMessageFiles(Question("second", now, "Jordan", nil, nil, nil, "", nil), files[:1], "Slack", nil)
	uploaded := WithFiles(Question("older", now, "Jordan", nil, nil, nil, "", nil), []SessionFile{{Name: "old.png", MediaType: "image/png", Size: 5}}, nil)
	shown, err := Show([]Message{said, asked, uploaded}, []string{"", "", ""}, []time.Time{now, now, now}, [][]MessageFile{files, files[:1], nil})
	if err != nil || len(shown) != 3 {
		t.Fatalf("%+v %v", shown, err)
	}
	for i, want := range []struct {
		text  string
		files int
	}{{"first", 5}, {"second", 1}, {"older", 1}} {
		if shown[i].Parts[0].Text != want.text || len(shown[i].Files) != want.files {
			t.Errorf("message %d: %+v", i, shown[i])
		}
	}
	if got := shown[0].Files; got[0].ID.String() != pictureID || got[0].Missing || !got[3].Missing || got[4].Name != "notes.pdf" {
		t.Errorf("the files of a message: %+v", got)
	}
	if text := Transcript([]Message{said, asked}); !strings.Contains(text, "Person: first") || !strings.Contains(text, "Person: second") || strings.Contains(text, "<files>") {
		t.Errorf("the transcript should hold the person's words alone:\n%s", text)
	}
}

// Another model may answer the next question, so the list says what that one can do with the files.
func TestListFilesForAnotherModel(t *testing.T) {
	now := time.Now()
	files := sentWith()
	upload := []SessionFile{{ID: uuid.MustParse(pictureID), Name: "shot · one.png", MediaType: "image/png", Size: 5}}
	kept := []MessageFile{{ID: pictureID, Name: "shot · one.png", Type: "image/png", Size: 5}}
	question := Question("look", now, "Jordan", nil, nil, nil, "", nil)
	for name, one := range map[string]struct {
		saved, want Message
		files       []MessageFile
	}{
		"a surface": {WithMessageFiles(question, files, "Slack", nil), WithMessageFiles(question, files, "Slack", claudeReads()), files},
		"a chat":    {WithFiles(question, upload, nil), WithFiles(question, upload, claudeReads()), kept},
		"no files":  {question, question, nil},
	} {
		if got := ListFiles(one.saved, one.files, "Slack", claudeReads()); string(got.Content) != string(one.want.Content) {
			t.Errorf("%s: %s", name, got.Content)
		}
	}
	text := TextOf(WithFiles(question, upload, claudeReads()))
	if !strings.Contains(text, "· 5 bytes · read_file shows it\n") {
		t.Errorf("the list does not say what read_file does:\n%s", text)
	}
	if parts, _ := ai.Unpack(WithFiles(question, upload, nil).Content); len(filesOf(parts[2].Text)) != 1 {
		t.Error("the files can't be read back from their list")
	}
}
