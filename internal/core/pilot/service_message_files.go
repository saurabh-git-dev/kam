package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"slices"
	"time"

	aipoint "kam/internal/contracts/points/ai"
	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/ai"
	"kam/internal/core/files"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The files that came with a message from a surface are listed with the message. Those that a model which is turned on
// can use are fetched when an answer takes the message, and become files of the session. Any other is fetched only when
// a step names it, and is kept as the person's own unlinked file, which Apply links.

// filesToKeep is the list that is kept with a message, or nil without files.
func (s Service) filesToKeep(given []pilotpoint.File) ([]byte, error) {
	if len(given) == 0 {
		return nil, nil
	}
	kept := make([]engine.MessageFile, 0, len(given))
	for _, file := range given {
		one := engine.MessageFile{Key: file.Key, Name: support.FileName(support.LeaveOutSecrets(file.Name)), Size: max(file.Size, 0)}
		if !files.ValidFileName(one.Name) {
			one.Name = "File"
		}
		// A media type that can't be read counts as unknown.
		one.Type, _, _ = mime.ParseMediaType(file.MediaType)
		switch {
		case file.Gone:
			one.Left = engine.LeftGone
		case file.Size > engine.MaxMessageFile:
			one.Left = engine.LeftTooLarge
		case s.Attachments == nil:
			one.Left = engine.LeftOff
		}
		kept = append(kept, one)
	}
	return json.Marshal(kept)
}

// fileListing is how the files of the person's messages are listed: with the place they came from, and for a model that
// reads these.
type fileListing struct {
	place string
	reads []aipoint.ReadableFiles
}

// listAgain writes the list of files into each saved message that has some.
func (l fileListing) listAgain(rows []queries.MessagesRow) error {
	for i, row := range rows {
		files, err := filesOf(row.Files)
		if err != nil {
			return err
		}
		rows[i].Content = engine.ListFiles(engine.Message{Role: row.Role, Content: row.Content}, files, l.place, l.reads).Content
	}
	return nil
}

// maxFetchAhead is the largest file of a message that is fetched before anything asks for it.
const maxFetchAhead = 20_000_000

// fetchesAhead says whether a file of a message is fetched when an answer takes the message: text that kam reads
// itself, and a file that one of these models can be shown, which are all that are turned on. The model that answers
// plays no part, because another one may take the next question.
func fetchesAhead(models []ai.Available, name, mediaType string, size int64) bool {
	if engine.IsText(name, mediaType, size) {
		return true
	}
	mediaType = engine.FileType(name, mediaType)
	return size > 0 && size <= maxFetchAhead && slices.ContainsFunc(models, func(model ai.Available) bool {
		entry, ok := aipoint.FindReadable(model.Reads, mediaType)
		return ok && (entry.MaxSize == 0 || size <= entry.MaxSize)
	})
}

// uploadedFiles is the list that is kept with a question of the web chat, or nil without files.
func uploadedFiles(added []engine.SessionFile) ([]byte, error) {
	if len(added) == 0 {
		return nil, nil
	}
	kept := make([]engine.MessageFile, len(added))
	for i, file := range added {
		kept[i] = engine.MessageFile{Name: file.Name, Type: file.MediaType, Size: file.Size, ID: file.ID.String()}
	}
	return json.Marshal(kept)
}

func filesOf(kept []byte) ([]engine.MessageFile, error) {
	if len(kept) == 0 {
		return nil, nil
	}
	var list []engine.MessageFile
	return list, json.Unmarshal(kept, &list)
}

// takeFiles gives the files of the messages an answer takes their IDs, and starts to fetch those of fetchesAhead. taken
// has the lists as they are saved then.
func (s Service) takeFiles(ctx context.Context, session queries.AnsweringSessionRow, taken []queries.ClaimSessionRow) error {
	if !slices.ContainsFunc(taken, func(message queries.ClaimSessionRow) bool { return len(message.Files) > 0 }) {
		return nil
	}
	models, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return err
	}
	for i, message := range taken {
		list, err := filesOf(message.Files)
		if err != nil {
			return err
		}
		changed := false
		for j := range list {
			file := &list[j]
			if file.Left == engine.LeftFailed {
				file.Left, changed = "", true
			}
			if file.Key != "" && file.Left == "" && file.ID == "" {
				file.ID, changed = uuid.NewString(), true
			}
		}
		if changed {
			if taken[i].Files, err = json.Marshal(list); err != nil {
				return err
			}
			if err := s.Queries.SetMessageFiles(ctx, queries.SetMessageFilesParams{ID: message.ID, Files: taken[i].Files}); err != nil {
				return err
			}
		}
		for _, file := range list {
			if file.Key == "" || file.Left != "" || !fetchesAhead(models, file.Name, file.Type, file.Size) {
				continue
			}
			id, err := uuid.Parse(file.ID)
			if err != nil {
				return err
			}
			sent := sentFile{MessageFile: file, id: id, person: session.PersonID, session: session.ID, surface: session.Surface, origin: message.Origin}
			if err := s.fetchMissing(ctx, sent); err != nil {
				return err
			}
		}
	}
	return nil
}

