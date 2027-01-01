package discussions

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions/queries"
	"kam/internal/core/files"
	"kam/internal/core/notifications"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Why kam does not have a file of a message.
const (
	FileTooLarge = "too_large"
	FileGone     = "gone"
	FileFailed   = "failed"
	FileOff      = "off"
	// FileSecret is a text that seems to contain a password or key, which kam never stores.
	FileSecret = "secret"
)

// What a file of a message is besides that.
const (
	FileWaiting = "waiting"
	FileStored  = "stored"
)

// fileAttempts is how often a file is asked for before kam gives up on it.
const fileAttempts = 5

// MessageFile is a file of a message, stored in kam or not.
type MessageFile struct {
	Name      string `json:"name"`
	Size      int64  `json:"size" doc:"In bytes; 0 when it is not known."`
	MediaType string `json:"mediaType"`
	State     string `json:"state" enum:"waiting,stored,too_large,gone,failed,off,secret" doc:"waiting is fetched soon. Besides stored, the others say why kam does not have it: over the limit, no longer at the provider, could not be fetched, the channel or this kam keeps no files, or it seemed to contain a password or key."`
	URL       string `json:"url" doc:"The address that gives a stored file, or empty."`
}

// saveFiles stores which files the messages have now. again has those that kam does not have looked at afresh.
func (s Service) saveFiles(ctx context.Context, q *queries.Queries, channel uuid.UUID, messages []host.DiscussionMessage, again bool) error {
	absent := queries.DeleteAbsentMessageFilesParams{ChannelID: channel, FileMessages: []string{}, FileKeys: []string{}}
	save := queries.SaveMessageFilesParams{ChannelID: channel, Again: again}
	for _, message := range messages {
		absent.MessageKeys = append(absent.MessageKeys, message.Key)
		seen := map[string]bool{}
		for i, file := range message.Files {
			if file.Key == "" || seen[file.Key] {
				continue
			}
			seen[file.Key] = true
			save.Messages, save.Keys = append(save.Messages, message.Key), append(save.Keys, file.Key)
			save.Positions = append(save.Positions, int32(i))
			save.Names = append(save.Names, messageFileName(file.Name))
			save.Sizes = append(save.Sizes, max(file.Size, 0))
			save.MediaTypes = append(save.MediaTypes, support.Cut(file.MediaType, 200))
			save.Reasons = append(save.Reasons, s.skipReason(file))
		}
	}
	absent.FileMessages, absent.FileKeys = append(absent.FileMessages, save.Messages...), append(absent.FileKeys, save.Keys...)
	if err := q.DeleteAbsentMessageFiles(ctx, absent); err != nil || len(save.Keys) == 0 {
		return err
	}
	return q.SaveMessageFiles(ctx, save)
}

// skipReason is why a file is not fetched at all, or empty. A channel that keeps no files is the query's to know.
func (s Service) skipReason(file host.DiscussionFile) string {
	switch {
	case s.Attachments == nil:
		return FileOff
	case file.Gone:
		return FileGone
	case file.Size > files.AttachmentLimit:
		return FileTooLarge
	}
	return ""
}

func messageFileName(name string) string {
	if name = support.FileName(support.LeaveOutSecrets(name)); !files.ValidFileName(name) {
		return "File"
	}
	return name
}

// FetchFile fetches one file of a message that waits, through its provider, and says whether there was one. Several
// kam processes can run it together.
func (s Service) FetchFile(ctx context.Context) (bool, error) {
	connected, err := s.connected(ctx)
	if err != nil || len(connected) == 0 {
		return false, err
	}
	waiting, err := s.Queries.LeaseMessageFile(ctx, connected)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	skip := func(reason string) (bool, error) {
		return true, s.Queries.SkipMessageFile(ctx, queries.SkipMessageFileParams{ID: waiting.ID, Reason: reason})
	}
	if waiting.SizeBytes > files.AttachmentLimit {
		return skip(FileTooLarge)
	}
	download, cancel := context.WithTimeout(ctx, files.AttachmentTime)
	defer cancel()
	reason, wait, err := s.fetch(download, waiting)
	switch {
	case err == nil && wait > 0:
		return true, s.Queries.DelayMessageFiles(ctx, queries.DelayMessageFilesParams{ID: waiting.ID, Provider: waiting.Source, WaitSeconds: wait.Seconds()})
	case err == nil && reason != "":
		return skip(reason)
	case err == nil:
		return true, nil
	}
	s.SaveIntegrationError(ctx, waiting.Source, "Fetching a file of a message", err)
	if waiting.Attempts < fileAttempts {
		return true, errors.Join(err, s.Queries.RetryMessageFile(ctx, waiting.ID))
	}
	log.Printf("Giving up on a file of a message: %v", err)
	return skip(FileFailed)
}

