package codehost

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"kam/internal/platform/outside"
	"kam/internal/platform/product"
)

type Discussion struct {
	Title, State, Author, Branch, Body string
	Files                              []ChangedFile
	Comments                           []Note
	// More says that the host has more files or comments than were read.
	More bool
}

type ChangedFile struct {
	Name, Status   string
	Added, Removed int
	Patch          string
}

// File is set for a comment on a line of the changes.
type Note struct {
	Who, File, Text string
	At              time.Time
}

const (
	NotesRead = 100
	maxDiff   = 4 << 20
)

func ReviewText(state, text string) string {
	switch strings.ToUpper(state) {
	case "APPROVED":
		return strings.TrimSpace("Approved. " + text)
	case "CHANGES_REQUESTED", "REQUEST_CHANGES":
		return strings.TrimSpace("Asked for changes. " + text)
	}
	return text
}

func (d *Discussion) Tidy() {
	d.Comments = slices.DeleteFunc(d.Comments, func(n Note) bool { return strings.TrimSpace(n.Text) == "" })
	slices.SortStableFunc(d.Comments, func(a, b Note) int { return a.At.Compare(b.At) })
}

func Counted(file ChangedFile) ChangedFile {
	for line := range strings.SplitSeq(file.Patch, "\n") {
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
		case strings.HasPrefix(line, "+"):
			file.Added++
		case strings.HasPrefix(line, "-"):
			file.Removed++
		}
	}
	return file
}

func SplitDiff(diff string) []ChangedFile {
	var files []ChangedFile
	var patch strings.Builder
	end := func() {
		if len(files) > 0 {
			files[len(files)-1].Patch = strings.TrimSuffix(patch.String(), "\n")
			files[len(files)-1] = Counted(files[len(files)-1])
		}
		patch.Reset()
	}
	scan := bufio.NewScanner(strings.NewReader(diff))
	scan.Buffer(make([]byte, 64<<10), maxDiff)
	for scan.Scan() {
		line := scan.Text()
		if rest, ok := strings.CutPrefix(line, "diff --git a/"); ok {
			end()
			name := rest
			if i := strings.LastIndex(rest, " b/"); i >= 0 {
				name = rest[i+3:]
			}
			files = append(files, ChangedFile{Name: name, Status: "modified"})
			continue
		}
		if len(files) == 0 {
			continue
		}
		last := &files[len(files)-1]
		switch {
		case patch.Len() == 0 && strings.HasPrefix(line, "new file mode"):
			last.Status = "added"
		case patch.Len() == 0 && strings.HasPrefix(line, "deleted file mode"):
			last.Status = "removed"
		case patch.Len() == 0 && strings.HasPrefix(line, "rename from"):
			last.Status = "renamed"
		case strings.HasPrefix(line, "@@") || patch.Len() > 0:
			patch.WriteString(line + "\n")
		}
	}
	end()
	return files
}

// cut says that there was more.
func ReadText(ctx context.Context, service outside.Service, path string) (text string, cut bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, service.URL+path, nil)
	if err != nil {
		return "", false, err
	}
	req.Header.Set("User-Agent", product.Name)
	res, err := service.Large(ctx, maxDiff+1).Do(req)
	if err != nil {
		return "", false, err
	}
	body, err := OpenArchive(res)
	if err != nil {
		return "", false, err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, maxDiff+1))
	if len(raw) > maxDiff {
		raw, cut = raw[:strings.LastIndexByte(string(raw[:maxDiff]), '\n')+1], true
	}
	return string(raw), cut, err
}
