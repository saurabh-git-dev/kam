package backups

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"
	"time"
)

func pack(t *testing.T, plain []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	w, err := Pack(&out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestPackOpens(t *testing.T) {
	for _, size := range []int{0, 1, chunkSize - 1, chunkSize, chunkSize + 1, 3*chunkSize + 17} {
		plain := bytes.Repeat([]byte("kam "), size/4+1)[:size]
		r, err := Open(bytes.NewReader(pack(t, plain)), "")
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("size %d: %v, %d bytes back", size, err, len(got))
		}
	}
}

func TestDamagedFilesAreRefused(t *testing.T) {
	const chunk = 5 + chunkSize + 32
	plain := slices.Concat(bytes.Repeat([]byte("a"), chunkSize), bytes.Repeat([]byte("b"), chunkSize), []byte("the end"))
	file := pack(t, plain)
	start, first, second, end := file[:len(magic)], file[len(magic):][:chunk], file[len(magic)+chunk:][:chunk], file[len(magic)+2*chunk:]
	changed := bytes.Clone(file)
	changed[len(changed)/2] ^= 1
	marked := bytes.Clone(file[:len(magic)+chunk])
	marked[len(magic)+4] = 1
	huge := append([]byte(magic), 0xff, 0xff, 0xff, 0xff, 0)
	for name, one := range map[string]struct {
		file []byte
		want error
	}{
		"a changed byte":                          {changed, errDamaged},
		"chunks in another order":                 {slices.Concat(start, second, first, end), errDamaged},
		"a chunk that is missing":                 {slices.Concat(start, first, end), errDamaged},
		"a chunk that comes twice":                {slices.Concat(start, first, first, second, end), errDamaged},
		"cut between two chunks":                  {file[:len(magic)+chunk], errCut},
		"cut in the last chunk":                   {file[:len(file)-3], errCut},
		"cut, with its last chunk marked as such": {marked, errDamaged},
		"something after the end":                 {append(bytes.Clone(file), 'x'), errDamaged},
		"a chunk of 4 GB":                         {huge, errDamaged},
		"nothing":                                 {nil, notABackup},
		"another file":                            {[]byte("a holiday photo"), notABackup},
	} {
		copied, err := whole(bytes.NewReader(one.file), "")
		if !errors.Is(err, one.want) {
			t.Errorf("%s: %v", name, err)
		}
		if err == nil {
			_ = discard(copied)
		}
	}
	copied, err := whole(bytes.NewReader(file), "")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(copied); err != nil || !bytes.Equal(got, file) {
		t.Error("the copy that is restored is not the file that was checked:", err)
	}
	if err := discard(copied); err != nil {
		t.Error(err)
	}
}

func TestBackupsOfOneSecondGetTheirOwnNames(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 678, time.UTC)
	second := at.Truncate(time.Second)
	if got := unused(nil, at); !got.Equal(second) {
		t.Errorf("without other backups: %s", got)
	}
	if got := unused([]Backup{{At: second.Add(time.Second)}, {At: second}}, at); !got.Equal(second.Add(2 * time.Second)) {
		t.Errorf("with a backup of this second and the next: %s", got)
	}
}

func TestExpired(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	var all []Backup
	for i := range 6 {
		all = append(all, Backup{Key: string(rune('a' + i)), At: now.Add(-time.Duration(i) * 12 * time.Hour * 4)})
	}
	names := func(list []Backup) (s string) {
		for _, b := range list {
			s += b.Key
		}
		return s
	}
	// 0, 2, 4, 6, 8 and 10 days old.
	if got := names(Expired(all, "days", 5, 0, now)); got != "def" {
		t.Fatal(got)
	}
	if got := names(Expired(all, "count", 0, 2, now)); got != "cdef" {
		t.Fatal(got)
	}
	// The newest stays, however old it is.
	if got := names(Expired(all[5:], "days", 1, 0, now)); got != "" {
		t.Fatal(got)
	}
}
