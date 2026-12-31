package discussions

import (
	"strconv"

	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) ListDiscussionMembers(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	members, err := s.Service.Members(c.Request.Context(), base.Me(c).ID, id)
	if !answered(c, err) {
		base.List(c, members, "")
	}
}

type AddMemberInput struct {
	PersonID uuid.UUID `json:"personId" doc:"The person of kam who may read the channel from now on."`
}

func (s Handlers) AddDiscussionMember(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	var in AddMemberInput
	if problems, ok := base.Read(c, &in, 1024); !ok || base.Refuse(c, problems...) {
		return
	}
	if !answered(c, s.Service.AddMember(c.Request.Context(), base.Me(c).ID, id, in.PersonID)) {
		base.Created(c, "/api/v1/discussions/channels/"+id.String()+"/members", nil)
	}
}

func (s Handlers) RemoveDiscussionMember(c *gin.Context) {
	id, ok := channelID(c)
	if !ok {
		return
	}
	member, err := strconv.ParseInt(c.Param("member"), 10, 64)
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	if !answered(c, s.Service.RemoveMember(c.Request.Context(), base.Me(c).ID, id, member)) {
		c.Status(204)
	}
}
