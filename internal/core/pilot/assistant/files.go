package assistant

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Limits for what the model sees. The API takes images of up to 5 MB once encoded.
const (
	maxImage = 3_750_000
	maxPDF   = 2 << 20
	maxPages = 20
	// MaxAttach is how many files one entry of a suggestion may attach, and MaxCopy the size of each.
	MaxAttach = 10
	MaxCopy   = 50 << 20
)

var imageKinds = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

// Media is an image or a PDF that the model sees with the result of the tool that opened it.
type Media struct {
	// Kind is image or document.
	Kind, MediaType, Name string
	Data                  []byte
	Pages                 int
}

// Weight is about how much reading media costs, in the bytes of text it is like.
func Weight(media []Media) int {
	sum := 0
	for _, one := range media {
		if one.Kind == "image" {
			sum += 15_000
		} else {
			sum += max(1, one.Pages) * 9_000
		}
	}
	return sum
}

func viewable(kind string, size int64) bool {
	return size > 0 && (slices.Contains(imageKinds, kind) && size <= maxImage || kind == "application/pdf" && size <= maxPDF)
}

var pdfPage = regexp.MustCompile(`/Type\s*/Page[^s]`)

// look checks what storage returned against what the upload said it was, because the API refuses a mismatch.
func look(name, kind string, data []byte) (Media, error) {
	if kind == "application/pdf" {
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return Media{}, inputError("This file is not a PDF that can be read.")
		}
		pages := len(pdfPage.FindAll(data, maxPages+1))
		if pages > maxPages {
			return Media{}, inputError(fmt.Sprintf("Only PDFs of up to %d pages can be read.", maxPages))
		}
		return Media{Kind: "document", MediaType: kind, Name: name, Data: data, Pages: pages}, nil
	}
	if http.DetectContentType(data) != kind {
		return Media{}, inputError("This image can't be read.")
	}
	return Media{Kind: "image", MediaType: kind, Name: name, Data: data}, nil
}

// aFile is a file that read_file may open, with where it is.
type aFile struct {
	name, kind, place, project string
	size                       int64
}

// fileFor finds a file on work that the person can read where AI may read files, or in one of their own chats. A
// chat's file never goes into an answer that others read.
func (t Tools) fileFor(ctx context.Context, who Caller, id uuid.UUID) (aFile, error) {
	if t.Sources == nil {
		return aFile{}, ErrNotFound
	}
	file, err := t.Queries.AIFile(ctx, queries.AIFileParams{ID: id, Actor: who.Person})
	if err == nil {
		if !who.allows(file.ProjectKey) || !slices.Contains(who.Files, file.ProjectKey) {
			return aFile{}, ErrNotFound
		}
		return aFile{file.FileName, file.MediaType, fmt.Sprintf("On work item: %s-%d", file.ProjectKey, file.Number), file.ProjectKey, file.SizeBytes}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return aFile{}, err
	}
	if who.Shared {
		return aFile{}, ErrNotFound
	}
	own, err := t.Queries.AIChatFile(ctx, queries.AIChatFileParams{ID: id, Actor: who.Person})
	if errors.Is(err, pgx.ErrNoRows) {
		return aFile{}, ErrNotFound
	}
	return aFile{own.FileName, own.MediaType, "Added by the person to the chat", "", own.SizeBytes}, err
}

// ChatFile is a file that the person added to a question.
type ChatFile struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	MediaType string    `json:"mediaType"`
	Size      int64     `json:"size"`
}

const filesTag = "<files>\n"

var chatFileLine = regexp.MustCompile(`(?m)^- ID ([0-9a-f-]{36}) · (.+) · (\S+) · (\d+) bytes$`)

// WithFiles adds the files of a question to it, after the person's words.
func WithFiles(question Message, files []ChatFile) Message {
	if len(files) == 0 {
		return question
	}
	var parts []part
	_ = json.Unmarshal(question.Content, &parts)
	var out strings.Builder
	out.WriteString(filesTag + "The person added these files to the question. Open them with read_file when the question needs them, and attach them to work by their IDs in a suggestion when asked:\n")
	for _, file := range files {
		kind := file.MediaType
		if kind == "" {
			kind = "unknown"
		}
		fmt.Fprintf(&out, "- ID %s · %s · %s · %d bytes\n", file.ID, file.Name, kind, file.Size)
	}
	out.WriteString("</files>")
	return Message{Role: question.Role, Content: pack(append(parts, part{Type: "text", Text: out.String()})...)}
}

