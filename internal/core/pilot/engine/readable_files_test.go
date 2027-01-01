package engine

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"kam/internal/contracts/points/ai"
)

var pictures = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

// claudeReads, gptReads and geminiReads are shaped as the defaults of those providers.
func claudeReads() []ai.ReadableFiles {
	return []ai.ReadableFiles{{Types: pictures, MaxSize: 7_500_000}, {Types: []string{"application/pdf"}, MaxPages: 600}}
}

func gptReads() []ai.ReadableFiles {
	return []ai.ReadableFiles{{Types: pictures, MaxSize: 15_700_000}, {Types: []string{"application/pdf"}, MaxSize: 50_000_000}, {Types: []string{docx, pptx, xlsx}, MaxSize: 50_000_000}}
}

func geminiReads() []ai.ReadableFiles {
	return []ai.ReadableFiles{{Types: []string{"image/png", "image/jpeg", "image/webp"}}, {Types: []string{"application/pdf"}, MaxSize: 50_000_000, MaxPages: 1000}}
}

const tooLarge = "larger than this model reads "

func TestReadsFile(t *testing.T) {
	claude, gpt, google := claudeReads(), gptReads(), geminiReads()
	const otherType = "this model can't read this type of file"
	for _, one := range []struct {
		model      string
		reads      []ai.ReadableFiles
		name, kind string
		size       int64
		how, why   string
	}{
		{"claude", claude, "a.png", "image/png", 7_500_000, "shows", ""},
		{"claude", claude, "a.png", "image/png", 7_500_001, "", tooLarge + "(7.5 MB at most)"},
		{"claude", claude, "a.pdf", "application/pdf", maxPDF, "shows", ""},
		{"claude", claude, "a.pdf", "application/pdf", maxPDF + 1, "", "larger than can be read here (2 MB at most)"},
		{"claude", claude, "a.docx", docx, 10, "", otherType},
		{"claude", claude, "a.heic", "image/heic", 10, "", otherType},
		{"claude", claude, "a.png", "image/png", 0, "", "it is empty, or its size is not known"},
		{"gpt", gpt, "a.gif", "image/gif", 15_000_000, "shows", ""},
		{"gpt", gpt, "a.gif", "image/gif", 15_000_001, "", "larger than can be read here (15 MB at most)"},
		{"gpt", gpt, "a.docx", docx, 15_000_000, "shows", ""},
		// kam stores an Office file as the archive that it is.
		{"gpt", gpt, "Plan.XLSX", "application/zip", 10, "shows", ""},
		{"gpt", gpt, "a.zip", "application/zip", 10, "", otherType},
		{"gpt", gpt, "a.pdf", "application/pdf", maxPDF + 1, "", "larger than can be read here (2 MB at most)"},
		{"gemini", google, "a.webp", "image/webp", 15_000_000, "shows", ""},
		{"gemini", google, "a.gif", "image/gif", 10, "", otherType},
		{"gemini", google, "a.pptx", "application/zip", 10, "", otherType},
		{"text only", nil, "a.png", "image/png", 10, "", otherType},
		{"text only", nil, "a.pdf", "application/pdf", 10, "", otherType},
		{"text only", nil, "a.log", "text/plain", maxFile, "reads", ""},
		{"text only", nil, "a.log", "text/plain", maxFile + 1, "", "larger than can be read here (1 MB at most)"},
		{"text only", nil, "main.go", "application/octet-stream", 10, "reads", ""},
		{"text only", nil, ".env", "text/plain", 10, "", "it may hold keys or passwords"},
		{"small", []ai.ReadableFiles{{Types: []string{"application/pdf"}, MaxSize: 1_000_000}}, "a.pdf", "application/pdf", 1_000_001, "", tooLarge + "(1 MB at most)"},
	} {
		if how, why := ReadsFile(one.reads, one.name, one.kind, one.size); how != one.how || why != one.why {
			t.Errorf("%s, %s (%s, %d bytes): %q %q, want %q %q", one.model, one.name, one.kind, one.size, how, why, one.how, one.why)
		}
	}
}

func TestReadableHere(t *testing.T) {
	for _, one := range []struct {
		reads []ai.ReadableFiles
		want  string
	}{
		{nil, "This model can read text files of up to 1 MB."},
		{claudeReads(), "This model can read text files of up to 1 MB, images (PNG, JPEG, GIF, WebP) of up to 7.5 MB, PDFs of up to 2 MB and 20 pages."},
		{gptReads(), "This model can read text files of up to 1 MB, images (PNG, JPEG, GIF, WebP) of up to 15 MB, PDFs of up to 2 MB and 20 pages, Office files (Word, PowerPoint, Excel) of up to 15 MB."},
	} {
		if got := readableHere(one.reads); got != one.want {
			t.Errorf("got  %s\nwant %s", got, one.want)
		}
	}
}

