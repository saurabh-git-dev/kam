package outside

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"time"

	"kam/internal/platform/product"
)

// Post sends a message to an address that an admin chose and returns the status. The answer itself is not read.
func Post(ctx context.Context, address string, headers []Header, body []byte) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, _ := Service{URL: address, Headers: headers}.client(ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", product.Name)
	res, err := client.Do(req)
	if errors.Is(err, errTarget) {
		return 0, Problem(product.Name + " may not send to this address. Outside your own network, it has to start with https.")
	}
	if err != nil {
		return 0, err
	}
	res.Body.Close()
	return res.StatusCode, nil
}
