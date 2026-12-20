package wiki

import (
	"context"
	"net/http"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/files"
	"kam/internal/core/wiki/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Text in descriptions, comments and wiki pages names files by ID alone. These routes find them, and apply the access
// rules of the item or page that each file belongs to.

func (s Handlers) findTextFiles(c *gin.Context, ids []uuid.UUID) ([]queries.TextFilesRow, error) {
	person := base.Me(c)
	return s.Queries.TextFiles(c.Request.Context(), queries.TextFilesParams{Ids: ids, Actor: person.ID})
}

func (s Handlers) TextFiles(c *gin.Context) {
	ids, ok := base.QueryIDs(c)
	if !ok {
		return
	}
	files, err := s.findTextFiles(c, ids)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, files, "")
}

func (s Handlers) TextFile(c *gin.Context) {
	id, err := uuid.Parse(c.Param("file"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	files, err := s.findTextFiles(c, []uuid.UUID{id})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if len(files) == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	s.ServeFile(c, base.StoredFile{ID: id, FileName: files[0].FileName, SizeBytes: files[0].SizeBytes})
}

// UploadWikiFile adds a file to a page. Without a page it stays a draft until a page that shows it is saved.
func (s Handlers) UploadWikiFile(c *gin.Context) {
	person := base.Me(c)
	name := c.Query("name")
	var page, replaces pgtype.UUID
	given := func(key string, id *pgtype.UUID) bool {
		value := c.Query(key)
		return value == "" || id.Scan(value) == nil
	}
	if !files.ValidFileName(name) || !given("page", &page) || !given("replaces", &replaces) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	if _, err := s.Queries.CanWriteWiki(c.Request.Context(), queries.CanWriteWikiParams{Actor: person.ID, PageID: page}); err != nil {
		base.ItemError(c, err)
		return
	}
	s.StoreUpload(c, func(id uuid.UUID) string { return "/api/v1/files/" + id.String() }, func(ctx context.Context, id uuid.UUID, file files.ReceivedFile, modified int64) error {
		_, err := s.Queries.AddWikiFile(ctx, queries.AddWikiFileParams{ID: id, PageID: page, Actor: person.ID, FileName: name, SizeBytes: file.Size, MediaType: file.MediaType, Digest: file.Digest, Modified: modified, Replaces: replaces})
		return err
	})
}

func (s Handlers) ListWikiFiles(c *gin.Context) {
	person := base.Me(c)
	page, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	files, err := s.Queries.ListWikiFiles(c.Request.Context(), queries.ListWikiFilesParams{Actor: person.ID, PageID: page})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, files, "")
}

func (s Handlers) RemoveWikiFile(c *gin.Context) {
	person := base.Me(c)
	id, err := uuid.Parse(c.Param("file"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	removed, err := s.Queries.RemoveWikiFile(c.Request.Context(), queries.RemoveWikiFileParams{ID: id, Actor: person.ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if removed == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(http.StatusNoContent)
}

// UploadWikiFileQuery is the query that UploadWikiFile reads.
type UploadWikiFileQuery struct {
	Name string `json:"name" doc:"The file's name."`
	// Page is the page that shows the file; without it the file waits for the page to be saved.
	Page string `json:"page,omitempty" format:"uuid"`
	// Replaces is a file of the page that this one takes the place of.
	Replaces string `json:"replaces,omitempty" format:"uuid"`
}

// UploadFileDraft keeps a file pasted into any text as the uploader's draft, linked to nothing. Saving a text that
// shows it takes it to that item, comment or page; one no text takes within a day is deleted.
func (s Handlers) UploadFileDraft(c *gin.Context) {
	person := base.Me(c)
	name := strings.TrimSpace(c.Query("name"))
	if !files.ValidFileName(name) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	s.StoreUpload(c, func(id uuid.UUID) string { return "/api/v1/files/" + id.String() }, func(ctx context.Context, id uuid.UUID, file files.ReceivedFile, modified int64) error {
		return files.AddDraft(ctx, s.DB, person.ID, id, name, file, modified)
	})
}

// CheckTextFiles says what saving a text would do with each file it shows, at an item or a wiki page, and changes
// nothing. The web app asks before saving, so the writer can decide about files that would not show.
func (s Handlers) CheckTextFiles(c *gin.Context) {
	var input CheckTextFilesInput
	if !base.BindUpTo(c, &input, 4<<20) {
		return
	}
	var at files.Place
	if input.Item != nil {
		at.Item = pgtype.UUID{Bytes: *input.Item, Valid: true}
	}
	if input.Page != nil {
		at.Page = pgtype.UUID{Bytes: *input.Page, Valid: true}
	}
	uses, err := files.Uses(c.Request.Context(), s.DB, base.Me(c).ID, at, input.Body)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := CheckTextFilesAnswer{Files: make([]TextFileUse, len(uses))}
	for i, use := range uses {
		answer.Files[i] = TextFileUse{ID: use.ID, Use: use.Use}
	}
	c.JSON(http.StatusOK, answer)
}

// CheckTextFilesInput is the text to check, and where it would be saved: an item, a wiki page, or neither for a new
// page.
type CheckTextFilesInput struct {
	Body string     `json:"body" check:"max=500000"`
	Item *uuid.UUID `json:"item,omitempty"`
	Page *uuid.UUID `json:"page,omitempty"`
}

type CheckTextFilesAnswer struct {
	Files []TextFileUse `json:"files"`
}

// TextFileUse is what saving does with one file: attach (the writer's own draft), keep (the place's already), copy
// (one the writer can open elsewhere, copied under a new id) or unavailable (saved as written, and shown to nobody).
type TextFileUse struct {
	ID  uuid.UUID `json:"id"`
	Use string    `json:"use" enum:"attach,keep,copy,unavailable"`
}

// UploadFileDraftQuery is the query that UploadFileDraft reads.
type UploadFileDraftQuery struct {
	Name string `json:"name" doc:"The file's name."`
}
