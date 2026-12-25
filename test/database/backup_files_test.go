package database

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"testing"
)

type zipEntry struct {
	name    string
	content []byte
}

// unzipped takes a backup apart: its manifest, and the files of its tables.
func unzipped(t *testing.T, file []byte) (manifest map[string]any, tables []zipEntry) {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range archive.File {
		in, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(in)
		if err != nil {
			t.Fatal(err)
		}
		if f.Name != "manifest.json" {
			tables = append(tables, zipEntry{f.Name, content})
		} else if err := json.Unmarshal(content, &manifest); err != nil {
			t.Fatal(err)
		}
	}
	return manifest, tables
}

// rezipped lets change work on a backup, and makes a whole file of it again.
func rezipped(t *testing.T, file []byte, change func(manifest map[string]any, tables []zipEntry) []zipEntry) []byte {
	t.Helper()
	manifest, tables := unzipped(t, file)
	tables = change(manifest, tables)
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for _, one := range append([]zipEntry{{"manifest.json", raw}}, tables...) {
		w, err := archive.Create(one.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(one.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}
