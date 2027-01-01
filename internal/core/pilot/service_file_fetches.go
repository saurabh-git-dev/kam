package pilot

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/ai"
	"kam/internal/core/files"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	// fileWait is how long an answer waits for one file.
	fileWait = 5 * time.Minute
	// fetchesAtOnce is how many files are fetched at the same time.
	fetchesAtOnce = 3
	// unlinkedFor is how long an unlinked file stays before the cleanup takes it (files.DiscardDrafts).
	unlinkedFor = 24 * time.Hour
)

// FileFetches are the files that kam fetches now. Only this process knows them: after a restart, whatever needs a file
// finds that it is not stored, and fetches it again under the same ID.
type FileFetches struct {
	wait    time.Duration
	slots   chan struct{}
	mu      sync.Mutex
	running map[uuid.UUID]fileFetch
}

type fileFetch struct {
	done chan struct{}
	stop context.CancelFunc
}

// fileFetches is shared by every Service of the process: the web server and the background work each build their own.
var fileFetches = NewFileFetches(fileWait)

// NewFileFetches is a list of its own, whose files an answer waits for as long as wait.
func NewFileFetches(wait time.Duration) *FileFetches {
	return &FileFetches{wait: wait, slots: make(chan struct{}, fetchesAtOnce), running: map[uuid.UUID]fileFetch{}}
}

func (f *FileFetches) find(id uuid.UUID) (fileFetch, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fetch, ok := f.running[id]
	return fetch, ok
}

// add is false when the file is being fetched already.
func (f *FileFetches) add(id uuid.UUID, fetch fileFetch) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.running[id]; ok {
		return false
	}
	f.running[id] = fetch
	return true
}

func (f *FileFetches) end(id uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	close(f.running[id].done)
	delete(f.running, id)
}

// fetchMissing starts to fetch a file unless kam has it or fetches it already.
func (s Service) fetchMissing(ctx context.Context, file sentFile) error {
	state, err := s.Queries.FileState(ctx, file.id)
	if err == nil && !state.Stored {
		s.startFetch(ctx, file)
	}
	return err
}

// startFetch fetches a file in the background, also after the answer that wanted it has ended.
func (s Service) startFetch(ctx context.Context, file sentFile) {
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), files.AttachmentTime)
	if !s.Fetches.add(file.id, fileFetch{done: make(chan struct{}), stop: stop}) {
		stop()
		return
	}
	go func() {
		defer stop()
		defer s.Fetches.end(file.id)
		left, err := s.fetch(ctx, file)
		if err != nil {
			s.SaveIntegrationError(context.WithoutCancel(ctx), file.surface, "Fetching a file for Pilot", err)
			left = engine.LeftFailed
		}
		if left != "" {
			s.leaveFile(ctx, file, left)
		}
	}()
}

// fetch gets a file from its surface and stores it, or answers why kam leaves it out.
func (s Service) fetch(ctx context.Context, file sentFile) (left string, err error) {
	select {
	case s.Fetches.slots <- struct{}{}:
		defer func() { <-s.Fetches.slots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	surface, ok := pilotpoint.Lookup(file.surface)
	if !ok || surface.File == nil {
		return engine.LeftFailed, nil
	}
	open := surface.File(s.PlugOn(pilotpoint.Surfaces.Name, file.surface, s.Core(file.surface)))
	var content io.ReadCloser
	for content == nil {
		got, err := open(ctx, file.origin, file.Key)
		switch {
		case err != nil:
			return "", err
		case got.Content != nil:
			content = got.Content
		case got.NotAllowed:
			return engine.LeftNotAllowed, nil
		case got.Gone || got.Wait <= 0:
			return engine.LeftGone, nil
		default:
			select {
			case <-time.After(got.Wait):
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
	}
	defer content.Close()
	received, err := files.ReceiveFile(http.MaxBytesReader(nil, content, engine.MaxMessageFile))
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return engine.LeftTooLarge, nil
		}
		return "", err
	}
	defer received.Discard()
	if strings.HasPrefix(received.MediaType, "text/") {
		secret, err := support.HoldsSecret(io.NewSectionReader(received, 0, received.Size))
		if err != nil {
			return "", err
		}
		if secret {
			return engine.LeftSecret, nil
		}
	}
	return "", s.storeSent(ctx, file, received)
}

// storeSent keeps a fetched file: one of fetchesAhead as a file of the session, like an upload to the web chat, and any
// other as the person's own unlinked file. The row comes before the bytes, as in files.SaveUpload.
func (s Service) storeSent(ctx context.Context, file sentFile, received files.ReceivedFile) error {
	state, err := s.Queries.FileState(ctx, file.id)
	if err != nil || state.Stored {
		return err
	}
	if state.Discarded {
		return errors.New("what was stored under the ID of the file before is still being deleted")
	}
	// What the file turned out to be counts too: the place may have said something else.
	models, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return err
	}
	ofSession := fetchesAhead(models, file.Name, file.Type, file.Size) && fetchesAhead(models, file.Name, received.MediaType, received.Size)
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		if ofSession {
			if _, err := s.Queries.WithTx(tx).AddSessionFile(ctx, queries.AddSessionFileParams{ID: file.id, SessionID: file.session, Actor: file.person,
				FileName: file.Name, SizeBytes: received.Size, MediaType: received.MediaType, Digest: received.Digest}); err != nil {
				return err
			}
		} else if err := files.AddDraft(ctx, tx, file.person, file.id, file.Name, received, 0); err != nil {
			return err
		}
		return files.NewService(s.App).PutFileAs(ctx, file.id, received)
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23505" {
		return nil // Another process stored it meanwhile.
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // The session was deleted.
	}
	return err
}

// leaveFile keeps why kam leaves a file out.
func (s Service) leaveFile(ctx context.Context, file sentFile, left string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	// An answer that takes the message at this moment writes it again as a new row, which the first try misses.
	for range 2 {
		saved, err := s.Queries.SetFileLeft(ctx, queries.SetFileLeftParams{ID: file.id, SessionID: file.session, Reason: left})
		if err != nil {
			log.Printf("Why a file of a message is left out could not be kept: %v", err)
		}
		if err != nil || saved > 0 {
			return
		}
	}
}

// waitForFile returns once kam has a file, with the problem when it does not get it.
func (s Service) waitForFile(ctx context.Context, person, id uuid.UUID) (problem string, err error) {
	late := false
	if fetch, ok := s.Fetches.find(id); ok {
		timer := time.NewTimer(s.Fetches.wait)
		defer timer.Stop()
		select {
		case <-fetch.done:
		case <-ctx.Done():
			return "", ctx.Err()
		case <-timer.C:
			fetch.stop()
			late = true
		}
	}
	state, err := s.Queries.FileState(ctx, id)
	if err != nil || state.Stored {
		return "", err
	}
	file, err := findSent(ctx, s.Queries, person, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return engine.ErrNotFound.Error(), nil
	}
	if err != nil {
		return "", err
	}
	if file.Left == "" {
		file.Left = engine.LeftFailed
		if late {
			s.leaveFile(ctx, file, file.Left)
		}
	}
	return file.whyLeft(), nil
}
