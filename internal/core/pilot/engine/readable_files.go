package engine

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"

	"kam/internal/contracts/points/ai"
)

// What the model can be shown is the smaller of two limits: kam's own, here, and that of the model that answers, from
// the registry. Text is apart: kam reads it itself and hands any model plain text.
const (
	maxPDF   = 2 << 20
	maxPages = 20
	// One answer shows at most this many files, and this many bytes of them, which are 20 MB once they are encoded:
	// Gemini refuses a longer request.
	maxShownFiles = 20
	maxShownBytes = 15_000_000
)

type namedType struct{ mediaType, name string }

// shownKinds are the files kam can show a model, each kind with its media types.
var shownKinds = []struct {
	kind, plural string
	types        []namedType
}{
	{ai.KindImage, "images", []namedType{{"image/png", "PNG"}, {"image/jpeg", "JPEG"}, {"image/gif", "GIF"}, {"image/webp", "WebP"}}},
	{ai.KindFile, "PDFs", []namedType{{"application/pdf", ""}}},
	{ai.KindOffice, "Office files", []namedType{{docx, "Word"}, {pptx, "PowerPoint"}, {xlsx, "Excel"}}},
}

const (
	docx = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	pptx = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	xlsx = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

// shownKind is the kind of block that shows a media type, or empty when kam shows none.
func shownKind(mediaType string) string {
	for _, one := range shownKinds {
		if slices.ContainsFunc(one.types, func(t namedType) bool { return t.mediaType == mediaType }) {
			return one.kind
		}
	}
	return ""
}

// FileType is the media type of a file. kam finds a stored file's type by its first bytes, which for an Office file
// say only that it is an archive, so its name decides between those.
func FileType(name, mediaType string) string {
	if mediaType == "application/zip" {
		switch strings.ToLower(path.Ext(name)) {
		case ".docx":
			return docx
		case ".pptx":
			return pptx
		case ".xlsx":
			return xlsx
		}
	}
	return mediaType
}

// ReadsFile says what read_file does with a file for a model that reads these: "shows" it, "reads" it as text, or
// neither, with the reason in words for the model. It is the one place that knows which files the model can take.
func ReadsFile(reads []ai.ReadableFiles, name, mediaType string, size int64) (how, why string) {
	mediaType = FileType(name, mediaType)
	kind := shownKind(mediaType)
	entry, listed := ai.FindReadable(reads, mediaType)
	switch {
	case kind == "" && IsText(name, mediaType, size):
		return "reads", ""
	case holdsKeys(name):
		return "", "it may hold keys or passwords"
	case size <= 0:
		return "", "it is empty, or its size is not known"
	case kind == "" && isTextType(name, mediaType):
		return "", "larger than can be read here (" + limitText(maxFile) + " at most)"
	case kind == "" || !listed:
		return "", "this model can't read this type of file"
	}
	if limit, ofModel := sizeLimit(kind, entry); size > limit && ofModel {
		return "", "larger than this model reads (" + limitText(limit) + " at most)"
	} else if size > limit {
		return "", "larger than can be read here (" + limitText(limit) + " at most)"
	}
	return "shows", ""
}

// sizeLimit is how many bytes a file of a kind may have to be shown, and whether the model sets that limit.
func sizeLimit(kind string, entry ai.ReadableFiles) (limit int64, ofModel bool) {
	limit = maxShownBytes
	if kind == ai.KindFile {
		limit = maxPDF
	}
	if entry.MaxSize > 0 && entry.MaxSize <= limit {
		return entry.MaxSize, true
	}
	return limit, false
}

// pageLimit is how many pages a PDF may have to be shown.
func pageLimit(reads []ai.ReadableFiles) int {
	if entry, _ := ai.FindReadable(reads, "application/pdf"); entry.MaxPages > 0 {
		return min(maxPages, entry.MaxPages)
	}
	return maxPages
}

// readableHere says in a sentence which files the model can read, with their limits.
func readableHere(reads []ai.ReadableFiles) string {
	can := []string{"text files of up to " + limitText(maxFile)}
	for _, one := range shownKinds {
		for _, entry := range reads {
			var names []string
			found := false
			for _, t := range one.types {
				if slices.Contains(entry.Types, t.mediaType) {
					found = true
					if t.name != "" {
						names = append(names, t.name)
					}
				}
			}
			if !found {
				continue
			}
			text := one.plural
			if len(names) > 0 {
				text += " (" + strings.Join(names, ", ") + ")"
			}
			limit, _ := sizeLimit(one.kind, entry)
			text += " of up to " + limitText(limit)
			if one.kind == ai.KindFile {
				text += fmt.Sprintf(" and %d pages", pageLimit(reads))
			}
			can = append(can, text)
		}
	}
	return "This model can read " + strings.Join(can, ", ") + "."
}

// limitText writes a limit in the unit it was set in: 2 MB for 2<<20 bytes, 7.5 MB for 7,500,000.
func limitText(size int64) string {
	if size%(1<<20) == 0 {
		return strconv.FormatInt(size>>20, 10) + " MB"
	}
	if size < 100_000 {
		return strconv.FormatInt(size, 10) + " bytes"
	}
	return strconv.FormatFloat(float64(size/100_000)/10, 'f', -1, 64) + " MB"
}

// look checks what storage returned against what the upload said it was, because the API refuses a mismatch.
func look(reads []ai.ReadableFiles, name, mediaType string, data []byte) (Media, error) {
	mediaType = FileType(name, mediaType)
	media := Media{Kind: shownKind(mediaType), MediaType: mediaType, Name: name, Data: data}
	switch media.Kind {
	case ai.KindFile:
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return Media{}, inputError("This file is not a PDF that can be read.")
		}
		limit := pageLimit(reads)
		pages, ok := pdfPages(data, limit)
		if !ok {
			return Media{}, inputError("This PDF can't be read here.")
		}
		media.Pages = pages
		if pages > limit {
			return Media{}, inputError(fmt.Sprintf("Only PDFs of up to %d pages can be read.", limit))
		}
	case ai.KindOffice:
		if !isOffice(data) {
			return Media{}, inputError("This file is not an Office file that can be read.")
		}
	default:
		if http.DetectContentType(data) != mediaType {
			return Media{}, inputError("This image can't be read.")
		}
	}
	return media, nil
}

