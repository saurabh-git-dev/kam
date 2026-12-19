package pilot

import (
	"context"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/files"
	"kam/internal/core/pilot/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MaxChatFile is the size of one file that a person adds to a question.
const MaxChatFile = 25 << 20

// AddChatFile keeps a file for a question in the person's own chat. Only they can open it, and it goes with the chat.
func (s Handlers) AddChatFile(c *gin.Context) {
	name := strings.TrimSpace(c.Query("name"))
	if !files.ValidFileName(name) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	// A file of unknown length could be larger than this.
	if c.Request.ContentLength <= 0 || c.Request.ContentLength > MaxChatFile {
		base.Problem(c, base.TooLarge, "")
		return
	}
	chat, err := s.ownChat(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	person := base.Me(c)
	location := func(id uuid.UUID) string { return "/api/v1/ai/chats/" + chat.ID.String() + "/files/" + id.String() }
	s.StoreUpload(c, location, func(ctx context.Context, id uuid.UUID, file files.ReceivedFile, _ int64) error {
		_, err := s.Queries.AddChatFile(ctx, queries.AddChatFileParams{ID: id, ChatID: chat.ID, Actor: person.ID, FileName: name, SizeBytes: file.Size, MediaType: file.MediaType, Digest: file.Digest})
		return err
	})
}

func (s Handlers) ChatFile(c *gin.Context) {
	chat, err := uuid.Parse(c.Param("chat"))
	id, bad := uuid.Parse(c.Param("file"))
	if err != nil || bad != nil {
		base.ItemError(c, pgx.ErrNoRows)
		return
	}
	file, err := s.Queries.ChatFile(c.Request.Context(), queries.ChatFileParams{ID: id, ChatID: chat, Actor: base.Me(c).ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	s.ServeFile(c, base.StoredFile(file))
}

// AddChatFileQuery is the query that AddChatFile reads.
type AddChatFileQuery struct {
	Name string `json:"name" doc:"The file's name."`
}
