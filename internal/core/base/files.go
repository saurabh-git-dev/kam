package base

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"kam/internal/core/files"
	"kam/internal/platform/objectstore"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"kam/internal/platform/product"
)

// StoreUpload keeps the request's file and lets save record where it belongs. The caller has checked access. The
// answer is 201 with the file's id, and its address from location at Location.
func (s Controller) StoreUpload(c *gin.Context, location func(id uuid.UUID) string, save func(ctx context.Context, id uuid.UUID, file files.ReceivedFile, modified int64) error) {
	ctx := c.Request.Context()
	file, modified, ok := s.ReceiveUpload(c)
	if !ok {
		return
	}
	defer file.Discard()
	id, err := s.Files.PutFile(ctx, file)
	if err != nil {
		AttachmentError(c, err)
		return
	}
	err = save(ctx, id, file, modified)
	if err != nil {
		// Preserve the bytes if the database commit outcome is unknown.
		if errors.Is(err, pgx.ErrNoRows) {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if err := s.Files.DeleteObject(cleanup, id); err != nil {
				log.Printf("Attachment cleanup failed for %s: %v", id, err)
			}
		}
		ItemError(c, err)
		return
	}
	Created(c, location(id), Uploaded{ID: id})
}

// ReceiveUpload reads the request's file, with when it was last changed. When it can't, it has answered. The caller
// discards the file.
func (s Controller) ReceiveUpload(c *gin.Context) (files.ReceivedFile, int64, bool) {
	if c.Request.ContentLength > files.AttachmentLimit {
		Problem(c, TooLarge, "")
		return files.ReceivedFile{}, 0, false
	}
	if s.Attachments == nil {
		Problem(c, Unavailable, "")
		return files.ReceivedFile{}, 0, false
	}
	controller := http.NewResponseController(c.Writer)
	deadline := time.Now().Add(files.AttachmentTime)
	_ = controller.SetReadDeadline(deadline)
	_ = controller.SetWriteDeadline(deadline)
	file, err := files.ReceiveFile(http.MaxBytesReader(c.Writer, c.Request.Body, files.AttachmentLimit))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			Problem(c, TooLarge, "")
		} else if wrong, ok := errors.AsType[files.WrongSize](err); ok {
			Problem(c, BadRequest, wrong.Error())
		} else if _, ok := errors.AsType[*os.PathError](err); ok {
			AttachmentError(c, err)
		} else {
			Problem(c, BadRequest, "")
		}
		return files.ReceivedFile{}, 0, false
	}
	modified, err := strconv.ParseInt(c.Query("modified"), 10, 64)
	if err != nil || modified < 0 || modified > 253402300799999 {
		modified = 0
	}
	return file, modified, true
}

type StoredFile struct {
	ID        uuid.UUID `json:"id"`
	FileName  string    `json:"fileName"`
	SizeBytes int64     `json:"sizeBytes"`
}

func (s Controller) ServeFile(c *gin.Context, file StoredFile) {
	if s.Attachments == nil {
		Problem(c, Unavailable, "")
		return
	}
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(files.AttachmentTime))
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.FileName}))
	if c.Query("thumbnail") == "video" && file.SizeBytes > 0 {
		s.videoRange(c, file)
		return
	}
	resp, err := s.Attachments.Get(c.Request.Context(), file.ID.String())
	if err != nil {
		s.readError(c, file.ID, err)
		return
	}
	defer resp.Body.Close()
	transfer, err := os.CreateTemp("", product.Name+"-download-*")
	if err != nil {
		AttachmentError(c, err)
		return
	}
	defer files.DiscardTransfer(transfer)
	size, err := io.Copy(transfer, io.LimitReader(resp.Body, files.AttachmentLimit+1))
	if err != nil || size > files.AttachmentLimit {
		Problem(c, Upstream, "")
		return
	}
	if err := s.Files.Back(c.Request.Context(), file.ID); err != nil {
		log.Printf("Could not note that a file is back: %v", err)
	}
	http.ServeContent(c.Writer, c.Request, file.FileName, time.Time{}, io.NewSectionReader(transfer, 0, size))
}

func (s Controller) videoRange(c *gin.Context, file StoredFile) {
	start, end, ok := files.ThumbnailRange(c.GetHeader("Range"), file.SizeBytes)
	c.Header("Accept-Ranges", "bytes")
	if !ok {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", file.SizeBytes))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}
	resp, err := s.Attachments.GetRange(c.Request.Context(), file.ID.String(), start, end)
	if err != nil {
		s.readError(c, file.ID, err)
		return
	}
	defer resp.Body.Close()
	contentRange := fmt.Sprintf("bytes %d-%d/%d", start, end, file.SizeBytes)
	// Compatible stores may return 200 when a range covers the whole file.
	whole := resp.StatusCode == http.StatusOK && start == 0 && end == file.SizeBytes-1
	if !whole && (resp.StatusCode != http.StatusPartialContent || resp.Header.Get("Content-Range") != contentRange) {
		Problem(c, Upstream, "")
		return
	}
	c.Header("Content-Range", contentRange)
	c.Header("Content-Length", strconv.FormatInt(end-start+1, 10))
	c.Status(http.StatusPartialContent)
	_, _ = io.CopyN(c.Writer, resp.Body, end-start+1)
}

// readError remembers a file that the storage lost, so its card can say so before anyone opens it.
func (s Controller) readError(c *gin.Context, id uuid.UUID, err error) {
	if !errors.Is(err, objectstore.ErrMissing) {
		AttachmentError(c, err)
		return
	}
	if err := s.Files.AddMissingFile(c.Request.Context(), id); err != nil {
		log.Printf("Could not note a missing file: %v", err)
	}
	c.Header("Content-Type", "application/json")
	Problem(c, Gone, "")
}

func AttachmentError(c *gin.Context, err error) {
	log.Printf("Attachment storage request failed: %v", err)
	Problem(c, Upstream, "")
}

type IDsQuery struct {
	ID []string `json:"id,omitempty" format:"uuid" check:"max=50"`
}

// QueryIDs reads up to 50 id parameters.
func QueryIDs(c *gin.Context) ([]uuid.UUID, bool) {
	values := c.QueryArray("id")
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || len(values) > 50 {
			Problem(c, BadRequest, "")
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

type Uploaded struct {
	ID uuid.UUID `json:"id"`
}

type FileQuery struct {
	// Thumbnail "video" asks for the bytes of a video one range at a time, for its first frame.
	Thumbnail string `json:"thumbnail,omitempty" enum:"video"`
}

// SayUnusableFiles names, in the Unavailable-Files header of the answer, the files a text shows that its save at the
// place will not link, so a client without a dialog can tell the person; the save goes on.
func (s Controller) SayUnusableFiles(c *gin.Context, actor uuid.UUID, at files.Place, body string) bool {
	unavailable, err := files.Unusable(c.Request.Context(), s.DB, actor, at, body)
	if err != nil {
		ItemError(c, err)
		return false
	}
	if len(unavailable) > 0 {
		ids := make([]string, len(unavailable))
		for i, id := range unavailable {
			ids[i] = id.String()
		}
		c.Header("Unavailable-Files", strings.Join(ids, ","))
	}
	return true
}
