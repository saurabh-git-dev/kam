package engine

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
)

// maxUnpacked is how much of a PDF is unpacked to count its pages, so that a small file can't unpack into a huge one.
const maxUnpacked = 32 << 20

var (
	pdfPage          = regexp.MustCompile(`/Type\s*/Page[^s]`)
	pdfObjectStreams = regexp.MustCompile(`/Type\s*/ObjStm`)
)

// pdfPages counts the pages of a PDF, and stops one past the limit. Most PDFs of today keep their pages in object
// streams, which are compressed, so it looks there too. It is not ok when the pages can't be counted: a locked PDF, one
// without pages, or one whose object streams don't unpack within maxUnpacked.
func pdfPages(data []byte, limit int) (pages int, ok bool) {
	if bytes.Contains(data, []byte("/Encrypt")) {
		return 0, false
	}
	count := func(text []byte) { pages += len(pdfPage.FindAllIndex(text, limit+1-pages)) }
	done, left := 0, int64(maxUnpacked)
	for _, mark := range pdfObjectStreams.FindAllIndex(data, -1) {
		if mark[0] < done {
			continue // These are bytes of a stream that happen to look like one.
		}
		start, end, found := pdfStream(data, mark[1])
		if !found {
			return 0, false
		}
		// The filter can stand on either side of the type.
		object := max(done, bytes.LastIndex(data[:mark[0]], []byte("obj")))
		if !bytes.Contains(data[object:start], []byte("/Filter")) {
			continue // It is not compressed, so it is counted with the plain bytes.
		}
		if count(data[done:start]); pages > limit {
			return pages, true
		}
		reader, err := zlib.NewReader(bytes.NewReader(data[start:end]))
		if err != nil {
			return 0, false
		}
		text, err := io.ReadAll(io.LimitReader(reader, left+1))
		if left -= int64(len(text)); err != nil || left < 0 {
			return 0, false
		}
		if count(text); pages > limit {
			return pages, true
		}
		done = end
	}
	count(data[done:])
	return pages, pages > 0
}

// pdfStream finds where the bytes of the next stream after a place start and end.
func pdfStream(data []byte, from int) (start, end int, ok bool) {
	at := bytes.Index(data[from:], []byte("stream"))
	if at < 0 {
		return 0, 0, false
	}
	start = from + at + len("stream")
	// One line break follows the word, and it is not a part of the bytes.
	if start < len(data) && data[start] == '\r' {
		start++
	}
	if start < len(data) && data[start] == '\n' {
		start++
	}
	length := bytes.Index(data[start:], []byte("endstream"))
	return start, start + length, length >= 0
}
