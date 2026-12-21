package outside

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Client sends requests to a service that an admin chose. It signs them in, keeps the rules about addresses and does
// not follow redirects.
func (s Service) Client(ctx context.Context) *http.Client {
	client, _ := s.client(ctx)
	return client
}

func (s Service) Large(ctx context.Context, most int64) *http.Client {
	client, way := s.client(ctx)
	way.most = most
	return client
}

func BaseAddress(typed string) (string, error) {
	address, err := Address(typed)
	if err != nil {
		return "", Problem("Use a full address, such as https://git.example.com.")
	}
	u, err := url.Parse(address)
	if err != nil || u.RawQuery != "" || u.ForceQuery {
		return "", Problem("Use a full address, such as https://git.example.com.")
	}
	u.Host = strings.ToLower(u.Host)
	return strings.TrimRight(u.String(), "/"), nil
}

func Forbidden(err error) bool { return errors.Is(err, errTarget) }
