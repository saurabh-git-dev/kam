package files

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExactly(t *testing.T) {
	for _, tc := range []struct {
		name string
		body io.Reader
		size int64
		ok   bool
	}{
		{"the size that was said", strings.NewReader("hello"), 5, true},
		{"in small parts", iotest.OneByteReader(strings.NewReader("hello")), 5, true},
		{"with the end in the last read", iotest.DataErrReader(strings.NewReader("hello")), 5, true},
		{"empty", strings.NewReader(""), 0, true},
		{"too long", strings.NewReader("hello!"), 5, false},
		{"too short", strings.NewReader("hell"), 5, false},
		{"cut", io.MultiReader(strings.NewReader("he"), iotest.ErrReader(io.ErrUnexpectedEOF)), 5, false},
	} {
		got, err := io.ReadAll(Exactly(io.NopCloser(tc.body), tc.size))
		if _, wrong := errors.AsType[WrongSize](err); wrong == tc.ok || tc.ok && (err != nil || int64(len(got)) != tc.size) {
			t.Errorf("%s: %q, %v", tc.name, got, err)
		}
	}
}
