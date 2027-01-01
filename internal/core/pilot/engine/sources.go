package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/points/codehost"
	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Sources are things outside the database that belong to a work item. Each is read with the access of the person who asks.
type Sources interface {
	// File reads a stored file. The caller has checked that the person may open it.
	File(ctx context.Context, id uuid.UUID, limit int64) ([]byte, error)
	// Code lists the issues and pull requests that are linked to an item, on every code host. What the person cannot
	// read is left out.
	Code(ctx context.Context, who Caller, project string, item uuid.UUID) (CodeLinks, error)
	ReadCode(ctx context.Context, who Caller, link CodeLink) (CodeWork, error)
	// Repositories lists those of the projects in who.Source that the person can open. missing means that there are more
	// on a host where this person has no account.
	Repositories(ctx context.Context, who Caller) (found []Repository, missing bool, err error)
	// OtherRepositories lists, for a private chat, the repositories outside those of who.Source that the workspace's
	// hosts reach and the person's own accounts can open. Their code is checked only when it is read. unlinked names the
	// hosts where the person has no account that works.
	OtherRepositories(ctx context.Context, who Caller) (found []Repository, unlinked []string, err error)
	Codebase(ctx context.Context, who Caller, from Repository) (*Codebase, error)
	SourceHistory(ctx context.Context, who Caller, from Repository, file string) ([]codehost.Past, error)
}

var ErrNoAccount = errors.New("no linked account")

// ErrCannotRead means that a repository does not exist, or the person's account cannot open it. Hosts do not say which.
var ErrCannotRead = errors.New("the repository cannot be read")

// CodeLink is an issue or a pull request on one host. Open means that everyone in the world can read its repository.
type CodeLink struct {
	Host             uuid.UUID
	HostName, Path   string
	Repository       int64
	Number           int64
	Kind, URL, Title string
	State            string
	Open             bool
}

// CodeLinks are what is linked to an item. Unlinked names the hosts where the person has no account, and Unreached
// those that did not answer, so that what is linked there is missing.
type CodeLinks struct {
	Links               []CodeLink
	Unlinked, Unreached []string
}

type (
	CodeWork    = codehost.Discussion
	CodeFile    = codehost.ChangedFile
	CodeComment = codehost.Note
)

const (
	maxFile  = 1 << 20
	maxPatch = 4000
)

var madeFiles = []string{"package-lock.json", "pnpm-lock.yaml", "yarn.lock", "go.sum", "cargo.lock", "composer.lock", "poetry.lock", "uv.lock"}

var textKinds = []string{".txt", ".md", ".markdown", ".log", ".csv", ".tsv", ".json", ".yaml", ".yml", ".toml", ".ini", ".conf", ".xml", ".html", ".css", ".sql", ".sh", ".ps1", ".go", ".py", ".js", ".ts", ".tsx", ".jsx",
	".java", ".kt", ".rb", ".rs", ".c", ".h", ".cpp", ".cs", ".php", ".swift", ".diff", ".patch", ".env.example", ".dockerfile"}

// keyFile finds files that exist to hold credentials. They are never read.
var keyFile = regexp.MustCompile(`(?i)(?:^|/)(?:\.env(?:\.[\w-]+)*|[\w.-]+\.env|id_(?:rsa|dsa|ecdsa|ed25519)|\.npmrc|\.netrc|\.pgpass|credentials(?:\.json)?)$|\.(?:pem|key|p12|pfx|jks|keystore)$`)

func holdsKeys(name string) bool {
	return keyFile.MatchString(name) && !strings.HasSuffix(strings.ToLower(name), ".example")
}

func isTextType(name, kind string) bool {
	name = strings.ToLower(name)
	return strings.HasPrefix(kind, "text/") || slices.ContainsFunc(textKinds, func(end string) bool { return strings.HasSuffix(name, end) }) || kind == "application/json" || kind == "application/xml"
}

// IsText says whether a file is text that kam reads itself, for any model.
func IsText(name, kind string, size int64) bool {
	return !holdsKeys(name) && size > 0 && size <= maxFile && isTextType(name, kind)
}

// itemFiles are the files of a work item by the comment they are on, 0 for the item itself. It is nil without Sources.
func (t Tools) itemFiles(ctx context.Context, who Caller, project string, item uuid.UUID) (map[int64][]items.ListAttachmentsRow, error) {
	if t.Sources == nil {
		return nil, nil
	}
	files, err := items.ListAttachments(ctx, t.DB, items.ListAttachmentsParams{ItemID: item, Key: project, Actor: who.Person})
	if err != nil {
		return nil, err
	}
	byComment := map[int64][]items.ListAttachmentsRow{}
	for _, file := range files {
		byComment[file.CommentID] = append(byComment[file.CommentID], file)
	}
	return byComment, nil
}

