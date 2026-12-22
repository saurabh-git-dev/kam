package mcp

import (
	"errors"
	"log"
	"time"

	"kam/internal/core/accounts/oauth"
	"kam/internal/core/base"
	"kam/internal/core/files"
	"kam/internal/core/pilot"
	"kam/internal/core/pilot/assistant"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// DownloadPath gives the file an agent asked read_file for. curl has no session, so the secret is part of the address.
const DownloadPath = "/api/downloads/"

// download gives assistant.Caller its Download. It is nil when this kam has nowhere to store files.
func (s Handlers) download(c *gin.Context) func(uuid.UUID) (string, error) {
	if s.Attachments == nil {
		return nil
	}
	return func(file uuid.UUID) (string, error) {
		token, err := s.Files.SealDownload(files.Download{Grant: base.Me(c).GrantID, File: file, Ends: time.Now().Add(files.DownloadTime)})
		return s.Origin + DownloadPath + token, err
	}
}

func (s Handlers) GiveDownload(c *gin.Context) {
	ctx := c.Request.Context()
	download, err := s.Files.OpenDownload(c.Param("token"))
	if err != nil {
		if !errors.Is(err, files.ErrDownloadEnded) {
			log.Printf("A download address could not be read: %v", err)
		}
		base.Problem(c, base.NotFound, "This download address does not work. It is too old. Ask for a new one with read_file.")
		return
	}
	// The app, the person and the file are checked as they are now, not as they were when the address was made.
	person, err := s.OAuth.PersonOf(ctx, download.Grant, oauth.ReadProject)
	if errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.Forbidden, "The app that asked for this address may not read files any more.")
		return
	}
	var who assistant.Caller
	if err == nil {
		who, err = s.mcpCaller(ctx, person)
	}
	var file base.StoredFile
	if err == nil {
		tools := assistant.Tools{Queries: s.Pilot.Queries, DB: s.DB, Sources: &pilot.Sources{Service: s.Pilot}}
		file.ID = download.File
		file.FileName, file.SizeBytes, err = tools.Downloadable(ctx, who, download.File)
	}
	if errors.Is(err, assistant.ErrNotFound) {
		base.Problem(c, base.NotFound, "This file is not there any more, or the person may not read it any more.")
		return
	}
	if err != nil {
		log.Printf("A download could not be given: %v", err)
		base.Problem(c, base.Internal, "")
		return
	}
	s.ServeFile(c, file)
}
