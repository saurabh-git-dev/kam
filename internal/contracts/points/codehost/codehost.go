// Package codehost gives every place that keeps code the same shape. The rest of kam does not need to know which host
// it talks to. A host reached through an app, such as GitHub through its App, has its provider answer for it through
// AppAccess.
package codehost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"kam/internal/platform/outside"
	"kam/internal/platform/product"
)

const (
	Issue       = "issue"
	PullRequest = "pull_request"
	Branch      = "branch"
	Commit      = "commit"
)

var (
	ErrSignIn = errors.New("the host did not accept the token")
	// ErrHidden means that it is not there, or that this account may not see it. A host does not tell which.
	ErrHidden    = errors.New("not there, or not for this account")
	ErrSignature = errors.New("the signature is not right")
	ErrUnknown   = errors.New("no supported host is at this address")
	// ErrAddress means that the host may not send messages to the address of kam. A host may join an outside.Problem
	// to it that says what to change there.
	ErrAddress = errors.New("the host does not accept the address of the webhook")
)

type Account struct {
	ID    int64
	Login string
}

type Repository struct {
	ID   int64
	Path string // owner/name
	// Admin reports whether the account may add a webhook.
	Admin bool
}

// Subject is an issue or a pull request. A merge request is a pull request too.
type Subject struct {
	Kind string
	// Number is below zero for a merge request of GitLab, because an issue there can have the same number.
	Number    int64
	Title     string
	Body      string
	State     string // open, draft, closed or merged
	Branch    string
	UpdatedAt time.Time
	// Confidential is set when not everyone who can open the repository may read it.
	Confidential bool
}

type Change struct{ Hash, Message string }

// Ref is a branch or a commit as the host knows it: a branch by its whole name, a commit by its whole hash, with its
// message.
type Ref struct{ Kind, Name, Message string }

// Only the parts that kam uses are filled in.
type Event struct {
	Name string
	// Delivery is the ID the host gives each message, the same when it sends one again. Empty when it gives none.
	Delivery   string
	Repository Repository
	Subject    *Subject
	Removed    bool // The subject is gone.
	Branch     string
	Gone       bool // The branch is gone.
	Changes    []Change
}

