package files

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// UploadTime is how long an address for one file takes a send.
const UploadTime = 10 * time.Minute

var (
	ErrUploadEnded = errors.New("the upload address was changed or is too old")
	ErrUploadUsed  = errors.New("the upload address was used already")
	ErrStorage     = errors.New("the file storage failed")
)

// Upload is one file that an app may send. The address holds all of it, sealed, so nothing is saved before the file
// comes. The file gets the ID that is in the address, which makes the address work only once.
type Upload struct {
	Grant, File uuid.UUID
	Name        string
	Size        int64
	Ends        time.Time
}

const uploadPurpose = "key for upload addresses v1"

func (s Service) SealUpload(u Upload) (string, error) {
	key, err := s.IntegrationCipher.For(uploadPurpose)
	if err != nil {
		return "", err
	}
	plain, err := json.Marshal(u)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(key.Seal(nil, nil, plain, nil)), nil
}

func (s Service) OpenUpload(token string) (Upload, error) {
	key, err := s.IntegrationCipher.For(uploadPurpose)
	if err != nil {
		return Upload{}, err
	}
	var u Upload
	sealed, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return u, ErrUploadEnded
	}
	plain, err := key.Open(nil, nil, sealed, nil)
	if err != nil {
		return u, ErrUploadEnded
	}
	if err := json.Unmarshal(plain, &u); err != nil {
		return u, err
	}
	if !time.Now().Before(u.Ends) {
		return u, ErrUploadEnded
	}
	return u, nil
}

// Used spares a second send the transfer. KeepUpload is what makes sure.
func (s Service) Used(ctx context.Context, u Upload) error {
	taken, err := s.Queries.FileIDTaken(ctx, u.File)
	if err == nil && taken {
		err = ErrUploadUsed
	}
	return err
}

// KeepUpload stores the file as a draft of this person. The row comes before the bytes: of two sends at once, the second
// waits for the first and is then refused, before it could write over the stored file.
func (s Service) KeepUpload(ctx context.Context, person uuid.UUID, u Upload, file ReceivedFile, modified int64) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		err := AddDraft(ctx, tx, person, u.File, u.Name, file, modified)
		if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23505" {
			return ErrUploadUsed
		}
		if err != nil {
			return err
		}
		if err := s.putFile(ctx, u.File, file); err != nil {
			return fmt.Errorf("%w: %w", ErrStorage, err)
		}
		return nil
	})
}

// WrongSize is a file that is not as long as was said.
type WrongSize struct{ Want int64 }

func (w WrongSize) Error() string {
	return fmt.Sprintf("The file must have exactly %d bytes, as was said when asking for this address. Nothing was stored.", w.Want)
}

// Exactly reads body and fails with WrongSize when it is shorter or longer than size.
func Exactly(body io.ReadCloser, size int64) io.ReadCloser {
	return &exactReader{ReadCloser: body, want: size, left: size}
}

type exactReader struct {
	io.ReadCloser
	want, left int64
}

func (r *exactReader) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	r.left -= int64(n)
	ended := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
	if r.left < 0 || ended && r.left > 0 {
		return n, WrongSize{r.want}
	}
	return n, err
}
