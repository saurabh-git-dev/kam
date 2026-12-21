package backups

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) ShowBackups(c *gin.Context) {
	ctx := c.Request.Context()
	settings, err := s.Service.Settings(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	runs, err := s.Queries.BackupRuns(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	answer := ShowBackupsAnswer{Settings: settings, Runs: make([]BackupRun, len(runs)), Restore: Status()}
	for i, run := range runs {
		answer.Runs[i] = BackupRun(run)
	}
	c.JSON(200, answer)
}

func (s Handlers) SaveBackups(c *gin.Context) {
	var input SettingsInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Passphrase != "" && utf8.RuneCountInString(input.Passphrase) < 12 {
		problems = append(problems, base.FieldError{Pointer: "#/passphrase", Detail: "Use a passphrase of at least 12 characters."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if s.SettingsChange(c, "Changed the backup settings", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return "", s.Service.Save(ctx, q, input)
	}) {
		c.Status(204)
	}
}

func (s Handlers) TestBackupStorage(c *gin.Context) {
	var input TestBackupStorageInput
	if !base.Bind(c, &input) {
		return
	}
	if err := s.Service.Test(c.Request.Context(), input.Purpose, input.Storage); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

// BackUpNow asks for a run. The background work starts it within a minute, without blocking anyone.
func (s Handlers) BackUpNow(c *gin.Context) {
	var input BackUpNowInput
	if !base.Bind(c, &input) {
		return
	}
	if _, _, err := s.Service.Store(c.Request.Context(), input.Kind); err != nil {
		base.SettingsError(c, err)
		return
	}
	if s.SettingsChange(c, "Started a backup", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return input.Kind, q.RequestBackupRun(ctx, input.Kind)
	}) {
		c.Status(204)
	}
}

func (s Handlers) ListBackups(c *gin.Context) {
	list, err := s.Service.List(c.Request.Context())
	if err != nil {
		backupFailure(c, err)
		return
	}
	base.List(c, list, "")
}

func backupFailure(c *gin.Context, err error) {
	var kept support.Kept
	switch {
	case errors.As(err, &kept):
		base.SettingsError(c, err)
	case errors.Is(err, ErrPassphrase):
		base.SettingsRefusal(c, "This passphrase does not open the backup, or the file is damaged.")
	default:
		base.Problem(c, base.Upstream, "The storage answered with an error: "+app.ErrorText(err))
	}
}

// Restore also needs the workspace's name typed as Confirm.
type RestoreInput struct {
	Key        string  `json:"key,omitempty" check:"max=4000"`
	Passphrase string  `json:"passphrase,omitempty" check:"max=4000"`
	TurnOff    TurnOff `json:"turnOff,omitzero"`
	OtherKey   bool    `json:"otherKey,omitempty" doc:"Go on although the backup belongs to another KAM_SECRET_KEY, so its saved keys and tokens are lost."`
	Confirm    string  `json:"confirm,omitempty" check:"max=4000"`
}

// CheckRestore reads the manifest of a backup and says what may not work after restoring it. Nothing changes.
func (s Handlers) CheckRestore(c *gin.Context) {
	var input RestoreInput
	if !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	bucket, prefix, err := s.Service.Store(ctx, Database)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if !strings.HasPrefix(input.Key, prefix) {
		base.Refuse(c, base.FieldError{Pointer: "#/key", Detail: "Choose one of the listed backups."})
		return
	}
	passphrase, ok := s.restorePassphrase(c, input.Passphrase)
	if !ok {
		return
	}
	manifest, err := Read(ctx, FromStore(bucket, input.Key), passphrase)
	if err != nil {
		backupFailure(c, err)
		return
	}
	name, err := s.Shared().InstanceName(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, CheckRestoreAnswer{Summary: manifest.Summary, CreatedAt: manifest.CreatedAt, Origin: manifest.Origin, SameKey: s.Service.SameKey(manifest), Warnings: s.Service.Check(ctx, manifest), Instance: cmp.Or(name, product.Name)})
}

func (s Handlers) restorePassphrase(c *gin.Context, typed string) (string, bool) {
	if typed != "" {
		return typed, true
	}
	passphrase, err := s.Service.Passphrase(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return "", false
	}
	return passphrase, true
}

// Restore backs up what is here now, then replaces all data with the backup, in the background.
func (s Handlers) Restore(c *gin.Context) {
	var input RestoreInput
	if !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	name, err := s.Shared().InstanceName(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if strings.TrimSpace(input.Confirm) != cmp.Or(name, product.Name) {
		base.Refuse(c, base.FieldError{Pointer: "#/confirm", Detail: "Type the name of this " + product.Name + " to confirm."})
		return
	}
	bucket, prefix, err := s.Service.Store(ctx, Database)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if !strings.HasPrefix(input.Key, prefix) {
		base.Refuse(c, base.FieldError{Pointer: "#/key", Detail: "Choose one of the listed backups."})
		return
	}
	passphrase, ok := s.restorePassphrase(c, input.Passphrase)
	if !ok {
		return
	}
	source := FromStore(bucket, input.Key)
	manifest, err := Read(ctx, source, passphrase)
	if err != nil {
		backupFailure(c, err)
		return
	}
	for _, w := range s.Service.Check(ctx, manifest) {
		if w.Blocks {
			base.SettingsRefusal(c, w.Text)
			return
		}
	}
	if !input.OtherKey && !s.Service.SameKey(manifest) {
		base.SettingsRefusal(c, ErrOtherKey.Error())
		return
	}
	// The history is part of what is replaced, so this is all it keeps of the restore.
	if !s.SettingsChange(c, "Restored a backup", func(context.Context, pgx.Tx) (string, error) { return input.Key, nil }) {
		return
	}
	if err := s.Service.Start(source, passphrase, Choices{input.TurnOff, input.OtherKey}, true); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(202)
}

// RestoreStatus says how the restore that runs, or ran last, goes. Anyone may ask: after a restore, nobody is signed in.
func (s Handlers) RestoreStatus(c *gin.Context) {
	c.JSON(200, Status())
}

type TestBackupStorageInput struct {
	Purpose string       `json:"purpose,omitempty" check:"required" enum:"database,files"`
	Storage StorageInput `json:"storage,omitzero"`
}

type BackUpNowInput struct {
	Kind string `json:"kind,omitempty" check:"required" enum:"database,files"`
}

type ShowBackupsAnswer struct {
	Restore  Progress    `json:"restore"`
	Runs     []BackupRun `json:"runs"`
	Settings Settings    `json:"settings"`
}

type CheckRestoreAnswer struct {
	CreatedAt time.Time `json:"createdAt"`
	Origin    string    `json:"origin"`
	SameKey   bool      `json:"sameKey" doc:"Whether this server has the KAM_SECRET_KEY that the backup's keys and tokens were saved with."`
	Summary   Summary   `json:"summary"`
	Warnings  []Warning `json:"warnings"`
	// kam is the name of this kam, which confirming a restore asks for.
	Instance string `json:"instance"`
}

type BackupRun struct {
	Kind        string             `json:"kind" enum:"database,files"`
	StartedAt   pgtype.Timestamptz `json:"startedAt"`
	FinishedAt  pgtype.Timestamptz `json:"finishedAt"`
	OkAt        pgtype.Timestamptz `json:"okAt"`
	Error       string             `json:"error"`
	Detail      string             `json:"detail"`
	RequestedAt pgtype.Timestamptz `json:"requestedAt"`
}

func (s Handlers) PausedSignIn(c *gin.Context) {
	rows, err := s.Queries.PausedSignIn(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	base.List(c, rows, "")
}

// ResumeSignIn turns on again what a restore turned off: one provider, or all passkeys, or all two-step sign-in.
func (s Handlers) ResumeSignIn(c *gin.Context) {
	var input ResumeSignInInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Turned on sign-in again", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		return input.Kind, s.Service.Resume(ctx, q, input.Kind, input.ID)
	}) {
		c.Status(204)
	}
}

type ResumeSignInInput struct {
	Kind string `json:"kind,omitempty" check:"required" enum:"provider,passkey,two_step"`
	ID   *int64 `json:"id,omitempty"`
}
