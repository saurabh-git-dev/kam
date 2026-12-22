package files

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// DownloadTime is how long an address gives out its file.
const DownloadTime = 10 * time.Minute

var ErrDownloadEnded = errors.New("the download address was changed or is too old")

// Download is one stored file that an app may fetch. The address holds all of it, sealed. It works until Ends and not
// only once, so that a download which broke off can start again.
type Download struct {
	Grant, File uuid.UUID
	Ends        time.Time
}

const downloadPurpose = "key for download addresses v1"

func (s Service) SealDownload(d Download) (string, error) { return s.seal(downloadPurpose, d) }

func (s Service) OpenDownload(token string) (Download, error) {
	var d Download
	if err := s.open(downloadPurpose, token, &d, ErrDownloadEnded); err != nil {
		return d, err
	}
	if !time.Now().Before(d.Ends) {
		return d, ErrDownloadEnded
	}
	return d, nil
}
