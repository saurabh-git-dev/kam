package linkpreview

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"kam/internal/platform/product"
)

const maxDocument = 16 << 10

// Document reads a small JSON file from a public address, with the same protection as Read. Redirects are not followed,
// because the address itself is what vouches for the file.
func (c *Client) Document(ctx context.Context, address string) ([]byte, error) {
	if !strings.HasPrefix(address, "https://") {
		return nil, ErrNotOpened
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", product.Name+"/1.0")
	client := *c.http
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	kind, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if response.StatusCode != 200 || kind != "application/json" && !strings.HasSuffix(kind, "+json") {
		return nil, errors.New("the address does not return a JSON file")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxDocument+1))
	if err == nil && len(body) > maxDocument {
		err = errors.New("the file is too large")
	}
	return body, err
}
