package discussions

import (
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DownloadDiscussionFile gives the bytes of a stored file of a message to a member of its channel.
func (s Handlers) DownloadDiscussionFile(c *gin.Context) {
	channel, ok := channelID(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("file"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	file, err := s.Service.StoredFile(c.Request.Context(), base.Me(c).ID, channel, id)
	if !answered(c, err) {
		s.ServeFile(c, base.StoredFile{ID: file.ID, FileName: file.Name, SizeBytes: file.SizeBytes})
	}
}
