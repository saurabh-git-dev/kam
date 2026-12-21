package backups

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"io"
	"os"

	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"golang.org/x/crypto/scrypt"
)

// A backup file is "KAMBK2" and then chunks: the length of the data, a mark that says whether it is the last chunk, at
// most 64 KiB of data, and a checksum. Each checksum covers the one before it, so a cut, reordered or damaged file is
// noticed. It is no protection against someone who changes the file on purpose.
const (
	magic     = "KAMBK2"
	chunkSize = 64 << 10
)

// Older versions encrypted the file: "KAMBK1", a salt, and chunks sealed with AES-GCM under a key made from a passphrase.
// The nonce counts the chunks and marks the last one. These files are only read.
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

type packer struct {
	out    io.Writer
	sums   checksums
	buf    []byte
	closed bool
}

// Pack returns a writer that writes a backup file into out. Close writes the last chunk; without it the file can't be read.
func Pack(out io.Writer) (io.WriteCloser, error) {
	if _, err := io.WriteString(out, magic); err != nil {
		return nil, err
	}
	return &packer{out: out, sums: newChecksums(), buf: make([]byte, 0, chunkSize)}, nil
}

func (p *packer) Write(b []byte) (int, error) {
	written := 0
	for len(b) > 0 {
		if len(p.buf) == chunkSize {
			if err := p.flush(0); err != nil {
				return written, err
			}
		}
		n := min(chunkSize-len(p.buf), len(b))
		p.buf = append(p.buf, b[:n]...)
		b, written = b[n:], written+n
	}
	return written, nil
}

func (p *packer) flush(last byte) error {
	head := append(binary.BigEndian.AppendUint32(nil, uint32(len(p.buf))), last)
	for _, b := range [][]byte{head, p.buf, p.sums.next(head, p.buf)} {
		if _, err := p.out.Write(b); err != nil {
			return err
		}
	}
	p.buf = p.buf[:0]
	return nil
}

func (p *packer) Close() error {
	if p.closed {
		return nil
	}
	p.closed = true
	return p.flush(1)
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

// Open returns a reader of what Pack wrote, or of an older encrypted file, for which it needs the passphrase.
func Open(in io.Reader, passphrase string) (io.Reader, error) {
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

// whole copies a backup to a file of this server and reads it to its end, so that a damaged one is found before
// anything is replaced, and what is restored is what was checked. The caller closes and removes the file.
func whole(in io.Reader, passphrase string) (*os.File, error) {
	file, err := os.CreateTemp("", product.Name+"-restore-*")
	if err != nil {
		return nil, err
	}
	err = func() error {
		plain, err := Open(io.TeeReader(in, file), passphrase)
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
		_, err = file.Seek(0, io.SeekStart)
		return err
	}()
	if err != nil {
		return nil, errors.Join(err, discard(file))
	}
	return file, nil
}

func discard(file *os.File) error { return errors.Join(file.Close(), os.Remove(file.Name())) }
