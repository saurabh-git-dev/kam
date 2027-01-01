package discussions

import (
	"strconv"
	"time"

	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ChannelsAnswer is what the Discussions page starts from.
type ChannelsAnswer struct {
	Providers     []Provider `json:"providers"`
	AccountLinked bool       `json:"accountLinked" doc:"An account of the reader at a provider is linked, so their channels there are known."`
	Channels      []Channel  `json:"channels"`
}

func (s Handlers) ListDiscussionChannels(c *gin.Context) {
	ctx, me := c.Request.Context(), base.Me(c).ID
	providers, err := s.Service.Providers(ctx)
	if err != nil {
		base.Fail(c, err)
		return
	}
	linked, err := s.Service.HasAccount(ctx, me)
	if err != nil {
		base.Fail(c, err)
		return
	}
	channels, err := s.Service.Channels(ctx, me)
	if err != nil {
		base.Fail(c, err)
		return
	}
	c.JSON(200, ChannelsAnswer{Providers: providers, AccountLinked: linked, Channels: channels})
}

func (s Handlers) ShowDiscussionChannel(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	channel, err := s.Service.Channel(c.Request.Context(), base.Me(c).ID, id)
	if !answered(c, err) {
		c.JSON(200, channel)
	}
}

// ListMessages answers a page of threads, oldest first. Its next leads to the page before it in time.
func (s Handlers) ListDiscussionMessages(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	parts, ok := base.ReadCursor(c, 2)
	if !ok {
		return
	}
	var before *MessageCursor
	if parts != nil {
		at, err := time.Parse(time.RFC3339Nano, parts[0])
		message, wrong := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || wrong != nil {
			base.Problem(c, base.BadRequest, "That page link is not valid any more. Reload and try again.")
			return
		}
		before = &MessageCursor{At: at, ID: message}
	}
	threads, earlier, err := s.Service.Messages(c.Request.Context(), base.Me(c).ID, id, before)
	if err != nil {
		base.Fail(c, err)
		return
	}
	if len(threads) == 0 && !s.seen(c, id) {
		return
	}
	next := ""
	if earlier != nil {
		next = base.Cursor(earlier.At.UTC().Format(time.RFC3339Nano), strconv.FormatInt(earlier.ID, 10))
	}
	base.List(c, threads, next)
}

func (s Handlers) ShowDiscussionThread(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	thread, err := s.Service.Thread(c.Request.Context(), base.Me(c).ID, id, c.Param("thread"))
	if err != nil {
		base.Fail(c, err)
		return
	}
	if len(thread.Messages) == 0 && !s.seen(c, id) {
		return
	}
	c.JSON(200, thread)
}

// seen says whether the reader may see the channel at all, after answering "not found" when not: nothing to read
// answers the same for a channel that is not there and for one the reader may not see.
func (s Handlers) seen(c *gin.Context, channel uuid.UUID) bool {
	_, err := s.Service.Channel(c.Request.Context(), base.Me(c).ID, channel)
	return !answered(c, err)
}

func (s Handlers) ListDiscussionPlaces(c *gin.Context) {
	places, err := s.Service.Places(c.Request.Context(), base.Me(c).ID)
	if !answered(c, err) {
		base.List(c, places, "")
	}
}

// SyncInput is what a channel stores from now on.
type SyncInput struct {
	Sync       string `json:"sync" enum:"off,thread,channel"`
	KeepDays   *int32 `json:"keepDays,omitempty" nullable:"true" doc:"30, 90, 180 or 365; left out, messages are kept always."`
	KeepFiles  *bool  `json:"keepFiles,omitempty" doc:"Store the files of new messages too. Left out, it stays as it is, which is on for a new channel. Files that are stored already stay."`
	ImportDays int32  `json:"importDays,omitempty" doc:"How many days of earlier messages to bring in now, when the whole channel is stored: 0 for none, or 30, 90, 180 or 365. Messages that are stored already are read again. At most 20,000 messages."`
}

// read reads the settings of a request, or answers what is wrong with them.
func (in SyncInput) read(c *gin.Context) (Settings, bool) {
	settings := Settings{Sync: in.Sync, KeepDays: in.KeepDays, KeepFiles: in.KeepFiles, ImportDays: in.ImportDays}
	if field, detail := settings.Check(); field != "" {
		base.Refuse(c, base.FieldError{Pointer: "#/" + field, Detail: detail})
		return settings, false
	}
	return settings, true
}

type AddChannelInput struct {
	Source string `json:"source" check:"required,max=100" doc:"The kind of the provider, as the places give it."`
	Key    string `json:"key" check:"required,max=200" doc:"The provider's own name for the channel, as the places give it."`
	SyncInput
}

type AddedChannel struct {
	ID uuid.UUID `json:"id"`
}

func (s Handlers) AddDiscussionChannel(c *gin.Context) {
	var in AddChannelInput
	if problems, ok := base.Read(c, &in, 4096); !ok || base.Refuse(c, problems...) {
		return
	}
	settings, ok := in.read(c)
	if !ok {
		return
	}
	id, err := s.Service.AddChannel(c.Request.Context(), base.Me(c).ID, in.Source, in.Key, settings)
	if !answered(c, err) {
		base.Created(c, "/api/v1/discussions/channels/"+id.String(), AddedChannel{ID: id})
	}
}

func (s Handlers) SetDiscussionSync(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	var in SyncInput
	if problems, ok := base.Read(c, &in, 4096); !ok || base.Refuse(c, problems...) {
		return
	}
	settings, ok := in.read(c)
	if !ok {
		return
	}
	if !answered(c, s.Service.SetSync(c.Request.Context(), base.Me(c).ID, id, settings)) {
		c.Status(204)
	}
}

func (s Handlers) ArchiveDiscussionChannel(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	if !answered(c, s.Service.Archive(c.Request.Context(), base.Me(c).ID, id)) {
		c.Status(204)
	}
}
