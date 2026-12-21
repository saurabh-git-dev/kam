package backups

import (
	"bufio"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"kam/internal/core/app"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"golang.org/x/crypto/scrypt"
)

// The backups of kam 0.1.0 and before are only read. Those of 0.1.0 are "KAMBK2" and then chunks: the length of the data,
// a mark that says whether it is the last chunk, at most 64 KiB of data, and a checksum. Each checksum covers the one
// before it, so a cut, reordered or damaged file is noticed.
const (
	magic     = "KAMBK2"
	chunkSize = 64 << 10
)

// Earlier ones are encrypted: "KAMBK1", a salt, and chunks sealed with AES-GCM under a key made from a passphrase.
// The nonce counts the chunks and marks the last one.
const (
	lockedMagic = "KAMBK1"
	saltSize    = 16
)

const (
	ErrPassphrase      = support.Kept("This passphrase does not open the backup, or the file is damaged.")
	ErrNeedsPassphrase = support.Kept("This backup is from an older " + product.Name + " and is encrypted. Type the passphrase it was made with.")
	errDamaged         = support.Kept("The backup file is damaged. Choose another one.")
	errCut             = support.Kept("The backup file is cut off or damaged: it ends too early. Choose another one.")
)

// checksums gives the checksum of one chunk after another.
type checksums struct{ last [sha256.Size]byte }

func newChecksums() checksums { return checksums{sha256.Sum256([]byte(magic))} }

func (c *checksums) next(head, data []byte) []byte {
	hash := sha256.New()
	hash.Write(c.last[:])
	hash.Write(head)
	hash.Write(data)
	hash.Sum(c.last[:0])
	return c.last[:]
}

// chunkReader reads the content of a backup file. next gives the data of the next chunk, and whether it is the last one.
type chunkReader struct {
	next  func() (data []byte, last bool, err error)
	plain []byte
	done  bool
}

func (r *chunkReader) Read(p []byte) (int, error) {
	for len(r.plain) == 0 {
		if r.done {
			return 0, io.EOF
		}
		var err error
		if r.plain, r.done, err = r.next(); err != nil {
			return 0, err
		}
	}
	n := copy(p, r.plain)
	r.plain = r.plain[n:]
	return n, nil
}

// openChunks returns a reader of what the chunks hold. An encrypted file needs its passphrase.
func openChunks(in io.Reader, passphrase string) (io.Reader, error) {
	head := make([]byte, len(magic))
	if _, err := io.ReadFull(in, head); err != nil {
		return nil, notABackup
	}
	switch string(head) {
	case magic:
		return openPlain(in), nil
	case lockedMagic:
		if passphrase == "" {
			return nil, ErrNeedsPassphrase
		}
		return openLocked(in, passphrase)
	}
	return nil, notABackup
}

const notABackup = support.Kept("This is not a backup of " + product.Name + ".")

func openPlain(in io.Reader) io.Reader {
	sums := newChecksums()
	return &chunkReader{next: func() ([]byte, bool, error) {
		head := make([]byte, 5)
		if _, err := io.ReadFull(in, head); err != nil {
			return nil, false, errCut
		}
		size, last := binary.BigEndian.Uint32(head), head[4]
		if size > chunkSize || last > 1 {
			return nil, false, errDamaged
		}
		data := make([]byte, size+sha256.Size)
		if _, err := io.ReadFull(in, data); err != nil {
			return nil, false, errCut
		}
		data, sum := data[:size], data[size:]
		if subtle.ConstantTimeCompare(sum, sums.next(head, data)) != 1 {
			return nil, false, errDamaged
		}
		return data, last == 1, nil
	}}
}

func openLocked(in io.Reader, passphrase string) (io.Reader, error) {
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(in, salt); err != nil {
		return nil, errCut
	}
	aead, err := keyFrom(passphrase, salt)
	if err != nil {
		return nil, err
	}
	counter := uint64(0)
	return &chunkReader{next: func() ([]byte, bool, error) {
		head := make([]byte, 4)
		if _, err := io.ReadFull(in, head); err != nil {
			return nil, false, errCut
		}
		size := binary.BigEndian.Uint32(head)
		if size > chunkSize+uint32(aead.Overhead()) {
			return nil, false, ErrPassphrase
		}
		sealed := make([]byte, size)
		if _, err := io.ReadFull(in, sealed); err != nil {
			return nil, false, errCut
		}
		last := false
		plain, err := aead.Open(nil, nonce(counter, false), sealed, nil)
		if err != nil {
			last = true
			if plain, err = aead.Open(nil, nonce(counter, true), sealed, nil); err != nil {
				return nil, false, ErrPassphrase
			}
		}
		counter++
		return plain, last, nil
	}}, nil
}