// fileLines lists files with what read_file does with each, every line after indent. Every file can be attached as a
// copy. Only where the project allows it can it be read.
func fileLines(out *strings.Builder, who Caller, project, indent string, files []items.ListAttachmentsRow) {
	mayRead := slices.Contains(who.Files, project)
	for i, file := range files {
		if i == 0 {
			out.WriteString(indent + "Files:\n")
		}
		if i == maxRows {
			fmt.Fprintf(out, "%s[%d more files not shown]\n", indent, len(files)-maxRows)
			break
		}
		fmt.Fprintf(out, "%s%s · %s · ID %s", indent, line(file.FileName), fileSize(file.SizeBytes), file.ID)
		switch {
		case !mayRead:
			out.WriteString(" · can be attached, but not read\n")
		case who.Download == nil || holdsKeys(file.FileName) || IsText(file.FileName, file.MediaType, file.SizeBytes):
			out.WriteString(" · " + whatReadFileDoes(who.Reads, file.FileName, file.MediaType, file.SizeBytes) + "\n")
		case inline(file.MediaType, file.SizeBytes):
			out.WriteString(" · read_file shows it\n")
		default:
			out.WriteString(" · read_file gives an address to save it\n")
		}
	}
}

// sources are the item's own files and its linked code. The files of comments are under the comments.
func (t Tools) sources(ctx context.Context, who Caller, project string, item uuid.UUID, files []items.ListAttachmentsRow) (string, error) {
	var out strings.Builder
	if len(files) > 0 {
		out.WriteString("\n")
		fileLines(&out, who, project, "", files)
	}
	if t.Sources != nil && slices.Contains(who.Code, project) {
		found, err := t.Sources.Code(ctx, who, project, item)
		if err != nil {
			return "", err
		}
		for _, host := range found.Unlinked {
			fmt.Fprintf(&out, "\n%s: this person has no linked account there, so the issues and pull requests linked on it can't be read. They can link it under Integrations.\n", line(host))
		}
		for _, host := range found.Unreached {
			fmt.Fprintf(&out, "\n%s could not be reached, so the issues and pull requests linked on it are missing here.\n", line(host))
		}
		if links := found.Links; len(links) > 0 {
			out.WriteString("\nLinked issues and pull requests (read them with read_linked):\n")
			for _, link := range links[:min(len(links), maxRows)] {
				if who.Shared && !link.Open {
					fmt.Fprintf(&out, "%s (not everyone who reads your answer can open it, so refer to it by this address only)\n", link.URL)
					continue
				}
				fmt.Fprintf(&out, "%s · %s · %s · %s · %s\n", line(link.HostName), strings.ReplaceAll(link.Kind, "_", " "), line(link.Title), link.State, link.URL)
			}
		}
	}
	return out.String(), nil
}

func fileSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d bytes", size)
	}
	if size < 1<<20 {
		return fmt.Sprintf("%d KB", (size+1023)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(size)/(1<<20))
}

const leftOut = "[left out: likely a password or key]"

var (
	privateKey = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY.*?(?:-----END[^\n]*|\z)`)
	// keyLine is a line of a key whose beginning is not in the text, as in a part of a diff.
	keyLine      = regexp.MustCompile(`(?m)^[+\- ]?[A-Za-z0-9+/=]{60,}$`)
	addressLogin = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)[^\s/:@]*:[^\s/@]+@`)
	// secretValue finds settings such as DB_PASSWORD=value and "apiKey": "value". A call such as token := next() stays.
	secretValue = regexp.MustCompile(`(?im)((?:password|passwd|passphrase|secret|token|api[ _-]?key|access[ _-]?key|private[ _-]?key|credential)\w*["']?[ \t]*(?::=|=>|[:=])[ \t]*)(?:"[^"\n]{4,}"|'[^'\n]{4,}'|[^\s"'(\[{]{4,}([\s,;]|$))`)
)

// redact removes likely credentials from a file or a diff and keeps the rest, where clean would drop the whole text.
func redact(text string) string {
	text = privateKey.ReplaceAllString(strings.ReplaceAll(text, "\r\n", "\n"), leftOut)
	text = keyLine.ReplaceAllString(text, leftOut)
	text = secretValue.ReplaceAllString(text, "${1}"+leftOut+"${2}")
	text = addressLogin.ReplaceAllString(text, "${1}"+leftOut+"@")
	lines := strings.Split(text, "\n")
	for i, one := range lines {
		lines[i] = support.LeaveOutSecrets(one)
	}
	return strings.Join(lines, "\n")
}

func shorten(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	return string([]rune(text)[:limit]) + "\n[Shortened]"
}

// inParts cuts a long text. Likely credentials are removed before, so a cut can never hide half of one.
func inParts(text string, part int) (string, int, error) {
	body := []rune(strings.TrimSpace(redact(text)))
	parts := max(1, (len(body)+maxText-1)/maxText)
	if part < 1 || part > parts {
		return "", 0, inputError(fmt.Sprintf("This has %d parts.", parts))
	}
	from := (part - 1) * maxText
	return string(body[from:min(len(body), from+maxText)]), parts, nil
}

const fileTitle = "File: "