// fetch gets a file from its provider and stores it. It answers why the file cannot be kept, or how long the provider
// asks to wait; with neither and no error, the file is stored or nobody waits for it any more.
func (s Service) fetch(ctx context.Context, waiting queries.LeaseMessageFileRow) (reason string, wait time.Duration, err error) {
	driver, plug, ok := s.plugged(waiting.Source)
	if !ok || driver.File == nil {
		return FileFailed, 0, nil
	}
	place := host.DiscussionPlace{Channel: waiting.Channel, Thread: waiting.ThreadKey, Message: waiting.MessageKey}
	file, err := driver.File(plug)(ctx, place, waiting.Key)
	if err != nil {
		return "", 0, err
	}
	if file.Content == nil {
		if file.Wait <= 0 {
			return FileGone, 0, nil
		}
		return "", file.Wait, nil
	}
	defer file.Content.Close()
	received, err := files.ReceiveFile(http.MaxBytesReader(nil, file.Content, files.AttachmentLimit))
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return FileTooLarge, 0, nil
		}
		return "", 0, err
	}
	defer received.Discard()
	if strings.HasPrefix(received.MediaType, "text/") {
		secret, err := support.HoldsSecret(io.NewSectionReader(received, 0, received.Size))
		if err != nil {
			return "", 0, err
		}
		if secret {
			return FileSecret, 0, nil
		}
	}
	return "", 0, s.storeFile(ctx, waiting, received)
}

var errNotWaiting = errors.New("the file of a message no longer waits")

// storeFile keeps the bytes as a file that kam itself uploaded, and the message's file has it from then on.
func (s Service) storeFile(ctx context.Context, waiting queries.LeaseMessageFileRow, received files.ReceivedFile) error {
	storage := files.NewService(s.App)
	id, err := storage.PutFile(ctx, received)
	if err != nil {
		return err
	}
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		if err := files.AddDraft(ctx, tx, notifications.SystemSender, id, waiting.Name, received, 0); err != nil {
			return err
		}
		stored, err := s.Queries.WithTx(tx).SetStoredMessageFile(ctx, queries.SetStoredMessageFileParams{ID: waiting.ID, FileID: id,
			SizeBytes: received.Size, MediaType: received.MediaType})
		if err == nil && stored == 0 {
			err = errNotWaiting
		}
		return err
	})
	if errors.Is(err, errNotWaiting) {
		return storage.DeleteObject(context.WithoutCancel(ctx), id)
	}
	return err
}

// messageFiles are the files of messages of a channel that the person was given, by the message.
func (s Service) messageFiles(ctx context.Context, channel uuid.UUID, messages []int64) (map[int64][]MessageFile, error) {
	rows, err := s.Queries.ListMessageFiles(ctx, messages)
	byMessage := make(map[int64][]MessageFile, len(messages))
	for _, id := range messages {
		byMessage[id] = []MessageFile{}
	}
	for _, row := range rows {
		file := MessageFile{Name: row.Name, Size: row.SizeBytes, MediaType: row.MediaType, State: row.Skipped}
		switch {
		case row.FileID.Valid:
			file.State = FileStored
			file.URL = fmt.Sprintf("/api/v1/discussions/channels/%s/files/%s", channel, uuid.UUID(row.FileID.Bytes))
		case row.Skipped == "":
			file.State = FileWaiting
		}
		byMessage[row.MessageID] = append(byMessage[row.MessageID], file)
	}
	return byMessage, err
}

// StoredFile is a stored file of a message in a channel the person reads, or ErrNotFound: the same for someone who is
// not a member as for a file that does not exist.
func (s Service) StoredFile(ctx context.Context, person, channel, file uuid.UUID) (queries.GetReadableMessageFileRow, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return queries.GetReadableMessageFileRow{}, err
	}
	row, err := s.Queries.GetReadableMessageFile(ctx, queries.GetReadableMessageFileParams{Actor: person, Connected: connected, ChannelID: channel, FileID: file})
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return row, err
}