// deliveryID is a delivery ID that is safe to keep. Anything else is left out.
var deliveryID = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,100}$`)

func Delivery(id string) string {
	if deliveryID.MatchString(id) {
		return id
	}
	return ""
}

type Host interface {
	Account(context.Context) (Account, error)
	// Repositories lists what the account owns or works on, and not everything that is public.
	Repositories(context.Context) ([]Repository, error)
	Repository(ctx context.Context, id int64) (Repository, error)
	// Readable gives those of the numbers that the account may read. Someone can open a repository and still not read
	// everything in it. Where a host cannot tell how they are now, only the kind and the number are filled in.
	Readable(ctx context.Context, from Repository, kind string, numbers []int64) ([]Subject, error)
	// ReadsCode reports whether the account may see branches and commits.
	ReadsCode(ctx context.Context, from Repository) (bool, error)
	Subject(ctx context.Context, path, kind string, number int64) (Repository, Subject, error)
	Reviewed

	Watch(ctx context.Context, path, address, secret string) (int64, error)
	Unwatch(ctx context.Context, path string, hook int64) error
	// Event reads a message after it checked the signature. It needs no account.
	Event(header http.Header, body []byte, secret string) (Event, error)

	// ParseURL reads the web address of an issue, a pull request, a branch or a commit: a number for the first two, a
	// ref for the others. A branch's ref can go on into a folder, because a name can hold a slash: FindRef tells
	// where the name ends.
	ParseURL(typed string) (path, kind string, number int64, ref string, ok bool)
	RefFinder
	SubjectURL(path, kind string, number int64) string
	RefURL(path, kind, ref string) string
}

type RefFinder interface {
	// FindRef reads a branch or a commit that ParseURL read, as the account sees it, with its repository. ErrHidden
	// when it is not there or not for this account.
	FindRef(ctx context.Context, path, kind, ref string) (Repository, Ref, error)
}

// maxBranchParts is how many parts of a ref are tried as the name of a branch: a name is rarely that deep.
const maxBranchParts = 12

// FindBranch finds the branch that a ref read from an address names, trying the longest name first: a name can hold a
// slash, and what follows it is a folder. look reads one name, and gives ErrHidden when there is no such branch.
func FindBranch(ref string, look func(name string) (Ref, error)) (Ref, error) {
	parts := strings.Split(ref, "/")
	for end := min(len(parts), maxBranchParts); end > 0; end-- {
		found, err := look(strings.Join(parts[:end], "/"))
		if !errors.Is(err, ErrHidden) {
			return found, err
		}
	}
	return Ref{}, ErrHidden
}

func Open(kind, address, token string) (Host, error) {
	if d, ok := Lookup(kind); ok && d.Open != nil {
		return d.Open(address, token)
	}
	return nil, ErrUnknown
}

// Detect says which kind of host that an admin connects answers at an address, asking each driver in order.
func Detect(ctx context.Context, address, token string) (string, error) {
	for _, d := range Connected() {
		found, err := d.Detect(ctx, address, token)
		if err != nil {
			return "", err
		}
		if found {
			return d.ID, nil
		}
	}
	return "", ErrUnknown
}

type Said struct {
	Status           int
	Message, Version string
}

func Probe(ctx context.Context, service outside.Service, path string) (Said, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, service.URL+path, nil)
	if err != nil {
		return Said{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", product.Name)
	res, err := service.Client(ctx).Do(req)
	if err != nil {
		return Said{}, err
	}
	defer res.Body.Close()
	if res.StatusCode/100 == 5 {
		return Said{}, fmt.Errorf("the host answered %d", res.StatusCode)
	}
	answer := Said{Status: res.StatusCode}
	if json.NewDecoder(res.Body).Decode(&answer) != nil {
		return Said{}, nil // A page of something else.
	}
	return answer, nil
}

// Ask calls the API of a host: input goes as JSON and the answer is read into output. It gives the status.
func Ask(ctx context.Context, service outside.Service, method, path string, input, output any) (int, error) {
	var body io.Reader
	if input != nil {
		raw, err := json.Marshal(input)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, service.URL+path, body)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", product.Name)
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := service.Client(ctx).Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized:
		return res.StatusCode, ErrSignIn
	case res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone,
		// The old name of a moved repository. kam does not follow it, as on GitHub.
		res.StatusCode/100 == 3:
		return res.StatusCode, ErrHidden
	case res.StatusCode/100 != 2:
		return res.StatusCode, fmt.Errorf("the host answered %d", res.StatusCode)
	case output == nil:
		return res.StatusCode, nil
	}
	return res.StatusCode, json.NewDecoder(res.Body).Decode(output)
}

func Below(start, typed string) (string, bool) {
	own, err := url.Parse(start)
	u, wrong := url.Parse(strings.TrimSpace(typed))
	if err != nil || wrong != nil || u.Scheme != own.Scheme || !strings.EqualFold(u.Host, own.Host) || u.User != nil {
		return "", false
	}
	return strings.CutPrefix(u.Path, own.Path)
}

func Escaped(name string) string {
	parts := strings.Split(name, "/")
	for i, one := range parts {
		parts[i] = url.PathEscape(one)
	}
	return strings.Join(parts, "/")
}

// Segments of a path from a person or a host. They cannot leave the repository.
func RepositoryPath(path string) string {
	owner, name, _ := strings.Cut(path, "/")
	return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name)
}

// Signed turns the number of a merge request around, and back again.
func Signed(kind string, number int64) int64 {
	if kind == PullRequest {
		return -number
	}
	return number
}
