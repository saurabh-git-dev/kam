package codehost

import (
	"bytes"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Lines is the kind of a link to lines of a file.
const Lines = "lines"

// Link is what a web address at a host points to, read from the address alone: lines of a file at a commit, an issue
// or a pull request. Nothing is asked of the host.
type Link struct {
	Path string // owner/name, or the whole group path on GitLab
	Kind string // Lines, Issue or PullRequest
	// Number is the issue or pull request as people see it, above zero on every host.
	Number int64
	// Commit, File and the lines First to Last are set for Lines.
	Commit, File string
	First, Last  int
}

// Summary is what a card shows of an issue or a pull request.
type Summary struct {
	Kind          string // Issue or PullRequest: an issue address can lead to a pull request
	Title, Author string
	State         string // open, draft, closed or merged
}

// ErrNotText means that a file is not text, so it has no lines to show.
var ErrNotText = errors.New("the file is not text")

// MaxFile is the most of a file that is read to show some of its lines.
const MaxFile = 1 << 20

var (
	lineMark = regexp.MustCompile(`^L([1-9][0-9]{0,6})(?:-L?([1-9][0-9]{0,6}))?$`)
)

// ReadLink reads a web address of a host of this kind at this address. Lines need a line mark, such as #L76-L100 on
// GitHub, Gitea and Forgejo or #L76-100 on GitLab, and a commit: a branch moves, so its lines would not stay the ones
// that were meant.
func ReadLink(kind, address, typed string) (Link, bool) {
	u, err := url.Parse(strings.TrimSpace(typed))
	if err != nil || u.User != nil || u.Scheme != "https" && u.Scheme != "http" {
		return Link{}, false
	}
	f, ok := Lookup(kind)
	if !ok || f.Open == nil {
		return Link{}, false
	}
	rest, ok := Below(address, typed)
	if !ok {
		return Link{}, false
	}
	if link, ok := readLines(f, rest, u.Fragment); ok {
		return link, true
	}
	host, err := f.Open(kind, address, "")
	if err != nil {
		return Link{}, false
	}
	path, subject, number, ok := host.ParseURL(typed)
	if !ok {
		return Link{}, false
	}
	if number < 0 {
		number = -number // GitLab's merge requests
	}
	return Link{Path: path, Kind: subject, Number: number}, true
}

func readLines(f Family, rest, fragment string) (Link, bool) {
	mark := lineMark.FindStringSubmatch(fragment)
	if mark == nil {
		return Link{}, false
	}
	path, commit, file, ok := f.FilePath(rest)
	if !ok {
		return Link{}, false
	}
	for _, part := range append(strings.Split(path, "/"), strings.Split(file, "/")...) {
		if strings.Trim(part, ".") == "" {
			return Link{}, false
		}
	}
	first, _ := strconv.Atoi(mark[1])
	last := first
	if mark[2] != "" {
		last, _ = strconv.Atoi(mark[2])
	}
	if last < first {
		first, last = last, first
	}
	return Link{Path: path, Kind: Lines, Commit: commit, File: file, First: first, Last: last}, true
}

// AsText checks that a file is AsText, and cuts it after the last whole line that fits.
func AsText(raw []byte, cut bool) (string, error) {
	if bytes.IndexByte(raw, 0) >= 0 {
		return "", ErrNotText
	}
	if cut {
		raw = raw[:bytes.LastIndexByte(raw, '\n')+1]
	}
	return string(raw), nil
}
