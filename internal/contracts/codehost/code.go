package codehost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"kam/internal/platform/outside"
	"kam/internal/platform/product"
	"net/http"
	"strconv"
	"time"
)

type Code interface {
	// Source finds a repository with the newest commit of its main branch.
	Source(ctx context.Context, id int64) (Source, error)
	// Archive is the whole repository at one commit, as a packed tar file with one folder around everything.
	Archive(ctx context.Context, from Source) (io.ReadCloser, error)
	History(ctx context.Context, from Source, file string) ([]Past, error)
	// FileURL is the address of a file at the commit. Without a line, it is for the whole file.
	FileURL(from Source, file string, line int) string
	// Look finds a repository as the account sees it. Open means that everyone in the world can read it.
	Look(ctx context.Context, id int64) (path string, open bool, err error)
	// Discussion reads an issue or a pull request, with the number that kam keeps.
	Discussion(ctx context.Context, from Repository, kind string, number int64) (Discussion, error)
	SubjectURL(path, kind string, number int64) string
	// File reads a text file of a repository at a commit, up to 1 MiB of whole lines. ErrNotText for anything else.
	File(ctx context.Context, path, commit, file string) (string, error)
	// Summary reads the title, state and author of an issue or a pull request, by the number people see.
	Summary(ctx context.Context, path, kind string, number int64) (Summary, error)
}

// Source is a repository at one commit. Open means that everyone in the world can read it.
type Source struct {
	ID                   int64
	Path, Branch, Commit string
	Open                 bool
}

type Past struct {
	Hash, Message, Who string
	At                 time.Time
}

const (
	MaxArchive = 150 << 20
	PastShown  = 15
)

var ErrEmpty = errors.New("the repository has no commit")

// ErrPacked means that the code did not arrive whole, mostly because there is too much of it.
var ErrPacked = errors.New("the repository could not be unpacked")

var ErrTooMany = errors.New("too many repositories for one answer")

func OpenCode(kind, address, token string) (Code, error) {
	host, err := Open(kind, address, token)
	if err != nil {
		return nil, err
	}
	return host.(Code), nil
}

func Download(ctx context.Context, service outside.Service, path string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, service.URL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", product.Name)
	res, err := service.Large(ctx, MaxArchive).Do(req)
	if err != nil {
		return nil, err
	}
	return OpenArchive(res)
}

func OpenArchive(res *http.Response) (io.ReadCloser, error) {
	switch {
	case res.StatusCode == http.StatusOK:
		return res.Body, nil
	case res.StatusCode == http.StatusUnauthorized:
		res.Body.Close()
		return nil, ErrSignIn
	case res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusNotFound:
		res.Body.Close()
		return nil, ErrHidden
	}
	res.Body.Close()
	return nil, fmt.Errorf("the host answered %d", res.StatusCode)
}

// Lined adds a line mark to the address of a file, such as #L12. Line 0 leaves it out.
func Lined(address, mark string, line int) string {
	if line > 0 {
		return address + mark + strconv.Itoa(line)
	}
	return address
}
