package backups

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func seal(t *testing.T, plain []byte, passphrase string) []byte {
	t.Helper()
	var out bytes.Buffer
	w, err := Seal(&out, passphrase)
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

func TestSealOpens(t *testing.T) {
	for _, size := range []int{0, 1, chunkSize - 1, chunkSize, chunkSize + 1, 3*chunkSize + 17} {
		plain := bytes.Repeat([]byte("kam "), size/4+1)[:size]
		r, err := Open(bytes.NewReader(seal(t, plain, "a long passphrase")), "a long passphrase")
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("size %d: %v, %d bytes back", size, err, len(got))
		}
	}
}

func TestSealRefusesChanges(t *testing.T) {
	sealed := seal(t, bytes.Repeat([]byte("x"), 2*chunkSize+5), "a long passphrase")
	read := func(b []byte, passphrase string) error {
		r, err := Open(bytes.NewReader(b), passphrase)
		if err != nil {
			return err
		}
		_, err = io.ReadAll(r)
		return err
	}
	if err := read(sealed, "another passphrase"); !errors.Is(err, ErrPassphrase) {
		t.Fatal("a wrong passphrase:", err)
	}
	changed := bytes.Clone(sealed)
	changed[len(changed)/2] ^= 1
	if err := read(changed, "a long passphrase"); !errors.Is(err, ErrPassphrase) {
		t.Fatal("a changed byte:", err)
	}
	// Cut after the first chunk: every chunk left is whole, but the last one is missing.
	first := len(magic) + saltSize + 4 + chunkSize + 16
	if err := read(sealed[:first], "a long passphrase"); err == nil || !strings.Contains(err.Error(), "cut off") {
		t.Fatal("a cut file:", err)
	}
	if err := read([]byte("not a backup at all"), "a long passphrase"); err == nil {
		t.Fatal("not a backup")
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
