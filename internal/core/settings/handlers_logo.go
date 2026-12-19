package settings

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"path"
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/settings/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/web"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// UploadLogo makes the workspace's icons from a PNG or JPEG, in place of the product's own.
func (s Handlers) UploadLogo(c *gin.Context) {
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, LogoLimit))
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		base.Problem(c, base.TooLarge, "")
		return
	}
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	made, err := makeIcons(data)
	if err != nil {
		base.Refuse(c, base.FieldError{Pointer: "#", Detail: "Upload a PNG or JPEG whose longer side is 192 to 4096 pixels."})
		return
	}
	if s.SettingsChange(c, "Changed the logo of this "+product.Name, func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if _, err := q.RemoveWorkspaceLogo(ctx); err != nil {
			return "", err
		}
		for _, m := range made {
			if err := q.SaveWorkspaceIcon(ctx, queries.SaveWorkspaceIconParams{Name: m.name, Image: m.image, Type: m.contentType}); err != nil {
				return "", err
			}
		}
		return "", nil
	}) {
		c.Status(204)
	}
}

// RemoveLogo brings the product's own icons back.
func (s Handlers) RemoveLogo(c *gin.Context) {
	if s.SettingsChange(c, "Removed the logo of this "+product.Name, func(ctx context.Context, tx pgx.Tx) (string, error) {
		_, err := s.Queries.WithTx(tx).RemoveWorkspaceLogo(ctx)
		return "", err
	}) {
		c.Status(204)
	}
}

// Icon answers an icon address with the workspace's logo, or with the product's own icon when there is none. Browsers
// ask again each time, and get 304 while the logo is the same.
func (s Handlers) Icon(c *gin.Context) {
	name := path.Base(c.Request.URL.Path)
	row, err := s.Queries.WorkspaceIcon(c.Request.Context(), name)
	if errors.Is(err, pgx.ErrNoRows) {
		web.Serve(c.Writer, c.Request)
		return
	}
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Header("Content-Type", row.Type)
	c.Header("Cache-Control", "no-cache")
	c.Header("ETag", strconv.Quote(strconv.FormatInt(row.UploadedAt.Time.UnixMicro(), 36)))
	http.ServeContent(c.Writer, c.Request, name, row.UploadedAt.Time, bytes.NewReader(row.Image))
}
