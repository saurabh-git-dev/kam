package items

import (
	"errors"
	"net/http"

	"kam/internal/core/base"
	"kam/internal/platform/linkpreview"
	"github.com/gin-gonic/gin"
)

// PreviewLink describes a public web page. It is a POST, so addresses stay out of request logs.
func PreviewLink(previews *linkpreview.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input PreviewLinkInput
		if !base.Bind(c, &input) {
			return
		}
		page, err := previews.Read(c.Request.Context(), input.URL)
		if err != nil {
			c.JSON(http.StatusOK, PreviewLinkAnswer{Opened: !errors.Is(err, linkpreview.ErrNotOpened)})
			return
		}
		c.JSON(http.StatusOK, PreviewLinkAnswer{Opened: true, Page: &page})
	}
}

// PreviewLinkInput is what PreviewLink reads.
type PreviewLinkInput struct {
	URL string `json:"url,omitempty" check:"max=4096"`
}

// PreviewLinkAnswer is what PreviewLink answers: the page, when kam could open it.
type PreviewLinkAnswer struct {
	Opened bool              `json:"opened"`
	Page   *linkpreview.Page `json:"page,omitempty"`
}