func keyFrom(passphrase string, salt []byte) (cipher.AEAD, error) {
	key, err := scrypt.Key([]byte(passphrase), salt, 1<<15, 8, 1, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func nonce(counter uint64, last bool) []byte {
	n := make([]byte, 12)
	binary.BigEndian.PutUint64(n[3:11], counter)
	if last {
		n[11] = 1
	}
	return n
}

// checkOlder reads a file to its end, so that a damaged one is found.
func checkOlder(in io.Reader, passphrase string) error {
	plain, err := openChunks(in, passphrase)
	if err != nil {
		return err
	}
	if _, err := io.Copy(io.Discard, plain); err != nil {
		return err
	}
	if n, err := io.Copy(io.Discard, io.LimitReader(in, 1)); err != nil {
		return err
	} else if n > 0 {
		return errDamaged
	}
	return nil
}

// The chunks hold a gzip of parts: the manifest, the key in formatWithKey, and the rows of each table as COPY writes
// them. A part is its name, then its content in pieces with their length, and an empty piece at the end.
const (
	formatInChunks = 2
	formatWithKey  = 1 // Before KAM_SECRET_KEY. Its second part is the key itself, which is only compared.
	partKey        = "integration.key"
	partTable      = "table:"
)

type reader struct {
	r      *bufio.Reader
	left   uint32
	done   bool
	inPart bool
}

func newReader(r io.Reader) (*reader, error) {
	zipped, err := gzip.NewReader(r)
	if err != nil {
		if _, kept := errors.AsType[support.Kept](err); kept {
			return nil, err
		}
		return nil, fmt.Errorf("the backup can't be read: %w", err)
	}
	return &reader{r: bufio.NewReaderSize(zipped, 256<<10)}, nil
}

func (p *reader) next() (string, error) {
	if p.inPart && !p.done {
		// The previous part was not read to its end.
		if _, err := io.Copy(io.Discard, p); err != nil {
			return "", err
		}
	}
	var size uint16
	if err := binary.Read(p.r, binary.BigEndian, &size); err != nil {
		return "", err
	}
	name := make([]byte, size)
	if _, err := io.ReadFull(p.r, name); err != nil {
		return "", err
	}
	p.done, p.left, p.inPart = false, 0, true
	return string(name), nil
}

func (p *reader) Read(b []byte) (int, error) {
	if p.done {
		return 0, io.EOF
	}
	if p.left == 0 {
		if err := binary.Read(p.r, binary.BigEndian, &p.left); err != nil {
			return 0, err
		}
		if p.left == 0 {
			p.done = true
			return 0, io.EOF
		}
	}
	if uint32(len(b)) > p.left {
		b = b[:p.left]
	}
	n, err := p.r.Read(b)
	p.left -= uint32(n)
	return n, err
}

func (p *reader) whole(want string, limit int64) ([]byte, error) {
	name, err := p.next()
	if err != nil {
		return nil, err
	}
	if name != want {
		return nil, fmt.Errorf("the backup is damaged: %s is missing", want)
	}
	b, err := io.ReadAll(io.LimitReader(p, limit))
	if err != nil {
		return nil, err
	}
	if !p.done {
		return nil, fmt.Errorf("the backup is damaged: %s is too large", want)
	}
	return b, nil
}

func openOlder(in io.Reader, passphrase string) (opened, error) {
	var b opened
	plain, err := openChunks(in, passphrase)
	if err != nil {
		return b, err
	}
	parts, err := newReader(plain)
	if err != nil {
		return b, err
	}
	raw, err := parts.whole(partManifest, maxManifest)
	if err != nil {
		return b, err
	}
	if err := json.Unmarshal(raw, &b.Manifest); err != nil {
		return b, errors.New("the backup is damaged: its manifest can't be read")
	}
	switch b.Format {
	case formatInChunks:
	case formatWithKey:
		key, err := parts.whole(partKey, 64)
		if err != nil {
			return b, err
		}
		b.KeyFingerprint = app.FingerprintOf(key)
	default:
		return b, b.unknown("a file format")
	}
	b.rows = func(t Table) (io.Reader, error) {
		name, err := parts.next()
		if err != nil {
			return nil, fmt.Errorf("the backup is damaged: %w", err)
		}
		if name != partTable+t.Name {
			return nil, fmt.Errorf("the backup is damaged: %s is not where it should be", t.Name)
		}
		return parts, nil
	}
	return b, nil
}
