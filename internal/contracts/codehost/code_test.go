package codehost

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func packed(t *testing.T, files ...string) []byte {
	t.Helper()
	var out bytes.Buffer
	press := gzip.NewWriter(&out)
	pack := tar.NewWriter(press)
	for i := 0; i < len(files); i += 2 {
		if err := pack.WriteHeader(&tar.Header{Name: files[i], Typeflag: tar.TypeReg, Mode: 0o600, Size: int64(len(files[i+1]))}); err != nil {
			t.Fatal(err)
		}
		_, _ = pack.Write([]byte(files[i+1]))
	}
	pack.Close()
	press.Close()
	return out.Bytes()
}

func TestReadTree(t *testing.T) {
	raw := packed(t, "shop-1/src/pay.go", "package pay\n", "shop-1/a.txt", "first", "shop-1/logo.png", "\x89PNG\x00", "shop-1/.env", "KEY=1",
		"shop-1/../../etc/passwd", "no", "shop-1/big.txt", strings.Repeat("x", maxSource+1), "loose.txt", "no")
	files, more, err := ReadTree(bytes.NewReader(raw), func(name string) string {
		if name == ".env" {
			return "never read"
		}
		return ""
	})
	if err != nil || more {
		t.Fatal(err, more)
	}
	got := ""
	for _, one := range files {
		got += fmt.Sprintf("%s=%s(%s) ", one.Path, strings.TrimSpace(one.Text), one.Left)
	}
	if want := ".env=(never read) a.txt=first() big.txt=(too long) logo.png=(not text) src/pay.go=package pay() "; got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	for name, bad := range map[string][]byte{"cut off": raw[:len(raw)/2], "not packed": []byte("<html>")} {
		if _, _, err := ReadTree(bytes.NewReader(bad), func(string) string { return "" }); !errors.Is(err, ErrPacked) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
