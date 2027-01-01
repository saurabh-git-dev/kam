package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"kam/internal/contracts/points/ai"

	"github.com/google/uuid"
)

// MessageFile is a file that came with a message of the person, as kam keeps it with the message.
type MessageFile struct {
	// Key names the file in the place the message came from. It is empty for an upload to the web chat.
	Key  string `json:"key"`
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
	// ID is the file's in kam, chosen before the file is fetched.
	ID string `json:"id"`
	// Left is why kam leaves the file out, or empty.
	Left string `json:"left"`
}

// Why kam leaves a file of a message out.
const (
	LeftTooLarge   = "too_large"
	LeftGone       = "gone"
	LeftSecret     = "secret"
	LeftNotAllowed = "not_allowed"
	LeftOff        = "off"
	LeftFailed     = "failed"
)

// MaxMessageFile is the largest file of a message that kam fetches.
const MaxMessageFile = 100_000_000

// SentFiles are the files that came with the person's messages from a place outside kam, by the ID kam chose for each.
// Their errors say in words for the model why a file can't be used.
type SentFiles interface {
	Find(ctx context.Context, id uuid.UUID) (MessageFile, error)
	// Fetch finds a file and starts to fetch it, unless kam has it or fetches it already.
	Fetch(ctx context.Context, id uuid.UUID) (MessageFile, error)
	// Wait returns once kam has the file.
	Wait(ctx context.Context, id uuid.UUID) error
}

// whatReadFileDoes says in a list of files what the model that answers can do with one.
func whatReadFileDoes(reads []ai.ReadableFiles, name, mediaType string, size int64) string {
	how, why := ReadsFile(reads, name, mediaType, size)
	if how == "" {
		return "can be attached, but not read: " + why
	}
	return "read_file " + how + " it"
}

// FileProblem is an error that says to the model why it can't use a file.
func FileProblem(words string) error { return inputError(words) }

const errOnlyAttach = inputError("This file can be attached, but not read.")

// awaitSent returns once kam has a file of a message that the model can read. Any other is not fetched.
func awaitSent(ctx context.Context, who Caller, id uuid.UUID) error {
	file, err := who.Sent.Find(ctx, id)
	if err != nil {
		return err
	}
	if file.Left == "" {
		if how, why := ReadsFile(who.Reads, file.Name, file.Type, file.Size); how == "" {
			return inputError("This file can be attached, but not read: " + why + ". " + readableHere(who.Reads))
		}
	}
	if _, err := who.Sent.Fetch(ctx, id); err != nil {
		return err
	}
	return who.Sent.Wait(ctx, id)
}

// WhyLeft says why kam leaves a file of a message from place out.
func WhyLeft(reason, place string) string {
	switch reason {
	case LeftTooLarge:
		return fmt.Sprintf("too large to attach here (%d MB at most)", MaxMessageFile/1_000_000)
	case LeftGone:
		return "not available in " + place + " any more"
	case LeftSecret:
		return "left out, because it seems to contain a password or key"
	case LeftNotAllowed:
		return "not fetched, because an admin has not allowed reading files in " + place + " yet, under Workspace Settings → Integrations → " + place
	case LeftOff:
		return "not fetched, because no file storage is set up"
	}
	return "could not be fetched from " + place + ", the person can send it again"
}

// ListFiles writes the list of a message's files again, as they are now and for a model that reads these: another
// model may have been asked when the message was saved.
func ListFiles(message Message, files []MessageFile, place string, reads []ai.ReadableFiles) Message {
	if len(files) == 0 {
		return message
	}
	blocks, err := ai.Unpack(message.Content)
	if err != nil {
		return message
	}
	if last := len(blocks) - 1; last > 0 && strings.HasPrefix(blocks[last].Text, filesTag) {
		message.Content = pack(blocks[:last]...)
	}
	if files[0].Key == "" {
		return WithFiles(message, ShownFiles(files), reads)
	}
	return WithMessageFiles(message, files, place, reads)
}

// WithMessageFiles adds the list of the files that came with a message from place, for the model only, which reads
// these. They go with what the message leads to by default, unlike the files of the web chat, which the person asks to attach.
func WithMessageFiles(message Message, files []MessageFile, place string, reads []ai.ReadableFiles) Message {
	if len(files) == 0 {
		return message
	}
	var out strings.Builder
	out.WriteString(filesTag + "The person sent these files with the message in " + place + ".")
	if slices.ContainsFunc(files, func(file MessageFile) bool { return file.Left == "" }) {
		out.WriteString(" Sending them asks for them to be attached: when the message leads to a new work item, a change to one or a comment, attach them there by their IDs, unless the person says not to. " +
			"Attach images too, and place one inside the text only when the person asks. Open a file with read_file only when the question is about what is in it.")
	}
	out.WriteString("\n")
	for _, file := range files {
		var words []string
		if file.Left == "" {
			words = append(words, "ID "+file.ID)
		}
		words = append(words, line(file.Name))
		if file.Type != "" {
			words = append(words, line(file.Type))
		}
		if file.Size > 0 {
			words = append(words, fileSize(file.Size))
		}
		if file.Left != "" {
			words = append(words, WhyLeft(file.Left, place)+", tell the person")
		} else {
			words = append(words, whatReadFileDoes(reads, file.Name, file.Type, file.Size))
		}
		out.WriteString("- " + strings.Join(words, " · ") + "\n")
	}
	out.WriteString("</files>")
	var blocks []ai.Block
	_ = json.Unmarshal(message.Content, &blocks)
	return Message{Role: message.Role, Content: pack(append(blocks, ai.TextBlock(out.String()))...)}
}

// ShownFiles are the files of a message as its owner reads them. One that kam leaves out has no ID.
func ShownFiles(files []MessageFile) []SessionFile {
	var shown []SessionFile
	for _, file := range files {
		id, err := uuid.Parse(file.ID)
		shown = append(shown, SessionFile{ID: id, Name: file.Name, MediaType: file.Type, Size: file.Size, Missing: err != nil || file.Left != ""})
	}
	return shown
}
