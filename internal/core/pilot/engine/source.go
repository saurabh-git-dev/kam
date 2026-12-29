package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/points/codehost"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

type Repository struct {
	codehost.Source
	// Name is how the model calls it. Projects are those that allow Pilot to read its code.
	Name     string
	Projects []string
	Broken   string
	Other    bool
}

type Codebase struct {
	Repository
	Files []codehost.File
	More  bool
	URL   func(file string, line int) string
	// safe are the files that were read, without likely passwords.
	safe map[string][]string
}

const (
	maxLines  = 400
	maxFound  = 60
	maxInFile = 6
	maxFolder = 200
)

var madeFolder = regexp.MustCompile(`(?i)(?:^|/)(?:node_modules|vendor|bower_components|\.git|\.venv|venv|__pycache__|dist|\.next|\.nuxt|target/(?:classes|debug|release))/`)

var madeFile = regexp.MustCompile(`(?i)(?:\.min\.(?:js|css)|\.map|\.snap|\.svg)$`)

func NotKept(name string) string {
	switch {
	case holdsKeys(name):
		return "holds passwords or keys, never read"
	case madeFolder.MatchString(name) || madeFile.MatchString(name) || slices.Contains(madeFiles, strings.ToLower(path.Base(name))):
		return "made by a program, not read"
	}
	return ""
}

var sourceTools = []Tool{
	{Name: "list_code", Description: "See which code repositories can be read, or what is in a folder of one. Start here for questions about code.",
		Properties: map[string]any{"repository": text("Name of the repository. Leave out to list the repositories"), "folder": text("Path of a folder, such as src/api. Leave out for the start"),
			"find": text("Part of a repository name, such as an owner or a word, to find repositories by name. Only with repository left out")}, run: listSource},
	{Name: "search_code", Description: "Find text in the code of a repository. It matches the exact words without looking at upper and lower case, so search for one name or a short phrase that stands in the code. It gives files and line numbers.",
		Properties: map[string]any{"repository": text("Name of the repository"), "query": text("A name or a phrase, such as createInvoice"), "folder": text("Only below this folder")}, Required: []string{"repository", "query"}, run: searchSource},
	{Name: "read_code", Description: "Read a part of a file of a repository with line numbers, up to 400 lines at a time. Start with its outline, which lists the lines that declare something, such as functions and types, then read the lines you need. Read a whole file only when that is the task.",
		Properties: map[string]any{"repository": text("Name of the repository"), "file": text("Path of the file"),
			"from":    map[string]any{"type": "integer", "description": "First line to read. Defaults to 1"},
			"to":      map[string]any{"type": "integer", "description": "Last line to read. Defaults to 400 lines after from"},
			"outline": flag("Give only the lines that declare something, with their numbers, instead of the text")},
		Required: []string{"repository", "file"}, run: readSource},
	{Name: "code_history", Description: "See the newest commits that changed a file or a folder: when, who and why.",
		Properties: map[string]any{"repository": text("Name of the repository"), "file": text("Path of the file or folder")}, Required: []string{"repository", "file"}, run: sourceHistory},
}

func sourceError(err error) error {
	var known inputError
	switch {
	case errors.As(err, &known):
		return err
	case errors.Is(err, codehost.ErrEmpty):
		return inputError("This repository has no code yet.")
	case errors.Is(err, codehost.ErrPacked):
		log.Printf("Code could not be unpacked: %v", err)
		return inputError("The code of this repository did not arrive whole. It may be too large to read here.")
	case errors.Is(err, codehost.ErrTooMany):
		return inputError("One answer can read the code of 5 repositories. Work with those that you have read.")
	case errors.Is(err, ErrNoAccount):
		return inputError("This person has no linked account on the host of this repository. They can link one in their settings, under Linked Accounts.")
	case errors.Is(err, codehost.ErrSignIn):
		return inputError("The host did not accept the linked account of this person. They can link it again in their settings, under Linked Accounts.")
	case errors.Is(err, codehost.ErrHidden):
		return inputError("The host did not give the code. The person, or the app that " + product.Name + " uses there, may not be allowed to read code.")
	}
	log.Printf("Code could not be read: %v", err)
	return inputError("The code host could not be reached.")
}

