package backups

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"

	"kam/internal/platform/product"

	"golang.org/x/crypto/scrypt"
)

// A backup file is "KAMBK1", a salt, and then chunks of at most 64 KiB, each sealed with AES-GCM under a key made
// from the passphrase. The nonce counts the chunks and marks the last one, so a cut or reordered file is noticed.
const (
	magic     = "KAMBK1"
	saltSize  = 16
	chunkSize = 64 << 10
)

// ErrPassphrase means the passphrase does not open the backup, or the file was changed.
var ErrPassphrase = errors.New("this passphrase does not open the backup, or the file is damaged")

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

type sealer struct {
	out     io.Writer
	aead    cipher.AEAD
	buf     []byte
	counter uint64
	closed  bool
}

// Seal returns a writer that encrypts into out. Close writes the last chunk; without it the file can't be opened.
func Seal(out io.Writer, passphrase string) (io.WriteCloser, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	aead, err := keyFrom(passphrase, salt)
	if err != nil {
		return nil, err
	}
	if _, err := out.Write(append([]byte(magic), salt...)); err != nil {
		return nil, err
	}
	return &sealer{out: out, aead: aead, buf: make([]byte, 0, chunkSize)}, nil
}

func (s *sealer) Write(p []byte) (int, error) {
	written := 0
	for len(p) > 0 {
		if len(s.buf) == chunkSize {
			if err := s.flush(false); err != nil {
				return written, err
			}
		}
		n := min(chunkSize-len(s.buf), len(p))
		s.buf = append(s.buf, p[:n]...)
		p, written = p[n:], written+n
	}
	return written, nil
}

func (s *sealer) flush(last bool) error {
	sealed := s.aead.Seal(nil, nonce(s.counter, last), s.buf, nil)
	s.counter++
	s.buf = s.buf[:0]
	size := make([]byte, 4)
	binary.BigEndian.PutUint32(size, uint32(len(sealed)))
	if _, err := s.out.Write(size); err != nil {
		return err
	}
	_, err := s.out.Write(sealed)
	return err
}

func (s *sealer) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	return s.flush(true)
}

type opener struct {
	in      io.Reader
	aead    cipher.AEAD
	plain   []byte
	counter uint64
	done    bool
}

// Open returns a reader of what Seal wrote. It fails with ErrPassphrase on a wrong passphrase or a changed file.
func Open(in io.Reader, passphrase string) (io.Reader, error) {
	head := make([]byte, len(magic)+saltSize)
	if _, err := io.ReadFull(in, head); err != nil || string(head[:len(magic)]) != magic {
		return nil, errors.New("this is not a backup of " + product.Name)
	}
	aead, err := keyFrom(passphrase, head[len(magic):])
	if err != nil {
		return nil, err
	}
	return &opener{in: in, aead: aead}, nil
}

func (o *opener) Read(p []byte) (int, error) {
	for len(o.plain) == 0 {
		if o.done {
			return 0, io.EOF
		}
		size := make([]byte, 4)
		if _, err := io.ReadFull(o.in, size); err != nil {
			return 0, errors.New("the backup ends too early: the file is cut off")
		}
		length := binary.BigEndian.Uint32(size)
		if length > chunkSize+uint32(o.aead.Overhead()) {
			return 0, ErrPassphrase
		}
		sealed := make([]byte, length)
		if _, err := io.ReadFull(o.in, sealed); err != nil {
			return 0, errors.New("the backup ends too early: the file is cut off")
		}
		plain, err := o.aead.Open(nil, nonce(o.counter, false), sealed, nil)
		if err != nil {
			if plain, err = o.aead.Open(nil, nonce(o.counter, true), sealed, nil); err != nil {
				return 0, ErrPassphrase
			}
			o.done = true
		}
		o.counter++
		o.plain = plain
	}
	n := copy(p, o.plain)
	o.plain = o.plain[n:]
	return n, nil
}
