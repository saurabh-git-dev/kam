package pilot

import (
	"testing"

	aipoint "kam/internal/contracts/points/ai"
	"kam/internal/core/ai"
)

// What is fetched before anything asks for it depends on all the models that are turned on, and never on which answers.
func TestFetchesAhead(t *testing.T) {
	const word = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	claude := ai.Available{Name: "Claude", Reads: []aipoint.ReadableFiles{{Types: []string{"image/png"}, MaxSize: 7_500_000}, {Types: []string{"application/pdf"}, MaxPages: 600}}}
	gpt := ai.Available{Name: "GPT", Reads: []aipoint.ReadableFiles{{Types: []string{"image/png"}, MaxSize: 15_700_000}, {Types: []string{word}, MaxSize: 50_000_000}}}
	google := ai.Available{Name: "Gemini", Reads: []aipoint.ReadableFiles{{Types: []string{"image/png"}}}}
	textOnly := ai.Available{Name: "Text only"}
	all := []ai.Available{textOnly, claude, gpt, google}
	for _, one := range []struct {
		what       string
		models     []ai.Available
		name, kind string
		size       int64
		want       bool
	}{
		{"text, without a model", nil, "a.log", "text/plain", 10, true},
		{"longer text", all, "a.log", "text/plain", 1<<20 + 1, false},
		{"a picture, without a model", nil, "a.png", "image/png", 10, false},
		{"a picture, for text only", []ai.Available{textOnly}, "a.png", "image/png", 10, false},
		{"a picture", []ai.Available{textOnly, claude}, "a.png", "image/png", 7_500_000, true},
		{"a picture too large for Claude", []ai.Available{claude}, "a.png", "image/png", 7_500_001, false},
		{"the same picture with GPT on too", []ai.Available{claude, gpt}, "a.png", "image/png", 7_500_001, true},
		{"a picture no limit is stated for", []ai.Available{google}, "a.png", "image/png", 20_000_000, true},
		{"more than is fetched ahead", all, "a.png", "image/png", 20_000_001, false},
		{"a GIF for Gemini", []ai.Available{google}, "a.gif", "image/gif", 10, false},
		{"a PDF larger than kam shows", []ai.Available{claude}, "a.pdf", "application/pdf", 9_000_000, true},
		{"a Word file as it is stored", []ai.Available{gpt}, "a.docx", "application/zip", 10, true},
		{"a Word file for Claude", []ai.Available{claude}, "a.docx", "application/zip", 10, false},
		{"an archive", all, "a.zip", "application/zip", 10, false},
		{"a file of unknown size", all, "a.png", "image/png", 0, false},
		{"a video", all, "a.mp4", "video/mp4", 10, false},
	} {
		if got := fetchesAhead(one.models, one.name, one.kind, one.size); got != one.want {
			t.Errorf("%s: %v", one.what, got)
		}
	}
}
