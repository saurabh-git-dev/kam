package backups

import (
	"archive/zip"
	"bufio"
	"compress/flate"
	"encoding/json"
	"errors"
	"io"
	"os"

	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// A backup is a ZIP that anyone can open: the manifest, then the rows of each table as CSV. In the CSV, nothing between
// two commas is NULL and "" is empty text. The ZIP's own checksums find a damaged file. They are no protection against
// someone who changes the file on purpose.
const (
	formatVersion = 3
	zipMagic      = "PK\x03\x04"
	partManifest  = "manifest.json"
	maxManifest   = 16 << 20
	byteOrderMark = "\ufeff" // Excel takes a CSV for UTF-8 only with it.
	csvWithHeader = "FORMAT csv, ENCODING 'UTF8', HEADER"
)

const (
	notABackup = support.Refusal("This is not a backup of " + product.Name + ".")
	errDamaged = support.Refusal("The backup file is damaged. Choose another one.")
	errCut     = support.Refusal("The backup file is cut off or damaged: it ends too early. Choose another one.")
)

const errChanged = support.Refusal("This backup is not as " + product.Name + " made it: files in it are missing, come twice or don't belong there. Choose another one.")

func tableFile(table string) string { return "tables/" + table + ".csv" }

// opened is a backup file whose manifest was read.
type opened struct {
	Manifest
	// rows gives those of one table.
	rows        func(Table) (io.Reader, error)
	copyOptions string
}

// unknown refuses a backup of a newer version, which has something that this one can't restore.
func (m Manifest) unknown(what string) support.Refusal {
	made := "a newer " + product.Name
	if m.Version != "" {
		made = product.Name + " " + m.Version
	}
	return support.Refusal("This backup was made with " + made + " and has " + what + " that this " + product.Name + " (" + product.Version +
		") doesn't know. Update this " + product.Name + " first, then restore.")
}

// Inspect reads only the manifest.
func Inspect(file io.ReaderAt, size int64) (Manifest, error) {
	b, err := openFile(file, size)
	return b.Manifest, err
}

func openFile(file io.ReaderAt, size int64) (opened, error) {
	zipped, err := isZip(file)
	if err != nil {
		return opened{}, err
	}
	if !zipped {
		return opened{}, notABackup
	}
	b, err := openZip(file, size)
	if err == nil && b.KeyFingerprint == "" {
		err = support.Refusal("The backup file is damaged: it doesn't say which KAM_SECRET_KEY it belongs to.")
	}
	return b, err
}

func isZip(file io.ReaderAt) (bool, error) {
	head := make([]byte, len(zipMagic))
	if n, err := file.ReadAt(head, 0); err != nil && n < len(head) && !errors.Is(err, io.EOF) {
		return false, err
	}
	return string(head) == zipMagic, nil
}

// openZip takes only the manifest and the tables it names. Whether kam has such tables is checked when they are filled.
func openZip(file io.ReaderAt, size int64) (opened, error) {
	b := opened{copyOptions: " WITH (" + csvWithHeader + " MATCH)"}
	archive, err := zip.NewReader(file, size)
	if errors.Is(err, zip.ErrFormat) {
		return b, errCut
	}
	if err != nil {
		return b, zipError(err)
	}
	files := map[string]*zip.File{}
	for _, f := range archive.File {
		if files[f.Name] != nil {
			return b, errChanged
		}
		files[f.Name] = f
	}
	if files[partManifest] == nil {
		return b, notABackup
	}
	raw, err := readManifest(files[partManifest])
	if err != nil {
		return b, err
	}
	if err := json.Unmarshal(raw, &b.Manifest); err != nil {
		return b, errDamaged
	}
	if b.Format > formatVersion {
		return b, b.unknown("a file format")
	}
	if b.Format != formatVersion {
		return b, notABackup
	}
	delete(files, partManifest)
	tables := map[string]*zip.File{}
	for _, t := range b.Tables {
		name := tableFile(t.Name)
		if files[name] == nil {
			return b, errChanged
		}
		tables[t.Name] = files[name]
		delete(files, name)
	}
	if len(files) > 0 {
		return b, errChanged
	}
	b.rows = func(t Table) (io.Reader, error) {
		in, err := tables[t.Name].Open()
		if err != nil {
			return nil, zipError(err)
		}
		rows := bufio.NewReader(in)
		if mark, _ := rows.Peek(len(byteOrderMark)); string(mark) == byteOrderMark {
			_, err = rows.Discard(len(byteOrderMark))
		}
		return rows, err
	}
	return b, nil
}

func readManifest(file *zip.File) ([]byte, error) {
	in, err := file.Open()
	if err != nil {
		return nil, zipError(err)
	}
	defer in.Close()
	raw, err := io.ReadAll(io.LimitReader(in, maxManifest+1))
	if err == nil && len(raw) > maxManifest {
		err = errDamaged
	}
	return raw, zipError(err)
}

// zipError tells a damaged file from one that could not be read, for example because the storage did not answer.
func zipError(err error) error {
	_, corrupt := errors.AsType[flate.CorruptInputError](err)
	if corrupt || errors.Is(err, zip.ErrFormat) || errors.Is(err, zip.ErrChecksum) || errors.Is(err, zip.ErrAlgorithm) ||
		errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
		return errDamaged
	}
	return err
}

// whole copies a backup to a file of this server and reads it to its end, so that a damaged one is found before
// anything is replaced, and what is restored is what was checked. The caller closes and removes the file.
func whole(in io.Reader) (*os.File, opened, error) {
	file, err := os.CreateTemp("", product.Name+"-restore-*")
	if err != nil {
		return nil, opened{}, err
	}
	b, err := func() (opened, error) {
		size, err := io.Copy(file, in)
		if err != nil {
			return opened{}, err
		}
		if err := check(file, size); err != nil {
			return opened{}, err
		}
		return openFile(file, size)
	}()
	if err != nil {
		return nil, opened{}, errors.Join(err, discard(file))
	}
	return file, b, nil
}

func check(file io.ReaderAt, size int64) error {
	if zipped, err := isZip(file); err != nil {
		return err
	} else if !zipped {
		return notABackup
	}
	b, err := openZip(file, size)
	if err != nil {
		return err
	}
	for _, t := range b.Tables {
		rows, err := b.rows(t)
		if err != nil {
			return err
		}
		if _, err := io.Copy(io.Discard, rows); err != nil {
			return zipError(err)
		}
	}
	return nil
}

func discard(file *os.File) error { return errors.Join(file.Close(), os.Remove(file.Name())) }
