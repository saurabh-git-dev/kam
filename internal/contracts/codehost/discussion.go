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

// Discussion is an issue or a pull request as one person reads it: what it says, what people said about it and what
// it changes.
type Discussion struct {
	Title, State, Author, Branch, Body string
	Files                              []ChangedFile
	Comments                           []Note
	// More says that the host has more files or comments than were read.
	More bool
}

// ChangedFile is one file that a pull request changes.
type ChangedFile struct {
	Name, Status   string
	Added, Removed int
	Patch          string
}

// Note is a comment or a review. File is set for a comment on a line of the changes.
type Note struct {
	Who, File, Text string
	At              time.Time
}

const (
	// NotesRead is how many comments, reviews or files are read of each kind.
	NotesRead = 100
	maxDiff   = 4 << 20
)

// ReviewText puts the decision of a review before its text.
func ReviewText(state, text string) string {
	switch strings.ToUpper(state) {
	case "APPROVED":
		return strings.TrimSpace("Approved. " + text)
	case "CHANGES_REQUESTED", "REQUEST_CHANGES":
		return strings.TrimSpace("Asked for changes. " + text)
	}
	return text
}

// Tidy leaves out empty comments and puts the rest in the order they were written.
func (d *Discussion) Tidy() {
	d.Comments = slices.DeleteFunc(d.Comments, func(n Note) bool { return strings.TrimSpace(n.Text) == "" })
	slices.SortStableFunc(d.Comments, func(a, b Note) int { return a.At.Compare(b.At) })
}

// Counted fills in the lines that a patch adds and removes.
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

// SplitDiff cuts a unified diff of git into its files.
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

// ReadText reads an answer that is not JSON, such as a diff. cut says that there was more.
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
		// Only whole lines.
		raw, cut = raw[:strings.LastIndexByte(string(raw[:maxDiff]), '\n')+1], true
	}
	return string(raw), cut, err
}