// isOffice tells an Office file from any other archive by the list of its parts, which each one has.
func isOffice(data []byte) bool {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	return err == nil && slices.ContainsFunc(archive.File, func(f *zip.File) bool { return f.Name == "[Content_Types].xml" })
}

// readableBy leaves out the shown files that a model can't read. Another model opened them, when it began the answer
// and this one goes on with it.
func readableBy(reads []ai.ReadableFiles, history []Message) []Message {
	out := slices.Clone(history)
	for i, message := range history {
		if ShowingIn(history[i:i+1]).files == 0 {
			continue
		}
		blocks, _ := ai.Unpack(message.Content) // ShowingIn has read it.
		left := 0
		for j, block := range blocks {
			var kept []ai.Block
			for _, one := range block.Attached {
				if how, _ := ReadsFile(reads, one.Title, one.MediaType, int64(len(one.Data))); how == "shows" {
					kept = append(kept, one)
					continue
				}
				left++
				blocks[j].Text += "\n[A file was here that this model can't read. Tell the person.]"
			}
			blocks[j].Attached = kept
		}
		if left > 0 {
			out[i] = Message{Role: message.Role, Content: pack(blocks...)}
		}
	}
	return out
}

// Showing is how many files an answer shows the model now, and how many bytes they have.
type Showing struct {
	files int
	bytes int64
}

// ShowingIn counts the files that are shown in a conversation.
func ShowingIn(history []Message) Showing {
	var sum Showing
	for _, message := range history {
		blocks, err := ai.Unpack(message.Content)
		if err != nil {
			continue
		}
		for _, block := range blocks {
			for _, one := range block.Attached {
				sum.files, sum.bytes = sum.files+1, sum.bytes+int64(len(one.Data))
			}
		}
	}
	return sum
}

func (s Showing) Add(media []Media) Showing {
	for _, one := range media {
		s.files, s.bytes = s.files+1, s.bytes+int64(len(one.Data))
	}
	return s
}

func (s Showing) Plus(other Showing) Showing {
	return Showing{files: s.files + other.files, bytes: s.bytes + other.bytes}
}

// Over says whether it is more than one answer may hold.
func (s Showing) Over() bool { return s.files > maxShownFiles || s.bytes > maxShownBytes }

// Fits says whether one more file of this size may be shown too.
func (s Showing) Fits(size int64) bool {
	return !s.Plus(Showing{files: 1, bytes: size}).Over()
}
