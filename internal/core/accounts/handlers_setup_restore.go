package accounts

import (
	"errors"
	"strings"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/backups"
	"kam/internal/core/base"
	"kam/internal/platform/config"
	"kam/internal/platform/objectstore"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// On a new server, before the first account, someone with the setup code may restore a backup from S3 instead.

// SetupRestoreInput is the setup code, where the backups are, and, once one is chosen, which backup and how to open it.
type SetupRestoreInput struct {
	Code       string               `json:"code,omitempty" check:"max=4000"`
	Storage    backups.StorageInput `json:"storage"`
	Key        string               `json:"key,omitempty" check:"max=4000"`
	Passphrase string               `json:"passphrase,omitempty" check:"max=4000"`
	TurnOff    backups.TurnOff      `json:"turnOff"`
}

// setupStore checks the setup code, that nobody is Root yet, and opens the storage as typed.
func (s Handlers) setupStore(c *gin.Context, step string) (SetupRestoreInput, *objectstore.S3, string, bool) {
	var input SetupRestoreInput
	if !base.Bind(c, &input) {
		return input, nil, "", false
	}
	if _, ok := s.attempt(c, "restore-"+step, ""); !ok {
		return input, nil, "", false
	}
	ctx := c.Request.Context()
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		matches, err := q.SetupCodeMatches(ctx, support.Digest(strings.TrimSpace(input.Code)))
		if err != nil {
			return err
		}
		settings, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		if err != nil {
			return err
		}
		if !matches || settings.HasRoot {
			return support.Kept("That setup code is not right. Use the newest one in the server log.")
		}
		return nil
	})
	if err != nil {
		base.SettingsError(c, err)
		return input, nil, "", false
	}
	// The storage is checked only for someone with the setup code.
	in := input.Storage
	var problems []base.FieldError
	prefix, err := backups.CleanPrefix(in.Prefix)
	if err != nil {
		problems = append(problems, base.FieldError{Pointer: "#/storage/prefix", Detail: err.Error()})
	}
	bucket, err := objectstore.Open(config.Storage{Endpoint: strings.TrimSpace(in.Endpoint), Bucket: strings.TrimSpace(in.Bucket), Region: strings.TrimSpace(in.Region),
		Addressing: in.Addressing, AccessKey: strings.TrimSpace(in.AccessKey), SecretKey: in.SecretKey})
	if err != nil {
		problems = append(problems, base.FieldError{Pointer: "#/storage", Detail: err.Error()})
	}
	if base.Refuse(c, problems...) {
		return input, nil, "", false
	}
	return input, bucket, prefix, true
}

func storageFailure(c *gin.Context, err error) {
	var kept support.Kept
	switch {
	case errors.As(err, &kept):
		base.SettingsError(c, err)
	case errors.Is(err, backups.ErrPassphrase):
		base.SettingsRefusal(c, "This passphrase does not open the backup, or the file is damaged.")
	default:
		base.Problem(c, base.Upstream, "The storage answered with an error: "+app.ErrorText(err))
	}
}

// SetupBackups lists the database backups in the storage as typed.
func (s Handlers) SetupBackups(c *gin.Context) {
	_, bucket, prefix, ok := s.setupStore(c, "list")
	if !ok {
		return
	}
	list, err := backups.ListIn(c.Request.Context(), bucket, prefix)
	if err != nil {
		storageFailure(c, err)
		return
	}
	base.List(c, list, "")
}

func (s Handlers) setupManifest(c *gin.Context, step string) (SetupRestoreInput, backups.Source, backups.Manifest, bool) {
	input, bucket, prefix, ok := s.setupStore(c, step)
	if !ok {
		return input, nil, backups.Manifest{}, false
	}
	if !strings.HasPrefix(input.Key, prefix) {
		base.Refuse(c, base.FieldError{Pointer: "#/key", Detail: "Choose one of the listed backups."})
		return input, nil, backups.Manifest{}, false
	}
	source := backups.FromStore(bucket, input.Key)
	manifest, err := backups.Read(c.Request.Context(), source, input.Passphrase)
	if err != nil {
		storageFailure(c, err)
		return input, nil, manifest, false
	}
	return input, source, manifest, true
}

// SetupCheck says what may not work after restoring the backup here.
func (s Handlers) SetupCheck(c *gin.Context) {
	_, _, manifest, ok := s.setupManifest(c, "check")
	if !ok {
		return
	}
	c.JSON(200, SetupCheckAnswer{Summary: manifest.Summary, CreatedAt: manifest.CreatedAt, Origin: manifest.Origin, Warnings: backups.NewService(s.App).Check(c.Request.Context(), manifest)})
}

// SetupRestore restores the backup in the background. There is no data yet, so nothing is backed up first.
func (s Handlers) SetupRestore(c *gin.Context) {
	input, source, manifest, ok := s.setupManifest(c, "restore")
	if !ok {
		return
	}
	service := backups.NewService(s.App)
	for _, w := range service.Check(c.Request.Context(), manifest) {
		if w.Blocks {
			base.SettingsRefusal(c, w.Text)
			return
		}
	}
	if err := service.Start(source, input.Passphrase, input.TurnOff, false); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(202)
}

// SetupCheckAnswer is what a backup holds and what may not work on this server after restoring it.
type SetupCheckAnswer struct {
	CreatedAt time.Time         `json:"createdAt"`
	Origin    string            `json:"origin"`
	Summary   backups.Summary   `json:"summary"`
	Warnings  []backups.Warning `json:"warnings"`
}
