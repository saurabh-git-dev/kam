package codehosts

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"kam/internal/contracts/codehost"
	"kam/internal/core/app"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// PreviewCodeInput is the address of a link in a description, a comment or a wiki page.
type PreviewCodeInput struct {
	URL string `json:"url,omitempty" check:"max=4096"`
}

// CodePreviewAnswer is what a link to a code host shows, read with the caller's own account at that host. Shown is
// false, with nothing else, when the link is not at GitHub or a connected host, when the caller has no account there,
// or when the host does not let them see it: then the link stays a plain link.
type CodePreviewAnswer struct {
	Shown      bool         `json:"shown"`
	Kind       string       `json:"kind,omitempty" enum:"lines,issue,pull_request"`
	Host       string       `json:"host,omitempty"`
	HostKind   string       `json:"hostKind,omitempty" enum:"github,@codehost"`
	Repository string       `json:"repository,omitempty"`
	Lines      *CodeLines   `json:"lines,omitempty"`
	Subject    *CodeSubject `json:"subject,omitempty"`
}

// CodeLines are lines First to Last of a file at a commit. More counts the lines of the range that were left out,
// because a preview shows at most maxPreviewLines.
type CodeLines struct {
	Path   string `json:"path"`
	Commit string `json:"commit"`
	First  int    `json:"first"`
	Last   int    `json:"last"`
	Text   string `json:"text"`
	More   int    `json:"more"`
}

// CodeSubject is an issue or a pull request, as its card shows it.
type CodeSubject struct {
	Number int64  `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state" enum:"open,draft,closed,merged"`
	Author string `json:"author"`
}

const (
	maxPreviewLines = 200
	previewKept     = time.Minute
	previewsKept    = 2000
)

// previews keeps answers briefly, per person, so that a page that shows the same link again does not ask the host
// again. Nothing is stored beyond this process.
var previews = struct {
	sync.Mutex
	kept map[string]keptPreview
}{kept: map[string]keptPreview{}}

type keptPreview struct {
	answer CodePreviewAnswer
	until  time.Time
}

// PreviewCode shows the lines, issue or pull request that a link points to, when the caller may see them. It never
// calls AI and keeps nothing. It is a POST, so addresses stay out of request logs.
func (s Handlers) PreviewCode(c *gin.Context) {
	var input PreviewCodeInput
	if !base.Bind(c, &input) {
		return
	}
	person := base.Me(c)
	key := person.ID.String() + "\x00" + input.URL
	now := time.Now()
	previews.Lock()
	kept, ok := previews.kept[key]
	previews.Unlock()
	if ok && now.Before(kept.until) {
		c.JSON(http.StatusOK, kept.answer)
		return
	}
	answer := s.previewCode(c, person, input.URL)
	previews.Lock()
	if len(previews.kept) >= previewsKept {
		clear(previews.kept)
	}
	previews.kept[key] = keptPreview{answer, now.Add(previewKept)}
	previews.Unlock()
	c.JSON(http.StatusOK, answer)
}

// previewCode finds the host of the link and the caller's own account there.
func (s Handlers) previewCode(c *gin.Context, person app.Person, typed string) CodePreviewAnswer {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	places, err := s.Service.Places(ctx)
	if err != nil {
		return CodePreviewAnswer{}
	}
	for _, place := range places {
		link, ok := place.ReadLink(typed)
		if !ok {
			continue
		}
		// The person's own account reaches only what they may open; on GitHub, only what the App is installed on.
		code, err := place.Reader(ctx, person)
		if err != nil || code == nil {
			return CodePreviewAnswer{}
		}
		return preview(ctx, code, link, place.Name(), place.Kind())
	}
	return CodePreviewAnswer{}
}

// preview reads the link with one account. Whatever the host refuses or fails to give leaves the link plain.
func preview(ctx context.Context, code codehost.Code, link codehost.Link, host, kind string) CodePreviewAnswer {
	answer := CodePreviewAnswer{Shown: true, Kind: link.Kind, Host: host, HostKind: kind, Repository: link.Path}
	if link.Kind == codehost.Lines {
		file, err := code.File(ctx, link.Path, link.Commit, link.File)
		if err != nil {
			if !errors.Is(err, codehost.ErrHidden) && !errors.Is(err, codehost.ErrNotText) && !errors.Is(err, codehost.ErrSignIn) {
				logPreview(host, err)
			}
			return CodePreviewAnswer{}
		}
		lines := strings.Split(strings.TrimSuffix(file, "\n"), "\n")
		if link.First > len(lines) {
			return CodePreviewAnswer{}
		}
		last := min(link.Last, len(lines))
		shown := min(last, link.First+maxPreviewLines-1)
		answer.Lines = &CodeLines{Path: link.File, Commit: link.Commit, First: link.First, Last: shown,
			Text: strings.Join(lines[link.First-1:shown], "\n"), More: last - shown}
		return answer
	}
	summary, err := code.Summary(ctx, link.Path, link.Kind, link.Number)
	if err != nil {
		if !errors.Is(err, codehost.ErrHidden) && !errors.Is(err, codehost.ErrSignIn) {
			logPreview(host, err)
		}
		return CodePreviewAnswer{}
	}
	answer.Kind = summary.Kind
	answer.Subject = &CodeSubject{Number: link.Number, Title: summary.Title, State: summary.State, Author: summary.Author}
	return answer
}

// logPreview notes a host that failed in a way other than refusing. The address stays out of the log.
func logPreview(host string, err error) {
	log.Printf("Previewing a link at %s: %v", host, err)
}
