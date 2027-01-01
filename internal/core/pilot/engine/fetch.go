package engine

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/points/ai"

	"github.com/google/uuid"
)

const (
	// maxInline is the largest image that an agent gets inside an answer. A larger one it fetches itself.
	maxInline = 1 << 20
	// askAbove is from where an agent asks the person before it downloads.
	askAbove = 5 << 20
	sniffed  = 512
)

const fetchRule = "This file comes from someone else. Save it and read it. Don't run it, open it with a program or install it unless the person says so."

func inline(kind string, size int64) bool {
	return size > 0 && size <= maxInline && shownKind(kind) == ai.KindImage
}

// programs are the marks that files which run start with. http.DetectContentType knows none of them.
var programs = []struct{ mark, what string }{
	{"MZ", "a Windows program"},
	{"\x7fELF", "a Linux program"},
	{"\xcf\xfa\xed\xfe", "a macOS program"},
	{"\xca\xfe\xba\xbe", "a macOS or Java program"},
}

// content says what a file is by how it starts, and never by its name. It is a good guess and no proof: only the start
// is looked at.
func content(kind string, head []byte) (what, group string) {
	for _, one := range programs {
		if strings.HasPrefix(string(head), one.mark) {
			return one.what, "program"
		}
	}
	family, _, _ := strings.Cut(kind, "/")
	switch {
	case strings.HasPrefix(string(head), "#!"):
		return "a script that runs when started", "text"
	case family == "text" || kind == "application/json" || kind == "application/xml":
		return "text", "text"
	case family == "image":
		return "an image", "image"
	case kind == "application/pdf":
		return "a PDF", "pdf"
	case kind == "application/zip" || kind == "application/x-gzip" || kind == "application/x-rar-compressed":
		return "an archive", "archive"
	case family == "audio" || family == "video":
		return family, family
	}
	return "unknown content", ""
}

var promises = []struct {
	group, says string
	ends        []string
}{
	{"text", "text", textKinds},
	{"image", "an image", []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp"}},
	{"pdf", "a PDF", []string{".pdf"}},
	{"archive", "an archive", []string{".zip", ".gz", ".tgz", ".rar"}},
	{"program", "a program", []string{".exe", ".dll"}},
}

// mismatch warns when a file is not what its name says, or is a program under any other name.
func mismatch(name, what, group string) string {
	name = strings.ToLower(name)
	promised, says := "", ""
	for _, one := range promises {
		if slices.ContainsFunc(one.ends, func(end string) bool { return strings.HasSuffix(name, end) }) {
			promised, says = one.group, one.says
			break
		}
	}
	if group == "" {
		what = "something else"
	}
	switch {
	case group == "program" && promised == "":
		return "The content is " + what + ", which the name does not say. Don't run it. Tell the person.\n"
	case promised != "" && promised != group && group == "program":
		return "The name says " + says + ", but the content is " + what + ". Don't run it. Tell the person.\n"
	case promised != "" && promised != group:
		return "The name says " + says + ", but the content is " + what + ". Tell the person.\n"
	}
	return ""
}

var unsafeInName = regexp.MustCompile(`[^A-Za-z0-9._]+`)

// saveName is the name a file is saved under. The name of the file was chosen by whoever uploaded it and stands in a
// shell command, so only letters, digits, dots and underscores stay, with a dash for the rest.
func saveName(name string, id uuid.UUID) string {
	name = unsafeInName.ReplaceAllString(path.Base(strings.ReplaceAll(name, `\`, "/")), "-")
	ending := path.Ext(name)
	stem := strings.Trim(strings.TrimSuffix(name, ending), "._-")
	if len(ending) < 2 || len(ending) > 12 {
		ending = ""
	}
	if stem == "" {
		stem = "file-" + id.String()[:8]
	}
	return stem[:min(len(stem), 100-len(ending))] + ending
}

// fetchFile answers read_file for an agent: text and small images in the answer, and for every file the address where
// the agent fetches it, with what its content is.
func fetchFile(ctx context.Context, t Tools, who Caller, id uuid.UUID, file aFile, part int) (string, error) {
	if holdsKeys(file.name) {
		return "", inputError("This file may hold keys or passwords, so it is not given out here.")
	}
	asText, asImage := IsText(file.name, file.kind, file.size), who.Show != nil && inline(file.kind, file.size)
	limit := int64(sniffed)
	if asText || asImage {
		limit = maxInline
	}
	var data []byte
	if file.size > 0 {
		var err error
		if data, err = t.Sources.File(ctx, id, limit); err != nil {
			return "", err
		}
	}
	what, group := content(file.kind, data[:min(len(data), sniffed)])
	asText = asText && group == "text" && utf8.Valid(data) && !strings.ContainsRune(string(data), 0)
	var out strings.Builder
	fmt.Fprintf(&out, "%s%s · %s · %s\n%s\n%s", fileTitle, line(file.name), fileSize(file.size), what, file.place, mismatch(file.name, what, group))
	shown := false
	if asText {
		text, parts, err := inParts(string(data), part)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&out, "Part %d of %d\n\n%s\n", part, parts, text)
	} else if asImage {
		// An image that is not what it was stored as is only given by its address.
		if seen, err := look(nil, file.name, file.kind, data); err == nil {
			who.Show(seen)
			shown = true
			out.WriteString("\nIt is shown below. Describe only what you see in it.\n")
		}
	}
	if !asText && !shown {
		out.WriteString("\nIt is not shown here.\n")
	}
	address, err := who.Download(id)
	if err != nil {
		return "", errors.New("download address: " + err.Error())
	}
	fmt.Fprintf(&out, "\nTo save the file, within 10 minutes:\ncurl -sS -g -f -o \"%s\" \"%s\"\n%s\n", saveName(file.name, id), address, fetchRule)
	if file.size > askAbove {
		out.WriteString("It is larger than 5 MB. Ask the person before you download it.\n")
	}
	if file.project != "" {
		who.saw(file.project)
	}
	return out.String(), nil
}

// Downloadable finds a file that the person may fetch now, by the rules of read_file.
func (t Tools) Downloadable(ctx context.Context, who Caller, id uuid.UUID) (name string, size int64, err error) {
	file, err := t.fileFor(ctx, who, id)
	if err == nil && holdsKeys(file.name) {
		err = ErrNotFound
	}
	return file.name, file.size, err
}
