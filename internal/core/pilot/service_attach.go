package pilot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"kam/internal/core/items"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Copier copies stored files, so that work gets a file of its own. Deleting it there never touches the original.
type Copier interface {
	Copy(ctx context.Context, from uuid.UUID, size int64, digest string) (uuid.UUID, error)
	Forget(ctx context.Context, ids []uuid.UUID)
}

func (s Service) Copy(ctx context.Context, from uuid.UUID, size int64, digest string) (uuid.UUID, error) {
	if s.Attachments == nil {
		return uuid.Nil, RefusedSuggestion("Files can't be stored at the moment, so nothing was saved.")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	got, err := s.Attachments.Get(ctx, from.String())
	if err != nil {
		return uuid.Nil, err
	}
	defer got.Body.Close()
	if got.StatusCode != http.StatusOK {
		return uuid.Nil, fmt.Errorf("file storage answered %d", got.StatusCode)
	}
	id := uuid.New()
	put, err := s.Attachments.Put(ctx, id.String(), io.LimitReader(got.Body, size), size, digest)
	if err != nil {
		return uuid.Nil, err
	}
	return id, put.Body.Close()
}

func (s Service) Forget(ctx context.Context, ids []uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	for _, id := range ids {
		res, err := s.Attachments.Delete(ctx, id.String())
		if err == nil {
			err = res.Body.Close()
		}
		if err != nil {
			log.Printf("A copied file %s could not be deleted: %v", id, err)
		}
	}
}

// attach puts files on a work item, or on the comment that was just added, and takes them back on undo. The person's own
// draft is linked, any other file is copied. Access to each file is checked again for the person who applies.
func (d *Deciding) attach(ctx context.Context, item uuid.UUID, files []assistant.Field, comment int64) ([]assistant.Field, error) {
	var saved []assistant.Field
	var added []uuid.UUID
	for _, field := range files {
		if field.New == "" {
			copied, err := uuid.Parse(field.Old)
			if err != nil {
				return nil, err
			}
			_, err = items.RemoveAttachment(ctx, d.Tx, items.RemoveAttachmentParams{AttachmentID: copied, ItemID: item, Key: d.key, Actor: d.Actor})
			if errors.Is(err, pgx.ErrNoRows) {
				continue // Someone removed it already.
			}
			if err != nil {
				return nil, err
			}
			saved = append(saved, field)
			continue
		}
		if d.Files == nil {
			return nil, RefusedSuggestion("Files can't be attached from here.")
		}
		from, err := uuid.Parse(field.New)
		if err != nil {
			return nil, err
		}
		file, err := d.Q.FileToAttach(ctx, queries.FileToAttachParams{ID: from, Actor: d.Actor})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, RefusedSuggestion(fmt.Sprintf("%s can no longer be opened, so nothing was saved.", field.NewText))
		}
		if err != nil {
			return nil, err
		}
		attached := from
		if file.Draft {
			_, err = items.AttachDraft(ctx, d.Tx, items.AttachDraftParams{FileID: from, ItemID: item, Key: d.key, Actor: d.Actor})
		} else {
			attached, err = d.attachCopy(ctx, item, from, field.NewText, file)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, RefusedSuggestion("You can't add files to this work item.")
		}
		if err != nil {
			return nil, err
		}
		added = append(added, attached)
		field.Old, field.New = "", attached.String()
		field.File = &assistant.FileFrom{Project: d.key, Item: item.String(), MediaType: file.MediaType, Size: file.SizeBytes}
		saved = append(saved, field)
	}
	if comment != 0 && len(added) > 0 {
		if _, err := items.LinkCommentFiles(ctx, d.Tx, items.LinkCommentFilesParams{CommentID: comment, Files: added}); err != nil {
			return nil, err
		}
	}
	return saved, nil
}

func (d *Deciding) attachCopy(ctx context.Context, item, from uuid.UUID, name string, file queries.FileToAttachRow) (uuid.UUID, error) {
	if file.SizeBytes > assistant.MaxCopy {
		return uuid.Nil, RefusedSuggestion(fmt.Sprintf("%s is too large to attach here.", name))
	}
	copied, err := d.Files.Copy(ctx, from, file.SizeBytes, file.Sha256)
	if err != nil {
		return uuid.Nil, err
	}
	d.copies = append(d.copies, copied)
	return items.AddAttachment(ctx, d.Tx, items.AddAttachmentParams{AttachmentID: copied, ItemID: item, Key: d.key, Actor: d.Actor,
		FileName: file.FileName, SizeBytes: file.SizeBytes, MediaType: file.MediaType, Digest: file.Sha256})
}
