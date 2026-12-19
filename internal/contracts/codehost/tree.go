package codehost

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

// Limits for one repository in memory. It is only there while one answer is written.
const (
	maxKept     = 48 << 20
	maxSource   = 512 << 10
	maxFiles    = 40000
	maxUnpacked = 2 << 30
)

// File is one file of a repository. Left says why its text is not here.
type File struct {
	Path, Text, Left string
	Size             int64
}

// ReadTree unpacks a repository. The files are in the order of their names. skip says for which files the text must not be
// kept. more is true when the repository has more than fits here.
func ReadTree(packed io.Reader, skip func(name string) string) (files []File, more bool, err error) {
	open, err := gzip.NewReader(packed)
	if err != nil {
		return nil, false, errors.Join(ErrPacked, err)
	}
	defer open.Close()
	// A small packed file can be endless when it is unpacked.
	all := &io.LimitedReader{R: open, N: maxUnpacked}
	in, kept := tar.NewReader(all), int64(0)
	for {
		head, err := in.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if all.N <= 0 {
				more = true
				break
			}
			return nil, false, errors.Join(ErrPacked, err)
		}
		if head.Typeflag != tar.TypeReg {
			continue
		}
		// The host puts one folder around everything.
		_, name, inside := strings.Cut(strings.TrimPrefix(head.Name, "./"), "/")
		if !inside || name == "" || path.Clean(name) != name || strings.HasPrefix(name, "../") || !utf8.ValidString(name) {
			continue
		}
		if len(files) >= maxFiles {
			more = true
			break
		}
		file := File{Path: name, Size: head.Size, Left: skip(name)}
		switch {
		case file.Left != "":
		case head.Size > maxSource:
			file.Left = "too long"
		case kept+head.Size > maxKept:
			file.Left, more = "the repository is too large", true
		default:
			raw, err := io.ReadAll(in)
			if err != nil {
				return nil, false, errors.Join(ErrPacked, err)
			}
			if bytes.IndexByte(raw, 0) >= 0 || !utf8.Valid(raw) {
				file.Left = "not text"
				break
			}
			file.Text = string(raw)
			kept += head.Size
		}
		files = append(files, file)
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files, more, nil
}
