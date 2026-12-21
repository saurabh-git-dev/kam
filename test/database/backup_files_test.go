package database

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/scrypt"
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

// olderFiles writes what the database holds now as older versions did. kam 0.1.0 wrote plain files. The version before
// KAM_SECRET_KEY encrypted them with a passphrase, put the key in them, and kept the sealed passphrase in the database.
func olderFiles(t *testing.T, db *pgxpool.Pool, file []byte, passphrase, key string) (plain, locked []byte) {
	t.Helper()
	ctx := context.Background()
	write := func(encrypted bool) []byte {
		manifest, _ := unzipped(t, file)
		delete(manifest, "version")
		manifest["format"] = 2
		if encrypted {
			manifest["format"] = 1
			delete(manifest, "keyFingerprint")
		}
		var tables bytes.Buffer
		for _, one := range manifest["tables"].([]any) {
			table := one.(map[string]any)
			var columns []string
			for _, c := range table["columns"].([]any) {
				columns = append(columns, pgx.Identifier{c.(string)}.Sanitize())
			}
			if encrypted && table["name"] == "backup_settings" {
				table["columns"] = append(table["columns"].([]any), "sealed_passphrase")
				columns = append(columns, `'\x00ff'::bytea`)
			}
			var rows bytes.Buffer
			conn, err := db.Acquire(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, err = conn.Conn().PgConn().CopyTo(ctx, &rows, "COPY (SELECT "+strings.Join(columns, ",")+" FROM "+table["name"].(string)+") TO STDOUT")
			conn.Release()
			if err != nil {
				t.Fatal(err)
			}
			tables.Write(olderPart("table:"+table["name"].(string), rows.Bytes()))
		}
		raw, err := json.Marshal(manifest)
		if err != nil {
			t.Fatal(err)
		}
		parts := olderPart("manifest.json", raw)
		if encrypted {
			parts = append(parts, olderPart("integration.key", []byte(key))...)
		}
		var out bytes.Buffer
		zipped := gzip.NewWriter(&out)
		if _, err := zipped.Write(append(parts, tables.Bytes()...)); err != nil {
			t.Fatal(err)
		}
		if err := zipped.Close(); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	return inChunks(write(false)), inLockedChunks(t, write(true), passphrase)
}

func olderPart(name string, content []byte) []byte {
	out := append(binary.BigEndian.AppendUint16(nil, uint16(len(name))), name...)
	if len(content) > 0 {
		out = append(binary.BigEndian.AppendUint32(out, uint32(len(content))), content...)
	}
	return binary.BigEndian.AppendUint32(out, 0)
}

func inChunks(content []byte) []byte {
	file, sum := []byte("KAMBK2"), sha256.Sum256([]byte("KAMBK2"))
	for left := content; len(left) > 0; {
		chunk := left[:min(64<<10, len(left))]
		left = left[len(chunk):]
		head := append(binary.BigEndian.AppendUint32(nil, uint32(len(chunk))), 0)
		if len(left) == 0 {
			head[4] = 1
		}
		sum = sha256.Sum256(slices.Concat(sum[:], head, chunk))
		file = slices.Concat(file, head, chunk, sum[:])
	}
	return file
}

func inLockedChunks(t *testing.T, content []byte, passphrase string) []byte {
	t.Helper()
	salt := []byte("sixteen bytes ok")
	derived, err := scrypt.Key([]byte(passphrase), salt, 1<<15, 8, 1, 32)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(derived)
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	file := append([]byte("KAMBK1"), salt...)
	counter := uint64(0)
	for chunk := range slices.Chunk(content, 64<<10) {
		nonce := make([]byte, 12)
		binary.BigEndian.PutUint64(nonce[3:11], counter)
		if int(counter) == (len(content)-1)/(64<<10) {
			nonce[11] = 1
		}
		sealed := aead.Seal(nil, nonce, chunk, nil)
		file = append(binary.BigEndian.AppendUint32(file, uint32(len(sealed))), sealed...)
		counter++
	}
	return file
}
