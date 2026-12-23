package chat

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"

	"kam/internal/platform/imaging"
	"kam/internal/platform/web"

	"github.com/jackc/pgx/v5"
)

const (
	// The settings make this size of a logo when it is uploaded, and the web app has the product's own under the same name.
	appIcon     = "icon-512.png"
	appIconSize = 512
	// The longer side, in pixels, of what is worth decoding.
	iconLargest = 4096
)

func (c chatCore) AppIcon(ctx context.Context) ([]byte, error) {
	logo, err := c.s.Queries.WorkspaceLogo(ctx, appIcon)
	if errors.Is(err, pgx.ErrNoRows) {
		return web.File(appIcon)
	}
	return logo, err
}

// SquareIcon draws the picture again, which leaves out all that the file had besides it, such as where a photo was taken.
func (chatCore) SquareIcon(file []byte) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	if min(config.Width, config.Height) < 1 || max(config.Width, config.Height) > iconLargest {
		return nil, errors.New("the picture is empty or too large")
	}
	picture, _, err := image.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	return imaging.PNG(imaging.Square(picture, appIconSize, 1, color.Transparent))
}
