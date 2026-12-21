package backups

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"kam/internal/platform/product"
)

const smallManifest = `{"format":3,"version":"0.2.0","keyFingerprint":"f","tables":[{"name":"people","columns":["id"],"rows":1}]}`

// zipOf makes a ZIP of names and contents.
func zipOf(t *testing.T, files ...string) []byte {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for one := range slices.Chunk(files, 2) {
		f, err := w.Create(one[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(f, one[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestOnlyWholeZipsAreRestored(t *testing.T) {
	const manifest, people, rows = "manifest.json", "tables/people.csv", "id\n1\n"
	file := zipOf(t, manifest, smallManifest, people, rows)
	changed := bytes.Clone(file)
	changed[bytes.Index(changed, []byte(people))+len(people)+1] ^= 1
	newer := strings.Replace(smallManifest, `"format":3`, `"format":4`, 1)
	for name, one := range map[string]struct {
		file []byte
		want string
	}{
		"a changed row":               {changed, string(errDamaged)},
		"without its end":             {file[:len(file)-1], string(errCut)},
		"only its first half":         {file[:len(file)/2], string(errCut)},
		"a manifest that is no JSON":  {zipOf(t, manifest, "{"), string(errDamaged)},
		"a manifest without end":      {zipOf(t, manifest, `{"origin":"`+strings.Repeat("a", maxManifest)+`"}`), string(errDamaged)},
		"another ZIP":                 {zipOf(t, "letter.txt", "Dear all"), string(notABackup)},
		"another program's manifest":  {zipOf(t, manifest, `{"name":"An extension"}`), string(notABackup)},
		"no key":                      {zipOf(t, manifest, `{"format":3}`), "KAM_SECRET_KEY"},
		"a table that is missing":     {zipOf(t, manifest, smallManifest), string(errChanged)},
		"a table that comes twice":    {zipOf(t, manifest, smallManifest, people, rows, people, rows), string(errChanged)},
		"a manifest that comes twice": {zipOf(t, manifest, smallManifest, people, rows, manifest, smallManifest), string(errChanged)},
		"a file outside of it":        {zipOf(t, manifest, smallManifest, people, rows, "../../etc/cron.d/x", "x"), string(errChanged)},
		"a newer kind of file": {zipOf(t, manifest, newer, "rows/1", rows), "This backup was made with " + product.Name +
			" 0.2.0 and has a file format that this kam (dev) doesn't know. Update this kam first, then restore."},
	} {
		copied, _, err := whole(bytes.NewReader(one.file), "")
		if err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: %v", name, err)
		}
		if err == nil {
			_ = discard(copied)
		}
	}
	copied, b, err := whole(bytes.NewReader(file), "")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(copied.Name()); err != nil || !bytes.Equal(got, file) {
		t.Error("the copy that is restored is not the file that was checked:", err)
	}
	if in, err := b.rows(b.Tables[0]); err != nil {
		t.Error(err)
	} else if got, err := io.ReadAll(in); err != nil || string(got) != rows {
		t.Errorf("%q %v", got, err)
	}
	if err := discard(copied); err != nil {
		t.Error(err)
	}
}

type noStorage struct{ *bytes.Reader }

var errNoStorage = errors.New("the storage does not answer")

func (noStorage) ReadAt([]byte, int64) (int, error) { return 0, errNoStorage }

func TestStorageThatFailsIsNoDamagedBackup(t *testing.T) {
	if _, err := Inspect(noStorage{}, 1000, ""); !errors.Is(err, errNoStorage) {
		t.Error(err)
	}
}

func TestBackupNames(t *testing.T) {
	for name, want := range map[string]bool{
		"kam-20260102-030405.zip":        true,
		"kam-20260102-030405.kam-backup": true,
		"kam-20260102-030405.zip.part":   false,
		"kam-holiday.zip":                false,
	} {
		if backupName.MatchString(name) != want {
			t.Error(name)
		}
	}
}
