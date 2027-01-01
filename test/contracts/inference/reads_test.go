package golden

import (
	"testing"

	"kam/internal/core/pilot/engine"
)

// What Pilot shows each default model follows from what its provider says it reads.
func TestDefaultModelsRead(t *testing.T) {
	const docx = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	for _, one := range []struct {
		provider, name, kind string
		size                 int64
		how                  string
	}{
		{"anthropic", "a.gif", "image/gif", 7_500_000, "shows"}, {"anthropic", "a.gif", "image/gif", 7_500_001, ""},
		{"anthropic", "a.pdf", "application/pdf", 1_000_000, "shows"}, {"anthropic", "a.docx", docx, 10, ""},
		{"openai", "a.gif", "image/gif", 15_000_000, "shows"}, {"openai", "a.gif", "image/gif", 15_700_001, ""},
		{"openai", "a.pdf", "application/pdf", 1_000_000, "shows"}, {"openai", "a.docx", docx, 10_000_000, "shows"},
		{"gemini", "a.webp", "image/webp", 15_000_000, "shows"}, {"gemini", "a.gif", "image/gif", 10, ""},
		{"gemini", "a.pdf", "application/pdf", 1_000_000, "shows"}, {"gemini", "a.docx", docx, 10, ""},
	} {
		for _, m := range model(engine.Provider{Kind: one.provider}).Defaults() {
			if how, why := engine.ReadsFile(m.Reads, one.name, one.kind, one.size); how != one.how {
				t.Errorf("%s with %s of %d bytes: %q (%s), want %q", m.ID, one.name, one.size, how, why, one.how)
			}
		}
	}
}