// inChat keeps the projects whose code may be read to those of the chat: a chat can be for some projects only.
func (c Caller) inChat() Caller {
	c.Source = slices.DeleteFunc(slices.Clone(c.Source), func(key string) bool { return !slices.Contains(c.Projects, key) })
	return c
}

func (t Tools) repositories(ctx context.Context, who Caller) ([]Repository, string, error) {
	who = who.inChat()
	if t.Sources == nil || len(who.Source) == 0 && !who.wider() {
		return nil, "No project that this chat may use lets Pilot read code. Someone who manages a project can allow it in the settings of the project, under Pilot AI.", nil
	}
	if len(who.Source) == 0 {
		return nil, "No project that this chat may use lets Pilot read code.", nil
	}
	all, missing, err := t.Sources.Repositories(ctx, who)
	if err != nil {
		return nil, "", sourceError(err)
	}
	note := ""
	if missing {
		note = "There are also repositories on a host where this person has no linked account. They can link it in their settings, under Linked Accounts."
	}
	if len(all) == 0 && note == "" {
		note = "The projects that this chat may use have no repository that this person can open."
	}
	return all, note, nil
}

func (c Caller) wider() bool { return c.Wider && !c.Shared }

func repositoryName(typed string) string {
	name := strings.TrimSpace(typed)
	if address, err := url.Parse(name); err == nil && address.Host != "" {
		name = address.Path
		// An address of a file or a folder starts with the repository: GitHub's /tree/ and /blob/, GitLab's /-/.
		for _, mark := range []string{"/-/", "/tree/", "/blob/", "/src/"} {
			name, _, _ = strings.Cut(name, mark)
		}
	}
	return strings.TrimSuffix(strings.Trim(name, "/ "), ".git")
}

// cannotRead is the answer for a repository outside what this chat can read. Hosts answer "not found" also for what an
// account may not open, so it does not say which.
func cannotRead(name string) inputError {
	return inputError("Pilot can't read " + line(name) + ": it doesn't exist, or the person's linked accounts can't open it. The host answers the same in both cases, so say that you can't tell which.")
}

func (t Tools) codebase(ctx context.Context, who Caller, name string) (*Codebase, error) {
	who = who.inChat()
	all, note, err := t.repositories(ctx, who)
	if err != nil {
		return nil, err
	}
	name = repositoryName(name)
	i := slices.IndexFunc(all, func(one Repository) bool { return strings.EqualFold(one.Name, name) })
	if i < 0 && who.wider() {
		others, _, err := t.Sources.OtherRepositories(ctx, who)
		if err != nil {
			return nil, sourceError(err)
		}
		at := slices.IndexFunc(others, func(one Repository) bool { return strings.EqualFold(one.Name, name) })
		if at < 0 {
			return nil, cannotRead(name)
		}
		all, i = others, at
	}
	if i < 0 {
		return nil, inputError(strings.TrimSpace("There is no repository with that name here. Use list_code to see the names. " + note))
	}
	if who.Shared && !all[i].Open {
		return nil, onlyNamed("this repository")
	}
	if all[i].Broken != "" {
		return nil, inputError(all[i].Broken)
	}
	base, err := t.Sources.Codebase(ctx, who, all[i])
	if errors.Is(err, ErrCannotRead) {
		return nil, cannotRead(all[i].Name)
	}
	if err != nil {
		return nil, sourceError(err)
	}
	for _, key := range all[i].Projects {
		who.saw(key)
	}
	return base, nil
}

const maxOthers = 100

