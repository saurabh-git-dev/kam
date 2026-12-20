package items

import (
	"context"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/files"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// sayUnusableFiles names the files of a text this item's save will not link: see base.SayUnusableFiles.
func (s Handlers) sayUnusableFiles(c *gin.Context, item, actor uuid.UUID, text string) bool {
	return s.SayUnusableFiles(c, actor, files.Place{Item: pgtype.UUID{Bytes: item, Valid: true}}, text)
}

func (s Handlers) UploadAttachment(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	name := strings.TrimSpace(c.Query("name"))
	if !files.ValidFileName(name) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	_, err := s.Queries.CanAttachFile(c.Request.Context(), queries.CanAttachFileParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	location := func(id uuid.UUID) string {
		return "/api/v1/projects/" + scope.Key + "/items/" + scope.ItemID.String() + "/attachments/" + id.String()
	}
	s.StoreUpload(c, location, func(ctx context.Context, id uuid.UUID, file files.ReceivedFile, modified int64) error {
		_, err := s.Queries.AddAttachment(ctx, queries.AddAttachmentParams{AttachmentID: id, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, FileName: name, SizeBytes: file.Size, MediaType: file.MediaType, Digest: file.Digest, Modified: modified, Draft: c.Query("draft") == "true"})
		return err
	})
}

func attachmentScope(c *gin.Context) (queries.DownloadAttachmentParams, bool) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return queries.DownloadAttachmentParams{}, false
	}
	id, err := uuid.Parse(c.Param("attachment"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return queries.DownloadAttachmentParams{}, false
	}
	return queries.DownloadAttachmentParams{AttachmentID: id, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor}, true
}

func (s Handlers) DownloadAttachment(c *gin.Context) {
	scope, ok := attachmentScope(c)
	if !ok {
		return
	}
	file, err := s.Queries.DownloadAttachment(c.Request.Context(), scope)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	s.ServeFile(c, base.StoredFile(file))
}

func (s Handlers) RemoveAttachment(c *gin.Context) {
	scope, ok := attachmentScope(c)
	if !ok {
		return
	}
	if s.Attachments == nil {
		base.Problem(c, base.Unavailable, "")
		return
	}
	if _, err := s.Queries.RemoveAttachment(c.Request.Context(), queries.RemoveAttachmentParams(scope)); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// RestoreAttachment brings back a file that was marked deleted. Its stored bytes were kept.
func (s Handlers) RestoreAttachment(c *gin.Context) {
	scope, ok := attachmentScope(c)
	if !ok {
		return
	}
	if _, err := s.Queries.RestoreAttachment(c.Request.Context(), queries.RestoreAttachmentParams{AttachmentID: scope.AttachmentID, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// UploadAttachmentQuery is the query that UploadAttachment reads.
type UploadAttachmentQuery struct {
	// Draft is "true" for a file of a comment or description that is not saved yet, and left out for a file added
	// straight to the item. A draft that no save keeps is deleted after a week.
	Draft string `json:"draft,omitempty" enum:"true,false"`
	Name  string `json:"name" doc:"The file's name."`
}