// filesOf reads the files back out of a question, for its reader.
func filesOf(text string) []ChatFile {
	if !strings.HasPrefix(text, filesTag) {
		return nil
	}
	var files []ChatFile
	for _, found := range chatFileLine.FindAllStringSubmatch(text, -1) {
		size, _ := strconv.ParseInt(found[4], 10, 64)
		kind := found[3]
		if kind == "unknown" {
			kind = ""
		}
		files = append(files, ChatFile{ID: uuid.MustParse(found[1]), Name: found[2], MediaType: kind, Size: size})
	}
	return files
}

// FileFrom says where a file to attach is, so the card can show it. Chat is set for a file of the chat, Project and
// Item for one on work.
type FileFrom struct {
	Chat      string `json:"chat,omitempty"`
	Project   string `json:"project,omitempty"`
	Item      string `json:"item,omitempty"`
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
	// Digest is the checksum of the stored bytes, which a copy keeps.
	Digest string `json:"-"`
}

// attachments checks the files that the model wants attached. Each becomes a field that the person can untick.
func (t Tools) attachments(ctx context.Context, who Caller, given []string, optional bool) ([]Field, error) {
	if len(given) > MaxAttach {
		return nil, inputError(fmt.Sprintf("Attach at most %d files to one work item at a time.", MaxAttach))
	}
	var fields []Field
	for _, text := range given {
		id, err := uuid.Parse(strings.TrimSpace(text))
		if err != nil {
			return nil, inputError("Use file IDs from get_item or from the files the person added to this chat.")
		}
		if slices.ContainsFunc(fields, func(f Field) bool { return f.New == id.String() }) {
			continue
		}
		file, err := t.Queries.FileToCopy(ctx, queries.FileToCopyParams{ID: id, Actor: who.Person})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		from := &FileFrom{MediaType: file.MediaType, Size: file.SizeBytes, Digest: file.Sha256}
		switch {
		case file.ProjectKey != "" && (slices.Contains(who.Hidden, file.ProjectKey) || !who.allows(file.ProjectKey)):
			return nil, ErrNotFound
		case file.ProjectKey != "":
			from.Project, from.Item = file.ProjectKey, file.ItemID.String()
		case who.Shared:
			return nil, ErrNotFound
		default:
			from.Chat = uuid.UUID(file.ChatID.Bytes).String()
		}
		if file.SizeBytes > MaxCopy {
			return nil, inputError(fmt.Sprintf("%s is larger than %d MB, so it can't be attached here. Tell the person to attach it themselves.", line(file.FileName), MaxCopy>>20))
		}
		fields = append(fields, Field{Name: "file", New: id.String(), NewText: file.FileName, Optional: optional, File: from})
	}
	return fields, nil
}

// mediaResult is a tool's result with what the model sees beside its text.
func mediaResult(result Result) map[string]any {
	content := []any{map[string]any{"type": "text", "text": result.Text}}
	for _, one := range result.Media {
		block := map[string]any{"type": one.Kind, "source": map[string]any{"type": "base64", "media_type": one.MediaType, "data": base64.StdEncoding.EncodeToString(one.Data)}}
		if one.Kind == "document" {
			block["title"] = one.Name
		}
		content = append(content, block)
	}
	return map[string]any{"type": "tool_result", "tool_use_id": result.Call.ID, "content": content, "is_error": result.Failed}
}

// mediaSize finds the encoded media in a message, which counts as about Weight and not as its own length.
func mediaSize(content json.RawMessage) (encoded, weight int) {
	if !bytes.Contains(content, []byte(`"base64"`)) {
		return 0, 0
	}
	var blocks []struct {
		Content json.RawMessage
	}
	if json.Unmarshal(content, &blocks) != nil {
		return 0, 0
	}
	for _, block := range blocks {
		var inner []struct {
			Type   string
			Source struct{ Data string }
		}
		if json.Unmarshal(block.Content, &inner) != nil {
			continue
		}
		for _, one := range inner {
			if one.Source.Data == "" {
				continue
			}
			encoded += len(one.Source.Data)
			if one.Type == "image" {
				weight += 15_000
			} else {
				weight += len(one.Source.Data) / 20
			}
		}
	}
	return encoded, weight
}