// otherRepositories lists by name the repositories beyond the chat's projects that a private chat can read. Only the
// names: the code is fetched when one is read.
func (t Tools) otherRepositories(ctx context.Context, who Caller, find string, after bool) string {
	who = who.inChat()
	others, unlinked, err := t.Sources.OtherRepositories(ctx, who)
	if err != nil {
		return sourceError(err).Error()
	}
	var out strings.Builder
	if after {
		out.WriteString("\n")
	}
	var names []string
	for _, one := range others {
		if strings.Contains(strings.ToLower(one.Name), find) {
			names = append(names, line(one.Name))
		}
	}
	switch {
	case len(names) == 0 && find != "":
		out.WriteString("No other repository of the workspace's code hosts that this person can open has that in its name.")
	case len(names) == 0:
		out.WriteString("This person can open no other repository on the workspace's code hosts.")
	default:
		out.WriteString("Other repositories of the workspace's code hosts that this person can open. Read one only when the question needs it:\n")
		for _, name := range names[:min(len(names), maxOthers)] {
			out.WriteString(name + "\n")
		}
		if len(names) > maxOthers {
			fmt.Fprintf(&out, "[%d more. Use find with part of the name]\n", len(names)-maxOthers)
		}
	}
	if len(unlinked) > 0 {
		out.WriteString("\nThis person has no linked account on " + strings.Join(unlinked, ", ") + ", so repositories there are missing. They can link one in their settings, under Linked Accounts.")
	}
	return out.String()
}

// lines gives a file without likely passwords. Each line keeps its number.
func (b *Codebase) lines(file codehost.File) []string {
	if found, ok := b.safe[file.Path]; ok {
		return found
	}
	if b.safe == nil {
		b.safe = map[string][]string{}
	}
	lines := strings.Split(redactSource(file.Path, file.Text), "\n")
	b.safe[file.Path] = lines
	return lines
}

var (
	// Settings files hold plain values. In code, a word after "password:" is mostly a type or a name.
	settingsFile = regexp.MustCompile(`(?i)\.(?:ya?ml|toml|ini|conf|cfg|properties|env[\w.-]*|tfvars|json|xml|config|txt|md)$`)
	quotedSecret = regexp.MustCompile(`(?i)((?:password|passwd|passphrase|secret|token|api[ _-]?key|access[ _-]?key|private[ _-]?key|credential)\w*["']?[ \t]*(?::=|=>|[:=])[ \t]*)(?:"[^"\n]{4,}"|'[^'\n]{4,}')`)
	knownKey     = regexp.MustCompile(`\b(?:sk-[A-Za-z0-9_-]{16,}|gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|glpat-[A-Za-z0-9_-]{16,}|xox[abprs]-[A-Za-z0-9-]{10,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{30,}|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,})`)
)

func redactSource(name, text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = privateKey.ReplaceAllStringFunc(text, func(key string) string { return leftOut + strings.Repeat("\n", strings.Count(key, "\n")) })
	text = keyLine.ReplaceAllString(text, leftOut)
	text = knownKey.ReplaceAllString(text, leftOut)
	text = addressLogin.ReplaceAllString(text, "${1}"+leftOut+"@")
	text = quotedSecret.ReplaceAllString(text, "${1}"+leftOut)
	if settingsFile.MatchString(name) {
		text = secretValue.ReplaceAllString(text, "${1}"+leftOut+"${2}")
		lines := strings.Split(text, "\n")
		for i, one := range lines {
			lines[i] = support.LeaveOutSecrets(one)
		}
		text = strings.Join(lines, "\n")
	}
	return text
}

func (b *Codebase) head() string {
	return fmt.Sprintf("Repository: %s\nBranch: %s\nCommit: %.12s\nLink a line like this: [file.go:12](%s)\n", line(b.Name), line(b.Branch), b.Commit, b.URL("path/to/file.go", 12))
}

func (b *Codebase) missing() string {
	if b.More {
		return "[This repository is too large, so some files were not looked at]\n"
	}
	return ""
}

func tidyFolder(folder string) (string, error) {
	folder = strings.Trim(strings.TrimSpace(folder), "/")
	if folder == "." || folder == "" {
		return "", nil
	}
	if path.Clean(folder) != folder || strings.HasPrefix(folder, "..") || len(folder) > 1000 {
		return "", inputError("Use a path from the start of the repository, such as src/api.")
	}
	return folder + "/", nil
}

