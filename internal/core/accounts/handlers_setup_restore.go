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

// On a new server, before the first account, whoever may set it up may restore a backup from S3 instead.

type SetupRestoreInput struct {
	Code       string               `json:"code,omitempty" check:"max=4000"`
	Storage    backups.StorageInput `json:"storage"`
	Key        string               `json:"key,omitempty" check:"max=4000"`
	Passphrase string               `json:"passphrase,omitempty" check:"max=4000"`
	TurnOff    backups.TurnOff      `json:"turnOff"`
	OtherKey   bool                 `json:"otherKey,omitempty" doc:"Go on although the backup belongs to another KAM_SECRET_KEY, so its saved keys and tokens are lost."`
}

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
		_, err := s.Service.maySetUp(ctx, tx, input.Code)
		return err
	})
	if err != nil {
		base.SettingsError(c, err)
		return input, nil, "", false
	}
	// The storage is checked only for someone who may set up this kam.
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

func (s Handlers) SetupCheck(c *gin.Context) {
	_, _, manifest, ok := s.setupManifest(c, "check")
	if !ok {
		return
	}
	c.JSON(200, SetupCheckAnswer{Summary: manifest.Summary, CreatedAt: manifest.CreatedAt, Origin: manifest.Origin, SameKey: s.Backups.SameKey(manifest), Warnings: s.Backups.Check(c.Request.Context(), manifest)})
}

// SetupRestore restores the backup in the background. There is no data yet, so nothing is backed up first.
func (s Handlers) SetupRestore(c *gin.Context) {
	input, source, manifest, ok := s.setupManifest(c, "restore")
	if !ok {
		return
	}
	for _, w := range s.Backups.Check(c.Request.Context(), manifest) {
		if w.Blocks {
			base.SettingsRefusal(c, w.Text)
			return
		}
	}
	if !input.OtherKey && !s.Backups.SameKey(manifest) {
		base.SettingsRefusal(c, backups.ErrOtherKey.Error())
		return
	}
	if err := s.Backups.Start(source, input.Passphrase, backups.Choices{TurnOff: input.TurnOff, OtherKey: input.OtherKey}, false); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(202)
}

type SetupCheckAnswer struct {
	CreatedAt time.Time         `json:"createdAt"`
	Origin    string            `json:"origin"`
	SameKey   bool              `json:"sameKey" doc:"Whether this server has the KAM_SECRET_KEY that the backup's keys and tokens were saved with."`
	Summary   backups.Summary   `json:"summary"`
	Warnings  []backups.Warning `json:"warnings"`
}