// sentFile is a file of a message with what it takes to fetch it.
type sentFile struct {
	engine.MessageFile
	id, person, session uuid.UUID
	surface             string
	origin              []byte
	sentAt              time.Time
}

func (f sentFile) place() string {
	surface, _ := pilotpoint.Lookup(f.surface)
	return surface.Label
}

// whyLeft is why kam leaves the file out, or empty.
func (f sentFile) whyLeft() string {
	if f.Left == "" {
		return ""
	}
	return f.Name + ": " + engine.WhyLeft(f.Left, f.place()) + "."
}

// findSent is a file that came with a message of the person, or pgx.ErrNoRows.
func findSent(ctx context.Context, q *queries.Queries, person, id uuid.UUID) (sentFile, error) {
	row, err := q.SentFile(ctx, queries.SentFileParams{Actor: person, ID: id})
	if err != nil {
		return sentFile{}, err
	}
	list, err := filesOf(row.Files)
	if err != nil {
		return sentFile{}, err
	}
	i := slices.IndexFunc(list, func(file engine.MessageFile) bool { return file.ID == id.String() })
	if i < 0 || list[i].Key == "" {
		return sentFile{}, pgx.ErrNoRows
	}
	return sentFile{MessageFile: list[i], id: id, person: person, session: row.SessionID, surface: row.Surface, origin: row.Origin, sentAt: row.CreatedAt.Time}, nil
}

// awaitFiles waits for the files that the steps attach, before their changes are saved together.
func (a *Answer) awaitFiles(ctx context.Context, made []engine.Suggestion) (problem string, err error) {
	for _, one := range made {
		for _, field := range one.Fields {
			if field.File == nil || field.New == "" || field.File.Project != "" {
				continue
			}
			id, err := uuid.Parse(field.New)
			if err != nil {
				return "", err
			}
			if problem, err := a.Service.waitForFile(ctx, a.Who.Person, id); err != nil || problem != "" {
				return problem, err
			}
		}
	}
	return "", nil
}

// WhyMissing says why a file that came with a message is not stored. One that is still missing though nothing went
// wrong, as after a restart, is fetched again; after a day it was stored and cleaned up, and is not.
func (s Service) WhyMissing(ctx context.Context, q *queries.Queries, person, id uuid.UUID) (string, error) {
	file, err := findSent(ctx, q, person, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if file.Left != "" {
		return file.whyLeft() + " Nothing was saved.", nil
	}
	if _, running := s.Fetches.find(id); !running {
		if time.Since(file.sentAt) > unlinkedFor {
			return "", nil
		}
		s.startFetch(ctx, file)
	}
	return fmt.Sprintf("%s is still being fetched from %s. Press Apply again in a moment.", file.Name, file.place()), nil
}

// sentFiles gives the tools the files that came with the person's messages.
type sentFiles struct {
	s      Service
	person uuid.UUID
}

func (f sentFiles) find(ctx context.Context, id uuid.UUID) (sentFile, error) {
	file, err := findSent(ctx, f.s.Queries, f.person, id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = engine.ErrNotFound
	}
	return file, err
}

func (f sentFiles) Find(ctx context.Context, id uuid.UUID) (engine.MessageFile, error) {
	file, err := f.find(ctx, id)
	return file.MessageFile, err
}

func (f sentFiles) Fetch(ctx context.Context, id uuid.UUID) (engine.MessageFile, error) {
	file, err := f.find(ctx, id)
	if err == nil && file.Left != "" {
		err = engine.FileProblem(file.whyLeft())
	}
	if err == nil {
		err = f.s.fetchMissing(ctx, file)
	}
	return file.MessageFile, err
}

func (f sentFiles) Wait(ctx context.Context, id uuid.UUID) error {
	problem, err := f.s.waitForFile(ctx, f.person, id)
	if err == nil && problem != "" {
		err = engine.FileProblem(problem)
	}
	return err
}

// markMissing says of the files shown with the messages of a session which kam does not have, such as one that no step
// has named yet or that was cleaned up.
func (s Service) markMissing(ctx context.Context, entries []engine.Entry) error {
	var ids []uuid.UUID
	for _, entry := range entries {
		for _, file := range entry.Files {
			ids = append(ids, file.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	stored, err := s.Queries.StoredFiles(ctx, ids)
	for _, entry := range entries {
		for i, file := range entry.Files {
			entry.Files[i].Missing = !slices.Contains(stored, file.ID)
		}
	}
	return err
}
