package items

import (
	"net/url"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) SaveItemLink(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SaveItemLinkInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	input.URL = strings.TrimSpace(input.URL)
	parsed, err := url.Parse(input.URL)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || strings.ContainsAny(input.URL, "\\ \t\r\n") || len(input.URL) > 2048 {
		problems = append(problems, base.FieldError{Pointer: "#/url", Detail: "Use a full web address, such as https://example.com."})
	}
	if input.Title == "" {
		problems = append(problems, base.FieldError{Pointer: "#/title", Detail: "Give this."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	id, err := s.Queries.SaveItemLink(c.Request.Context(), queries.SaveItemLinkParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, Title: input.Title, Url: input.URL})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, SaveItemLinkAnswer{ID: id})
}

func (s Handlers) RemoveItemLink(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("link"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	_, err = s.Queries.RemoveItemLink(c.Request.Context(), queries.RemoveItemLinkParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, LinkID: id})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// SaveItemLinkInput is what SaveItemLink reads.
type SaveItemLinkInput struct {
	Title string `json:"title,omitempty" check:"required,max=200"`
	// An http or https address of at most 2048 bytes, with no user in it.
	URL string `json:"url,omitempty" check:"required,max=2048"`
}

// SaveItemLinkAnswer is what SaveItemLink answers.
type SaveItemLinkAnswer struct {
	ID uuid.UUID `json:"id"`
}