func readFile(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	input := struct {
		ID   string
		Part int
	}{Part: 1}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	id, err := uuid.Parse(input.ID)
	if err != nil {
		return "", inputError("Use a file ID from get_item or from the files the person added.")
	}
	file, err := t.fileFor(ctx, who, id)
	if err != nil {
		return "", err
	}
	if who.Download != nil {
		return fetchFile(ctx, t, who, id, file, input.Part)
	}
	how, why := ReadsFile(who.Reads, file.name, file.kind, file.size)
	if how == "" {
		return "", inputError("This file can't be read: " + why + ". " + readableHere(who.Reads))
	}
	if how == "shows" {
		if !who.Fits(file.size) {
			return "", inputError(fmt.Sprintf("The files you opened in this step are as many as can be shown at once (%d files and %s). Read this one again in your next step.", maxShownFiles, limitText(maxShownBytes)))
		}
		data, err := t.Sources.File(ctx, id, file.size)
		if err != nil {
			return "", err
		}
		seen, err := look(who.Reads, file.name, file.kind, data)
		if err != nil {
			return "", err
		}
		if file.project != "" {
			who.saw(file.project)
		}
		who.Show(seen)
		return fmt.Sprintf("%s%s\n%s\n\nIt is shown below. Describe only what you see in it.\n", fileTitle, line(file.name), file.place), nil
	}
	data, err := t.Sources.File(ctx, id, maxFile)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
		return "", inputError("This file is not plain text.")
	}
	text, parts, err := inParts(string(data), input.Part)
	if err != nil {
		return "", err
	}
	if file.project != "" {
		who.saw(file.project)
	}
	return fmt.Sprintf("%s%s\n%s\nPart %d of %d\n\n%s\n", fileTitle, line(file.name), file.place, input.Part, parts, text), nil
}

func readCode(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	input := struct {
		Item, Address string
		Part          int
	}{Part: 1}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	project, digits, _ := strings.Cut(strings.ToUpper(strings.TrimSpace(input.Item)), "-")
	var number int64
	if _, err := fmt.Sscanf(digits, "%d", &number); err != nil || number < 1 {
		return "", inputError("Use the key of the work item that it is linked to, such as ATL-42.")
	}
	if t.Sources == nil || !who.allows(project) || !slices.Contains(who.Code, project) {
		return "", ErrNotFound
	}
	item, err := t.Queries.Item(ctx, queries.ItemParams{Key: project, Number: &number, Actor: who.Person})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	// Only what is linked to the item can be read, and not everything that this person can open on a host.
	found, err := t.Sources.Code(ctx, who, project, item.ID)
	if err != nil {
		return "", err
	}
	links := found.Links
	i := slices.IndexFunc(links, func(link CodeLink) bool { return strings.EqualFold(link.URL, strings.TrimSpace(input.Address)) })
	if i < 0 {
		return "", ErrNotFound
	}
	if who.Shared && !links[i].Open {
		return "", onlyNamed("this repository")
	}
	work, err := t.Sources.ReadCode(ctx, who, links[i])
	if errors.Is(err, ErrNoAccount) {
		return "", inputError("This person has no linked account on " + links[i].HostName + ".")
	}
	if err != nil {
		return "", inputError(links[i].HostName + " could not be reached.")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "State: %s\n", work.State)
	if work.Author != "" {
		fmt.Fprintf(&out, "By: %s\n", line(work.Author))
	}
	if work.Branch != "" {
		fmt.Fprintf(&out, "Branch: %s\n", line(work.Branch))
	}
	if work.Body != "" {
		out.WriteString("\nDescription:\n" + work.Body + "\n")
	}
	if len(work.Comments) > 0 {
		out.WriteString("\nComments and reviews, oldest first:\n")
	}
	for _, comment := range work.Comments {
		fmt.Fprintf(&out, "%s %s", comment.At.UTC().Format("2006-01-02 15:04"), line(comment.Who))
		if comment.File != "" {
			out.WriteString(" on " + line(comment.File))
		}
		out.WriteString(": " + shorten(redact(comment.Text), 2000) + "\n")
	}
	if len(work.Files) > 0 {
		fmt.Fprintf(&out, "\nChanged files (%d):\n", len(work.Files))
	}
	for _, file := range work.Files {
		fmt.Fprintf(&out, "%s · %s · +%d -%d\n", line(file.Name), file.Status, file.Added, file.Removed)
	}
	for _, file := range work.Files {
		if file.Patch == "" || holdsKeys(file.Name) || slices.Contains(madeFiles, strings.ToLower(path.Base(file.Name))) {
			continue
		}
		out.WriteString("\n--- " + line(file.Name) + "\n" + shorten(redact(file.Patch), maxPatch) + "\n")
	}
	if work.More {
		out.WriteString("\n[" + line(links[i].HostName) + " has more files or comments than are shown here]\n")
	}
	text, parts, err := inParts(out.String(), input.Part)
	if err != nil {
		return "", err
	}
	who.saw(project)
	return fmt.Sprintf("%s\n%s\nPart %d of %d\n\n%s\n", line(work.Title), links[i].URL, input.Part, parts, text), nil
}
