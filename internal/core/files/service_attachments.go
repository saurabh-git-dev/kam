package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"kam/internal/platform/product"
)

const AttachmentLimit = 200_000_000

const AttachmentTime = 10 * time.Minute

func ValidFileName(name string) bool {
	return name != "" && name != "." && name != ".." && utf8.ValidString(name) && utf8.RuneCountInString(name) <= 200 &&
		!strings.ContainsAny(name, "/\\") && strings.IndexFunc(name, unicode.IsControl) < 0
}

// ReceivedFile waits in a temporary file, because its checksum must be known before it is stored.
type ReceivedFile struct {
	*os.File
	Size              int64
	MediaType, Digest string
}

func (f ReceivedFile) Discard() { DiscardTransfer(f.File) }

func ReceiveFile(body io.Reader) (ReceivedFile, error) {
	file, err := os.CreateTemp("", product.Name+"-upload-*")
	if err != nil {
		return ReceivedFile{}, err
	}
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, digest), body)
	var head [512]byte
	n := 0
	if err == nil {
		if n, err = file.ReadAt(head[:], 0); errors.Is(err, io.EOF) {
			err = nil
		}
	}
	if err != nil {
		DiscardTransfer(file)
		return ReceivedFile{}, err
	}
	// Detect from file contents. Never use the supplied filename to serve active content.
	mediaType, _, _ := mime.ParseMediaType(http.DetectContentType(head[:n]))
	return ReceivedFile{file, size, mediaType, hex.EncodeToString(digest.Sum(nil))}, nil
}

func (s Service) PutFile(ctx context.Context, file ReceivedFile) (uuid.UUID, error) {
	id := uuid.New()
	return id, s.putFile(ctx, id, file)
}

func (s Service) putFile(ctx context.Context, id uuid.UUID, file ReceivedFile) error {
	resp, err := s.Attachments.Put(ctx, id.String(), io.NewSectionReader(file, 0, file.Size), file.Size, file.Digest)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// The browser may seek to the end of an MP4 for metadata before decoding
// its first frame. Bound each read at the object store as well as in the UI.
func ThumbnailRange(header string, size int64) (int64, int64, bool) {
	const chunk int64 = 1 << 20
	start, end := int64(0), size-1
	if size <= 0 {
		return 0, 0, false
	}
	if header != "" {
		value, ok := strings.CutPrefix(header, "bytes=")
		left, right, split := strings.Cut(value, "-")
		if !ok || !split {
			return 0, 0, false
		}
		n, err := strconv.ParseUint(left, 10, 63)
		if err != nil || int64(n) >= size {
			return 0, 0, false
		}
		start = int64(n)
		if right != "" {
			n, err = strconv.ParseUint(right, 10, 63)
			if err != nil || int64(n) < start {
				return 0, 0, false
			}
			end = min(int64(n), end)
		}
	}
	return start, start + min(end-start, chunk-1), true
}

func (s Service) DeleteObject(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	resp, err := s.Attachments.Delete(ctx, id.String())
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func DiscardTransfer(file *os.File) {
	file.Close()
	os.Remove(file.Name())
}