func TestLookChecksAnOfficeFile(t *testing.T) {
	archive := func(names ...string) []byte {
		var out bytes.Buffer
		w := zip.NewWriter(&out)
		for _, name := range names {
			if _, err := w.Create(name); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	media, err := look(nil, "Plan.docx", "application/zip", archive("[Content_Types].xml", "word/document.xml"))
	if err != nil || media.Kind != ai.KindOffice || media.MediaType != docx || media.Name != "Plan.docx" {
		t.Errorf("%+v %v", media, err)
	}
	if _, err := look(nil, "Plan.docx", "application/zip", archive("notes.txt")); err == nil {
		t.Error("another archive passed as an Office file")
	}
	if weight := Weight([]Media{{Kind: ai.KindOffice, Data: make([]byte, 500)}}); weight != 500 {
		t.Errorf("an Office file weighs %d", weight)
	}
}

// The smaller of the two limits on pages counts.
func TestPageLimit(t *testing.T) {
	pdf := []byte("%PDF-1.4\n" + strings.Repeat("<</Type /Page >>\n", 6))
	if media, err := look(claudeReads(), "a.pdf", "application/pdf", pdf); err != nil || media.Pages != 6 {
		t.Errorf("%+v %v", media, err)
	}
	five := []ai.ReadableFiles{{Types: []string{"application/pdf"}, MaxPages: 5}}
	if _, err := look(five, "a.pdf", "application/pdf", pdf); err == nil || !strings.Contains(err.Error(), "up to 5 pages") {
		t.Errorf("six pages for a model that reads five: %v", err)
	}
	if _, err := look(claudeReads(), "a.pdf", "application/pdf", append(pdf, "<</Encrypt 9 0 R>>"...)); err == nil || err.Error() != "This PDF can't be read here." {
		t.Errorf("a locked PDF: %v", err)
	}
}

// One answer holds so many files and so many bytes, whichever is reached first.
func TestShowing(t *testing.T) {
	media := func(files, size int) []Media {
		list := make([]Media, files)
		for i := range list {
			list[i] = Media{Kind: ai.KindImage, Data: make([]byte, size)}
		}
		return list
	}
	var full Showing
	if full = full.Add(media(maxShownFiles, 1)); full.Over() || full.Fits(1) {
		t.Errorf("%+v holds as many files as an answer may", full)
	}
	if !full.Add(media(1, 1)).Over() {
		t.Error("one file more is over")
	}
	heavy := Showing{}.Add(media(2, maxShownBytes/2))
	if heavy.Over() || heavy.Fits(1) || !heavy.Plus(Showing{bytes: 1}).Over() {
		t.Errorf("%+v holds as many bytes as an answer may", heavy)
	}
	send, keep := Results([]Result{{Call: Call{ID: "a"}, Media: media(2, 10)}, {Call: Call{ID: "b"}, Text: "text"}})
	if got := ShowingIn([]Message{Said("Hi"), send}); got != (Showing{files: 2, bytes: 20}) {
		t.Errorf("counted %+v", got)
	}
	if got := ShowingIn([]Message{keep}); got != (Showing{}) {
		t.Errorf("a saved chat shows %+v", got)
	}
}

// A model that goes on with the answer of another is not sent a file that only the other one reads.
func TestReadableBy(t *testing.T) {
	history := []Message{Said("Hi"), {Role: "user", Content: pack(ai.Block{Kind: ai.KindResult, ID: "c1", Text: "Two files", Attached: []ai.Block{
		{Kind: ai.KindOffice, MediaType: docx, Title: "a.docx", Data: []byte("w")}, {Kind: ai.KindImage, MediaType: "image/png", Title: "a.png", Data: []byte("p")}}})}}
	before := string(history[1].Content)
	if got := readableBy(gptReads(), history); string(got[1].Content) != before {
		t.Errorf("the model that reads both got %s", got[1].Content)
	}
	got := readableBy(claudeReads(), history)
	blocks, err := ai.Unpack(got[1].Content)
	if err != nil || len(blocks[0].Attached) != 1 || blocks[0].Attached[0].Title != "a.png" || !strings.Contains(blocks[0].Text, "A file was here") {
		t.Errorf("the model that reads images got %+v, %v", blocks, err)
	}
	if string(got[0].Content) != string(history[0].Content) || string(history[1].Content) != before {
		t.Error("something else changed")
	}
}
