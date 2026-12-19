package files

import (
	"testing"
)

func TestThumbnailRange(t *testing.T) {
	for _, tc := range []struct {
		header           string
		size, start, end int64
		ok               bool
	}{
		{"bytes=0-", 40 << 20, 0, (1 << 20) - 1, true},
		{"bytes=39000000-", 40000000, 39000000, 39999999, true},
		{"bytes=20-30", 100, 20, 30, true},
		{"bytes=20-110", 100, 20, 99, true},
		{"bytes=99-", 99, 0, 0, false},
		{"bytes=20-10", 100, 0, 0, false},
		{"bytes=0-10,12-13", 100, 0, 0, false},
		{"bytes=0-", 0, 0, 0, false},
	} {
		start, end, ok := ThumbnailRange(tc.header, tc.size)
		if start != tc.start || end != tc.end || ok != tc.ok {
			t.Errorf("%q got %d-%d, %v", tc.header, start, end, ok)
		}
	}
}
