package mcp

import (
	"errors"
	"log"
	"time"

	"kam/internal/core/accounts/oauth"
	"kam/internal/core/base"
	"kam/internal/core/files"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// UploadPath takes the file an agent asked upload_file for. curl has no session, so the secret is part of the address.
const UploadPath = "/api/uploads/"

const uploadEnded = "This upload address does not work. It was used already, or it is too old. Ask for a new one with upload_file."

// upload gives assistant.Caller its Upload. It is nil when this kam has nowhere to store files.
func (s Handlers) upload(c *gin.Context) func(string, int64) (string, error) {
	if s.Attachments == nil {
		return nil
	}
	return func(name string, size int64) (string, error) {
		token, err := s.Files.SealUpload(files.Upload{Grant: base.Me(c).GrantID, File: uuid.New(), Name: name, Size: size, Ends: time.Now().Add(files.UploadTime)})
		return s.Origin + UploadPath + token, err
	}
}

func (s Handlers) TakeUpload(c *gin.Context) {
	ctx := c.Request.Context()
	fail := func(err error) {
		switch {
		case errors.Is(err, files.ErrUploadEnded), errors.Is(err, files.ErrUploadUsed):
			base.Problem(c, base.NotFound, uploadEnded)
		case errors.Is(err, pgx.ErrNoRows):
			base.Problem(c, base.Forbidden, "The app that asked for this address may not attach files any more.")
		case errors.Is(err, files.ErrStorage):
			base.AttachmentError(c, err)
		default:
			log.Printf("An upload could not be kept: %v", err)
			base.Problem(c, base.Internal, "")
		}
	}
	upload, err := s.Files.OpenUpload(c.Param("token"))
	if err == nil {
		err = s.Files.Used(ctx, upload)
	}
	if err == nil {
		_, err = s.OAuth.PersonOf(ctx, upload.Grant, oauth.WriteItems)
	}
	if err != nil {
		fail(err)
		return
	}
	if said := c.Request.ContentLength; said >= 0 && said != upload.Size {
		base.Problem(c, base.BadRequest, files.WrongSize{Want: upload.Size}.Error())
		return
	}
	c.Request.Body = files.Exactly(c.Request.Body, upload.Size)
	file, modified, ok := s.ReceiveUpload(c)
	if !ok {
		return
	}
	defer file.Discard()
	// Again, because a large file takes minutes.
	person, err := s.OAuth.PersonOf(ctx, upload.Grant, oauth.WriteItems)
	if err == nil {
		err = s.Files.KeepUpload(ctx, person, upload, file, modified)
	}
	if err != nil {
		fail(err)
		return
	}
	base.Created(c, "/api/v1/files/"+upload.File.String(), base.Uploaded{ID: upload.File})
}
