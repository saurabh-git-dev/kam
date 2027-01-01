package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"kam/internal/contracts/points/ai"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Limits for what the model sees. The API takes images of up to 5 MB once encoded.
const (
	maxImage  = 3_750_000
	maxPDF    = 2 << 20
	maxPages  = 20
	MaxAttach = 10
	MaxCopy   = 50 << 20
)

var imageKinds = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

type Media struct {
	Kind, MediaType, Name string
	Data                  []byte
	Pages                 int
}

// Weight is about how much reading media costs, in the bytes of text it is like.
func Weight(media []Media) int {
	sum := 0
	for _, one := range media {
		if one.Kind == ai.KindImage {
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
		return Media{Kind: ai.KindFile, MediaType: kind, Name: name, Data: data, Pages: pages}, nil
	}
	if http.DetectContentType(data) != kind {
		return Media{}, inputError("This image can't be read.")
	}
	return Media{Kind: ai.KindImage, MediaType: kind, Name: name, Data: data}, nil
}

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
	file, err := t.Queries.ItemFile(ctx, queries.ItemFileParams{ID: id, Actor: who.Person})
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
	own, err := t.Queries.OwnSessionFile(ctx, queries.OwnSessionFileParams{ID: id, Actor: who.Person})
	if errors.Is(err, pgx.ErrNoRows) && who.Sent != nil {
		if err := awaitSent(ctx, who.Sent, id); err != nil {
			return aFile{}, err
		}
		own, err = t.Queries.OwnSessionFile(ctx, queries.OwnSessionFileParams{ID: id, Actor: who.Person})
		if errors.Is(err, pgx.ErrNoRows) {
			// It is not what its place said it was, so it was kept only to be attached.
			return aFile{}, errOnlyAttach
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return aFile{}, ErrNotFound
	}
	return aFile{own.FileName, own.MediaType, "Added by the person to the chat", "", own.SizeBytes}, err
}

type SessionFile struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	MediaType string    `json:"mediaType"`
	Size      int64     `json:"size"`
	Missing   bool      `json:"missing,omitempty" doc:"kam does not have the file, so it can't be opened."`
}

const filesTag = "<files>\n"

var chatFileLine = regexp.MustCompile(`(?m)^- ID ([0-9a-f-]{36}) · (.+) · (\S+) · (\d+) bytes$`)

func WithFiles(question Message, files []SessionFile) Message {
	if len(files) == 0 {
		return question
	}
	var blocks []ai.Block
	_ = json.Unmarshal(question.Content, &blocks)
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
	return Message{Role: question.Role, Content: pack(append(blocks, ai.TextBlock(out.String()))...)}
}

func filesOf(text string) []SessionFile {
	if !strings.HasPrefix(text, filesTag) {
		return nil
	}
	var files []SessionFile
	for _, found := range chatFileLine.FindAllStringSubmatch(text, -1) {
		size, _ := strconv.ParseInt(found[4], 10, 64)
		kind := found[3]
		if kind == "unknown" {
			kind = ""
		}
		files = append(files, SessionFile{ID: uuid.MustParse(found[1]), Name: found[2], MediaType: kind, Size: size})
	}
	return files
}

// FileFrom says where a file to attach is, so the card can show it. Session is set for a file of the session, Project
// and Item for one on work.
type FileFrom struct {
	Session   string `json:"session,omitempty"`
	Project   string `json:"project,omitempty"`
	Item      string `json:"item,omitempty"`
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
	// Digest is the checksum of the stored bytes, which a copy keeps.
	Digest string `json:"-"`
}

func (t Tools) attachments(ctx context.Context, who Caller, given []string, optional bool) ([]Field, error) {
	if len(given) > MaxAttach {
		return nil, inputError(fmt.Sprintf("Attach at most %d files to one work item at a time.", MaxAttach))
	}
	var fields []Field
	for _, text := range given {
		id, err := uuid.Parse(strings.TrimSpace(text))
		if err != nil {
			if who.Save != nil {
				return nil, inputError("Use file IDs from get_item, or the ID that an upload answered with.")
			}
			return nil, inputError("Use file IDs from get_item or from the files the person added to this chat.")
		}
		if slices.ContainsFunc(fields, func(f Field) bool { return f.New == id.String() }) {
			continue
		}
		file, err := t.Queries.FileToAttach(ctx, queries.FileToAttachParams{ID: id, Actor: who.Person})
		if errors.Is(err, pgx.ErrNoRows) && who.Sent != nil {
			sent, err := who.Sent.Fetch(ctx, id)
			if err != nil {
				return nil, err
			}
			fields = append(fields, Field{Name: "file", New: id.String(), NewText: sent.Name, Optional: optional, File: &FileFrom{MediaType: sent.Type, Size: sent.Size}})
			continue
		}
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
		case file.Draft:
			// Pilot learns the ID of a draft only from a message that the file came with.
			if who.Save == nil && who.Sent == nil {
				return nil, ErrNotFound
			}
			if who.Save == nil {
				if _, err := who.Sent.Find(ctx, id); err != nil {
					return nil, err
				}
			}
		case who.Shared:
			return nil, ErrNotFound
		default:
			from.Session = uuid.UUID(file.SessionID.Bytes).String()
		}
		if !file.Draft && file.SizeBytes > MaxCopy {
			return nil, inputError(fmt.Sprintf("%s is larger than %d MB, so it can't be attached here. Tell the person to attach it themselves.", line(file.FileName), MaxCopy>>20))
		}
		fields = append(fields, Field{Name: "file", New: id.String(), NewText: file.FileName, Optional: optional, File: from})
	}
	return fields, nil
}

// attached are the images and PDFs that a result shows the model beside its text.
func attached(media []Media) []ai.Block {
	blocks := make([]ai.Block, 0, len(media))
	for _, one := range media {
		blocks = append(blocks, ai.Block{Kind: one.Kind, MediaType: one.MediaType, Title: one.Name, Data: one.Data})
	}
	return blocks
}
