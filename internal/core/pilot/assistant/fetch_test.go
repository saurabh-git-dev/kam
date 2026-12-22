package assistant

import (
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSaveName(t *testing.T) {
	id := uuid.MustParse("903e0573-9b81-452f-8e75-ff2570f43225")
	safe := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	for name, want := range map[string]string{
		"notes.txt":             "notes.txt",
		"my report (final).pdf": "my-report-final.pdf",
		`..\..\Startup\run.bat`: "run.bat",
		"../../etc/passwd":      "passwd",
		"$(reboot).txt":         "reboot.txt",
		"`id`":                  "id",
		"-rf":                   "rf",
		"...":                   "file-903e0573",
		"":                      "file-903e0573",
		"日本語.png":               "file-903e0573.png",
		"a\nb.txt":              "a-b.txt",
	} {
		got := saveName(name, id)
		if got != want || !safe.MatchString(got) {
			t.Errorf("%q is saved as %q, want %q", name, got, want)
		}
	}
	if got := saveName(strings.Repeat("a", 300)+".txt", id); len(got) > 100 || !strings.HasSuffix(got, ".txt") {
		t.Errorf("a long name is saved as %q", got)
	}
}

func TestMismatch(t *testing.T) {
	for _, tc := range []struct {
		name, kind, head, want string
	}{
		{"notes.txt", "text/plain", "hello", ""},
		{"photo.JPG", "image/jpeg", "\xff\xd8\xff", ""},
		{"tool", "application/octet-stream", "\x7fELF\x02", "The content is a Linux program, which the name does not say. Don't run it."},
		{"tool.exe", "application/octet-stream", "MZ\x90", ""},
		{"photo.png", "application/octet-stream", "MZ\x90", "The name says an image, but the content is a Windows program. Don't run it."},
		{"photo.png", "text/plain", "hello", "The name says an image, but the content is text. Tell the person."},
		{"notes.md", "application/octet-stream", "\x00\x01\x02", "The name says text, but the content is something else. Tell the person."},
		{"book.epub", "application/zip", "PK\x03\x04", ""},
		{"data.bin", "application/octet-stream", "\x00\x01", ""},
	} {
		what, group := content(tc.kind, []byte(tc.head))
		if got := mismatch(tc.name, what, group); !strings.HasPrefix(got, tc.want) || tc.want == "" && got != "" {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
