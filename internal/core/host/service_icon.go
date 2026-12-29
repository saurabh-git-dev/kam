package host

import (
	"context"
	"errors"

	"kam/internal/platform/web"

	"github.com/jackc/pgx/v5"
)

// The settings make this size of a logo when it is uploaded, and the web app has the product's own under the same name.
const appIcon = "icon-512.png"

func (c hostCore) AppIcon(ctx context.Context) ([]byte, error) {
	logo, err := c.s.Queries.WorkspaceLogo(ctx, appIcon)
	if errors.Is(err, pgx.ErrNoRows) {
		return web.File(appIcon)
	}
	return logo, err
}