func listSource(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Repository, Folder, Find string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	var out strings.Builder
	if strings.TrimSpace(input.Repository) == "" {
		all, note, err := t.repositories(ctx, who)
		if err != nil {
			return "", err
		}
		find := strings.ToLower(repositoryName(input.Find))
		for _, one := range all {
			if !strings.Contains(strings.ToLower(one.Name), find) {
				continue
			}
			if who.Shared && !one.Open {
				continue // Others read the answer, so it is not even named.
			}
			for _, key := range one.Projects {
				who.saw(key)
			}
			fmt.Fprintf(&out, "%s · used by %s", line(one.Name), strings.Join(one.Projects, ", "))
			if one.Broken != "" {
				out.WriteString(" · " + one.Broken)
			}
			out.WriteByte('\n')
		}
		if who.wider() {
			note = strings.TrimSpace(note + "\n" + t.otherRepositories(ctx, who, find, out.Len() > 0))
		}
		if out.Len() == 0 && note == "" {
			note = "No repository can be read for this answer."
		}
		return strings.TrimSpace(out.String()+note) + "\n", nil
	}
	folder, err := tidyFolder(input.Folder)
	if err != nil {
		return "", err
	}
	base, err := t.codebase(ctx, who, input.Repository)
	if err != nil {
		return "", err
	}
	type entry struct {
		name  string
		files int
		note  string
	}
	var entries []entry
	for _, file := range base.Files {
		rest, ok := strings.CutPrefix(file.Path, folder)
		if !ok {
			continue
		}
		if name, _, deeper := strings.Cut(rest, "/"); deeper {
			if n := len(entries); n > 0 && entries[n-1].name == name+"/" {
				entries[n-1].files++
			} else if i := slices.IndexFunc(entries, func(e entry) bool { return e.name == name+"/" }); i >= 0 {
				entries[i].files++
			} else {
				entries = append(entries, entry{name: name + "/", files: 1})
			}
		} else {
			note := fileSize(file.Size)
			if file.Left != "" {
				note += " · " + file.Left
			}
			entries = append(entries, entry{name: rest, note: note})
		}
	}
	if len(entries) == 0 {
		return "", inputError("There is no such folder in this repository.")
	}
	out.WriteString(base.head() + "Folder: /" + folder + "\n\n")
	for i, one := range entries {
		if i == maxFolder {
			fmt.Fprintf(&out, "[%d more not shown. Open a folder below this one]\n", len(entries)-maxFolder)
			break
		}
		if one.files > 0 {
			one.note = fmt.Sprintf("%d files", one.files)
		}
		fmt.Fprintf(&out, "%s · %s\n", line(one.name), one.note)
	}
	return out.String() + base.missing(), nil
}

func cutLine(value string, most int) string {
	if utf8.RuneCountInString(value) <= most {
		return value
	}
	return string([]rune(value)[:most]) + "…"
}

func searchSource(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Repository, Query, Folder string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	query := strings.ToLower(strings.TrimSpace(input.Query))
	if n := utf8.RuneCountInString(query); n < 2 || n > 200 || strings.ContainsAny(query, "\n\x00") {
		return "", inputError("Search for 2 to 200 characters on one line.")
	}
	folder, err := tidyFolder(input.Folder)
	if err != nil {
		return "", err
	}
	base, err := t.codebase(ctx, who, input.Repository)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	shown, files, total := 0, 0, 0
	for _, file := range base.Files {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if folder != "" && !strings.HasPrefix(file.Path, folder) {
			continue
		}
		named := strings.Contains(strings.ToLower(file.Path), query)
		if !named && (file.Text == "" || !strings.Contains(strings.ToLower(file.Text), query)) {
			continue
		}
		// Only what is left without passwords counts, so a search cannot find one out.
		here := 0
		var found strings.Builder
		for i, one := range base.lines(file) {
			if file.Text != "" && strings.Contains(strings.ToLower(one), query) {
				if here++; here <= maxInFile && shown < maxFound {
					fmt.Fprintf(&found, "  %d: %s\n", i+1, cutLine(strings.TrimSpace(one), 200))
					shown++
				}
			}
		}
		if here == 0 && !named {
			continue
		}
		files++
		total += here
		if files > maxFound || found.Len() == 0 && !named {
			continue
		}
		out.WriteString(line(file.Path) + "\n" + found.String())
		if here > maxInFile {
			fmt.Fprintf(&out, "  [%d lines in this file]\n", here)
		}
	}
	if files == 0 {
		return "Nothing found in " + line(base.Name) + ". Try another word that could stand in the code.\n" + base.missing(), nil
	}
	head := base.head() + fmt.Sprintf("Found in %d files, on %d lines.\n\n", files, total)
	if total > shown || files > maxFound {
		out.WriteString("[More was found than is shown. Use a longer phrase or a folder]\n")
	}
	return head + out.String() + base.missing(), nil
}

// declares is a line that declares something in most languages: a function, type, class, interface, constant,
// method or section heading, at the start of the line after its indentation.
var declares = regexp.MustCompile(`^\s*(?:#{1,4}\s|-- name:|(?:(?:export|public|private|protected|internal|static|abstract|final|async|pub|default|override|open|sealed|data)\s+)*` +
	`(?:func|function|def|class|struct|interface|type|enum|trait|impl|module|namespace|const|var|let|fn|object|record|package|CREATE)(?:\s|\(|$))`)

func readSource(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	input := struct {
		Repository, File string
		From, To         int
		Outline          bool
	}{From: 1}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	base, err := t.codebase(ctx, who, input.Repository)
	if err != nil {
		return "", err
	}
	name := strings.Trim(strings.TrimSpace(input.File), "/")
	i, found := slices.BinarySearchFunc(base.Files, name, func(file codehost.File, name string) int { return strings.Compare(file.Path, name) })
	if !found {
		return "", inputError("There is no such file. Use search_code or list_code to find its path.")
	}
	file := base.Files[i]
	if file.Left != "" {
		return "", inputError("This file cannot be read: " + file.Left + ".")
	}
	lines := base.lines(file)
	if input.From < 1 || input.From > len(lines) {
		return "", inputError(fmt.Sprintf("This file has %d lines.", len(lines)))
	}
	if input.To != 0 && input.To < input.From {
		return "", inputError("to comes before from.")
	}
	end := input.From - 1 + maxLines
	if input.Outline {
		end = len(lines)
	}
	if input.To != 0 {
		end = min(end, input.To)
	}
	var out strings.Builder
	last := input.From - 1
	for ; last < len(lines) && last < end && out.Len() < maxResult-2000; last++ {
		text := strings.TrimRight(lines[last], " \t")
		if input.Outline && !declares.MatchString(text) {
			continue
		}
		fmt.Fprintf(&out, "%d\t%s\n", last+1, cutLine(text, 500))
	}
	what := "Lines"
	if input.Outline {
		what = "The outline of lines"
		if out.Len() == 0 {
			out.WriteString("No line here declares something that the outline knows. Read the lines instead.\n")
		}
	}
	head := fmt.Sprintf("%s\n%s\nRepository: %s\nCommit: %.12s\n%s %d to %d of %d. Link a line by adding #L and its number to the address.\n\n",
		line(file.Path), base.URL(file.Path, 0), line(base.Name), base.Commit, what, input.From, last, len(lines))
	return head + out.String(), nil
}

func sourceHistory(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Repository, File string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	base, err := t.codebase(ctx, who, input.Repository)
	if err != nil {
		return "", err
	}
	name := strings.Trim(strings.TrimSpace(input.File), "/")
	if !slices.ContainsFunc(base.Files, func(file codehost.File) bool { return file.Path == name || strings.HasPrefix(file.Path, name+"/") }) {
		return "", inputError("There is no such file or folder. Use search_code or list_code to find its path.")
	}
	past, err := t.Sources.SourceHistory(ctx, who, base.Repository, name)
	if err != nil {
		return "", sourceError(err)
	}
	if len(past) == 0 {
		return "The host gave no commits for this.\n", nil
	}
	var out strings.Builder
	out.WriteString("Newest commits for " + line(name) + " in " + line(base.Name) + ":\n")
	for _, one := range past {
		fmt.Fprintf(&out, "%s · %.10s · %s · %s\n", one.At.UTC().Format("2006-01-02"), one.Hash, line(one.Who), strings.ReplaceAll(clean(one.Message, 600), "\n", "\n  "))
	}
	return out.String(), nil
}
