// Package backups copies the database and the stored files to S3 on a schedule, and brings a backup back. Its routes
// are in routes.go, their handlers in handlers_backups.go, its rules in service*.go and its SQL in backups.sql.
package backups

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/backups/queries"
	"kam/internal/platform/config"
	"kam/internal/platform/objectstore"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service { return Service{App: a, Queries: queries.New(a.DB)} }

const (
	Database = "database"
	Files    = "files"
)

// The two kinds of backup, as notices and Background work name them.
const (
	WorkName      = "backups"
	noticeOf      = "backup-"
	settingsPage  = "/settings/backups"
	minPassphrase = 12
)

// StorageInput is S3 storage as typed in the settings. An empty secret key keeps the one that is saved.
type StorageInput struct {
	Endpoint   string `json:"endpoint" check:"max=4000"`
	Bucket     string `json:"bucket" check:"max=4000"`
	Region     string `json:"region" check:"max=4000"`
	Prefix     string `json:"prefix" check:"max=4000" doc:"Up to 200 characters once slashes and spaces are trimmed."`
	Addressing string `json:"addressing" check:"max=4000" doc:"path or virtual; path when empty."`
	AccessKey  string `json:"accessKey" check:"max=4000"`
	SecretKey  string `json:"secretKey" check:"max=4000"`
}

// StorageView is the storage without its secret.
type StorageView struct {
	Endpoint   string `json:"endpoint"`
	Bucket     string `json:"bucket"`
	Region     string `json:"region"`
	Prefix     string `json:"prefix"`
	Addressing string `json:"addressing"`
	AccessKey  string `json:"accessKey"`
	HasSecret  bool   `json:"hasSecret"`
}

type Settings struct {
	DatabaseOn         bool         `json:"databaseOn"`
	DatabaseEveryHours int32        `json:"databaseEveryHours"`
	KeepBy             string       `json:"keepBy" enum:"days,count"`
	KeepDays           int32        `json:"keepDays"`
	KeepCount          int32        `json:"keepCount"`
	FilesOn            bool         `json:"filesOn"`
	FilesEveryHours    int32        `json:"filesEveryHours"`
	FilesSameStorage   bool         `json:"filesSameStorage"`
	HasPassphrase      bool         `json:"hasPassphrase"`
	Database           *StorageView `json:"database"`
	Files              *StorageView `json:"files"`
	// FileStorage is where this server keeps its files, or empty when it keeps none.
	FileStorage string `json:"fileStorage"`
}

// SettingsInput is Settings as saved. An empty passphrase keeps the one that is saved.
type SettingsInput struct {
	DatabaseOn         bool          `json:"databaseOn"`
	DatabaseEveryHours int32         `json:"databaseEveryHours" check:"min=1,max=168"`
	KeepBy             string        `json:"keepBy" check:"required" enum:"days,count"`
	KeepDays           int32         `json:"keepDays" check:"min=1,max=3650"`
	KeepCount          int32         `json:"keepCount" check:"min=1,max=1000"`
	FilesOn            bool          `json:"filesOn"`
	FilesEveryHours    int32         `json:"filesEveryHours" check:"min=1,max=168"`
	FilesSameStorage   bool          `json:"filesSameStorage"`
	Passphrase         string        `json:"passphrase" check:"max=4000" doc:"At least 12 characters; empty keeps the saved one."`
	Database           *StorageInput `json:"database"`
	Files              *StorageInput `json:"files"`
}

func storageScope(purpose string) []byte { return []byte("backup-storage:" + purpose) }

var passphraseScope = []byte("backup-passphrase")

var prefixPattern = regexp.MustCompile(`^[A-Za-z0-9._/-]*$`)

// CleanPrefix makes "a/b" of "/a/b/", so keys are prefix + name.
func CleanPrefix(prefix string) (string, error) {
	prefix = strings.Trim(strings.TrimSpace(prefix), "/")
	if !prefixPattern.MatchString(prefix) || strings.Contains(prefix, "//") || strings.Contains(prefix, "..") || len(prefix) > 200 {
		return "", support.Kept("The folder may have letters, digits, dots, dashes, underscores and slashes only.")
	}
	if prefix != "" {
		prefix += "/"
	}
	return prefix, nil
}

func view(row queries.BackupStorage) *StorageView {
	return &StorageView{Endpoint: row.Endpoint, Bucket: row.Bucket, Region: row.Region, Prefix: row.Prefix, Addressing: row.Addressing, AccessKey: row.AccessKey, HasSecret: len(row.SealedSecret) > 0}
}

func (s Service) storages(ctx context.Context) (map[string]queries.BackupStorage, error) {
	rows, err := s.Queries.BackupStorages(ctx)
	if err != nil {
		return nil, err
	}
	found := map[string]queries.BackupStorage{}
	for _, r := range rows {
		found[r.Purpose] = r
	}
	return found, nil
}

// Settings returns the settings without any secret.
func (s Service) Settings(ctx context.Context) (Settings, error) {
	row, err := s.Queries.BackupSettings(ctx)
	if err != nil {
		return Settings{}, err
	}
	saved, err := s.storages(ctx)
	if err != nil {
		return Settings{}, err
	}
	out := Settings{DatabaseOn: row.DatabaseOn, DatabaseEveryHours: row.DatabaseEveryHours, KeepBy: row.KeepBy, KeepDays: row.KeepDays,
		KeepCount: row.KeepCount, FilesOn: row.FilesOn, FilesEveryHours: row.FilesEveryHours, FilesSameStorage: row.FilesSameStorage,
		HasPassphrase: len(row.SealedPassphrase) > 0}
	if r, ok := saved[Database]; ok {
		out.Database = view(r)
	}
	if r, ok := saved[Files]; ok {
		out.Files = view(r)
	}
	if s.Attachments != nil {
		out.FileStorage = s.Attachments.Where()
	}
	return out, nil
}

// open makes the S3 client of typed storage. An empty secret key takes the saved one of that purpose.
func (s Service) open(ctx context.Context, purpose string, in StorageInput) (*objectstore.S3, string, error) {
	prefix, err := CleanPrefix(in.Prefix)
	if err != nil {
		return nil, "", err
	}
	secret := in.SecretKey
	if secret == "" {
		saved, err := s.storages(ctx)
		if err != nil {
			return nil, "", err
		}
		if r, ok := saved[purpose]; ok && len(r.SealedSecret) > 0 {
			plain, err := s.IntegrationCipher.Open(nil, nil, r.SealedSecret, storageScope(purpose))
			if err != nil {
				return nil, "", errors.New("the saved secret key can't be opened with this server's key. Type it again")
			}
			secret = string(plain)
		}
	}
	bucket, err := objectstore.Open(config.Storage{Endpoint: strings.TrimSpace(in.Endpoint), Bucket: strings.TrimSpace(in.Bucket),
		Region: strings.TrimSpace(in.Region), Addressing: in.Addressing, AccessKey: strings.TrimSpace(in.AccessKey), SecretKey: secret})
	if err != nil {
		return nil, "", support.Kept(err.Error())
	}
	return bucket, prefix, nil
}

func input(r queries.BackupStorage) StorageInput {
	return StorageInput{Endpoint: r.Endpoint, Bucket: r.Bucket, Region: r.Region, Prefix: r.Prefix, Addressing: r.Addressing, AccessKey: r.AccessKey}
}

// Store returns where backups of a kind go: the client and the folder in its bucket.
func (s Service) Store(ctx context.Context, kind string) (*objectstore.S3, string, error) {
	settings, err := s.Queries.BackupSettings(ctx)
	if err != nil {
		return nil, "", err
	}
	saved, err := s.storages(ctx)
	if err != nil {
		return nil, "", err
	}
	if kind == Files && settings.FilesSameStorage {
		r, ok := saved[Database]
		if !ok {
			return nil, "", support.Kept("Set the S3 storage for backups first.")
		}
		bucket, prefix, err := s.open(ctx, Database, input(r))
		return bucket, prefix + "files/", err
	}
	r, ok := saved[kind]
	if !ok {
		return nil, "", support.Kept("Set the S3 storage for backups first.")
	}
	return s.open(ctx, kind, input(r))
}

// Save checks and keeps the settings. Secrets are sealed with the key of this server.
func (s Service) Save(ctx context.Context, q *queries.Queries, in SettingsInput) error {
	if in.KeepBy != "days" && in.KeepBy != "count" {
		return support.Kept("Keep backups by days or by count.")
	}
	if in.DatabaseEveryHours < 1 || in.DatabaseEveryHours > 168 || in.FilesEveryHours < 1 || in.FilesEveryHours > 168 {
		return support.Kept("Back up every 1 to 168 hours.")
	}
	if in.KeepDays < 1 || in.KeepDays > 3650 || in.KeepCount < 1 || in.KeepCount > 1000 {
		return support.Kept("Keep backups for 1 to 3650 days, or keep 1 to 1000 of them.")
	}
	current, err := q.BackupSettings(ctx)
	if err != nil {
		return err
	}
	var sealedPassphrase []byte
	if in.Passphrase != "" {
		if len([]rune(in.Passphrase)) < minPassphrase {
			return support.Kept(fmt.Sprintf("Use a passphrase of at least %d characters.", minPassphrase))
		}
		sealedPassphrase = s.IntegrationCipher.Seal(nil, nil, []byte(in.Passphrase), passphraseScope)
	}
	if in.DatabaseOn && in.Passphrase == "" && len(current.SealedPassphrase) == 0 {
		return support.Kept("Choose a passphrase. Database backups are encrypted with it.")
	}
	keep := func(purpose string, typed *StorageInput) error {
		if typed == nil || strings.TrimSpace(typed.Endpoint) == "" && strings.TrimSpace(typed.Bucket) == "" {
			return q.RemoveBackupStorage(ctx, purpose)
		}
		if _, _, err := s.open(ctx, purpose, *typed); err != nil {
			return err
		}
		prefix, _ := CleanPrefix(typed.Prefix)
		addressing := typed.Addressing
		if addressing == "" {
			addressing = "path"
		}
		var sealed []byte
		if typed.SecretKey != "" {
			sealed = s.IntegrationCipher.Seal(nil, nil, []byte(typed.SecretKey), storageScope(purpose))
		}
		return q.SaveBackupStorage(ctx, queries.SaveBackupStorageParams{Purpose: purpose, Endpoint: strings.TrimSpace(typed.Endpoint),
			Bucket: strings.TrimSpace(typed.Bucket), Region: strings.TrimSpace(typed.Region), Prefix: prefix, Addressing: addressing,
			AccessKey: strings.TrimSpace(typed.AccessKey), SealedSecret: sealed})
	}
	if err := keep(Database, in.Database); err != nil {
		return err
	}
	files := in.Files
	if in.FilesSameStorage {
		files = nil
	}
	if err := keep(Files, files); err != nil {
		return err
	}
	stored, err := q.BackupStorages(ctx)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, r := range stored {
		have[r.Purpose] = true
	}
	if in.DatabaseOn && !have[Database] {
		return support.Kept("Fill in the S3 storage for database backups.")
	}
	if in.FilesOn {
		if s.Attachments == nil {
			return support.Kept("This server keeps no files, so there is nothing to back up. Files need KAM_S3_ENDPOINT and the other KAM_S3_ settings.")
		}
		if in.FilesSameStorage && !have[Database] || !in.FilesSameStorage && !have[Files] {
			return support.Kept("Fill in the S3 storage for file backups.")
		}
	}
	return q.SaveBackupSettings(ctx, queries.SaveBackupSettingsParams{DatabaseOn: in.DatabaseOn, DatabaseEveryHours: in.DatabaseEveryHours,
		KeepBy: in.KeepBy, KeepDays: in.KeepDays, KeepCount: in.KeepCount, FilesOn: in.FilesOn, FilesEveryHours: in.FilesEveryHours,
		FilesSameStorage: in.FilesSameStorage, SealedPassphrase: sealedPassphrase})
}

// Test writes, reads, lists and removes a small file in the storage, and says which step failed.
func (s Service) Test(ctx context.Context, purpose string, in StorageInput) error {
	bucket, prefix, err := s.open(ctx, purpose, in)
	if err != nil {
		return err
	}
	return TestStore(ctx, bucket, prefix)
}

// TestStore checks that kam may write, read, list and remove files in the storage.
func TestStore(ctx context.Context, bucket *objectstore.S3, prefix string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	key := prefix + product.Name + "-test-" + support.Token()[:12]
	body := []byte(product.Name + " checks that it can write here. This file is removed right away.")
	hash := sha256.Sum256(body)
	resp, err := bucket.Put(ctx, key, strings.NewReader(string(body)), int64(len(body)), hex.EncodeToString(hash[:]))
	if err != nil {
		return support.Kept(product.Name + " could not write a file there: " + app.ErrorText(err))
	}
	resp.Body.Close()
	resp, err = bucket.Get(ctx, key)
	if err != nil {
		return support.Kept(product.Name + " wrote a file but could not read it back: " + app.ErrorText(err))
	}
	resp.Body.Close()
	if _, err := bucket.List(ctx, prefix+product.Name+"-test-"); err != nil {
		return support.Kept(product.Name + " could not list the files there: " + app.ErrorText(err))
	}
	resp, err = bucket.Delete(ctx, key)
	if err != nil {
		return support.Kept(product.Name + " could not remove its test file: " + app.ErrorText(err))
	}
	resp.Body.Close()
	return nil
}

// Backup is one database backup in the storage.
type Backup struct {
	Key  string    `json:"key"`
	Name string    `json:"name"`
	Size int64     `json:"size"`
	At   time.Time `json:"at"`
}

const backupSuffix = "." + product.Name + "-backup"

var backupName = regexp.MustCompile(`^` + product.Name + `-(\d{8}-\d{6})` + regexp.QuoteMeta(backupSuffix) + `$`)

// ListIn lists the database backups in a storage, newest first.
func ListIn(ctx context.Context, bucket *objectstore.S3, prefix string) ([]Backup, error) {
	objects, err := bucket.List(ctx, prefix+product.Name+"-")
	if err != nil {
		return nil, err
	}
	found := []Backup{}
	for _, o := range objects {
		name := strings.TrimPrefix(o.Key, prefix)
		m := backupName.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		at, err := time.Parse("20060102-150405", m[1])
		if err != nil {
			continue
		}
		found = append(found, Backup{Key: o.Key, Name: name, Size: o.Size, At: at})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].At.After(found[j].At) })
	return found, nil
}

// List lists the database backups in the saved storage, newest first.
func (s Service) List(ctx context.Context) ([]Backup, error) {
	bucket, prefix, err := s.Store(ctx, Database)
	if err != nil {
		return nil, err
	}
	return ListIn(ctx, bucket, prefix)
}

// Passphrase is the saved passphrase of backups.
func (s Service) Passphrase(ctx context.Context) (string, error) {
	row, err := s.Queries.BackupSettings(ctx)
	if err != nil {
		return "", err
	}
	if len(row.SealedPassphrase) == 0 {
		return "", support.Kept("Choose a passphrase for backups first.")
	}
	plain, err := s.IntegrationCipher.Open(nil, nil, row.SealedPassphrase, passphraseScope)
	if err != nil {
		return "", errors.New("the backup passphrase can't be opened with this server's key. Type it again under Settings → Backups")
	}
	return string(plain), nil
}

type keyHolder interface{ Key() []byte }

// BackUp writes a database backup to the storage and removes those that are no longer kept.
func (s Service) BackUp(ctx context.Context) (Backup, error) {
	bucket, prefix, err := s.Store(ctx, Database)
	if err != nil {
		return Backup{}, err
	}
	passphrase, err := s.Passphrase(ctx)
	if err != nil {
		return Backup{}, err
	}
	keys, ok := s.IntegrationCipher.(keyHolder)
	if !ok {
		return Backup{}, errors.New("this server's key can't be read for a backup")
	}
	file, err := os.CreateTemp("", product.Name+"-backup-*")
	if err != nil {
		return Backup{}, err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	hash := sha256.New()
	sealed, err := Seal(io.MultiWriter(file, hash), passphrase)
	if err != nil {
		return Backup{}, err
	}
	extra := Manifest{Origin: s.Origin}
	extra.SignIn.EmailSetUp = s.Email != nil
	if s.Attachments != nil {
		extra.Files.Storage = s.Attachments.Where()
	}
	if _, err := Dump(ctx, s.DB, keys.Key(), extra, sealed); err != nil {
		return Backup{}, err
	}
	if err := sealed.Close(); err != nil {
		return Backup{}, err
	}
	size, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return Backup{}, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return Backup{}, err
	}
	at := time.Now().UTC()
	name := product.Name + "-" + at.Format("20060102-150405") + backupSuffix
	resp, err := bucket.Put(ctx, prefix+name, file, size, hex.EncodeToString(hash.Sum(nil)))
	if err != nil {
		return Backup{}, fmt.Errorf("upload the backup: %w", err)
	}
	resp.Body.Close()
	made := Backup{Key: prefix + name, Name: name, Size: size, At: at.Truncate(time.Second)}
	return made, s.prune(ctx, bucket, prefix, made)
}

// prune removes the backups that are no longer kept. The newest always stays.
func (s Service) prune(ctx context.Context, bucket *objectstore.S3, prefix string, newest Backup) error {
	settings, err := s.Queries.BackupSettings(ctx)
	if err != nil {
		return err
	}
	all, err := ListIn(ctx, bucket, prefix)
	if err != nil {
		return err
	}
	var errs []error
	for _, b := range Expired(all, settings.KeepBy, int(settings.KeepDays), int(settings.KeepCount), time.Now()) {
		if b.Key == newest.Key {
			continue
		}
		resp, err := bucket.Delete(ctx, b.Key)
		if err != nil {
			errs = append(errs, fmt.Errorf("remove the old backup %s: %w", b.Name, err))
			continue
		}
		resp.Body.Close()
	}
	return errors.Join(errs...)
}

// Expired returns the backups, newest first, that are no longer kept: older than the days, or after the count.
// The newest is never one of them.
func Expired(all []Backup, keepBy string, days, count int, now time.Time) []Backup {
	var gone []Backup
	for i, b := range all {
		if i == 0 {
			continue
		}
		if keepBy == "count" && i >= count || keepBy != "count" && b.At.Before(now.AddDate(0, 0, -days)) {
			gone = append(gone, b)
		}
	}
	return gone
}

// SyncFiles copies new files from the file storage of this server to the file backup. Files that left the file
// storage stay in the backup for the days that database backups are kept.
func (s Service) SyncFiles(ctx context.Context) (string, error) {
	if s.Attachments == nil {
		return "", support.Kept("This server keeps no files.")
	}
	bucket, prefix, err := s.Store(ctx, Files)
	if err != nil {
		return "", err
	}
	source, err := s.Attachments.List(ctx, "")
	if err != nil {
		return "", fmt.Errorf("list the file storage: %w", err)
	}
	copies, err := bucket.List(ctx, prefix)
	if err != nil {
		return "", fmt.Errorf("list the file backup: %w", err)
	}
	have := map[string]int64{}
	for _, o := range copies {
		have[strings.TrimPrefix(o.Key, prefix)] = o.Size
	}
	present := map[string]bool{}
	copied := 0
	var errs []error
	for _, o := range source {
		present[o.Key] = true
		if size, ok := have[o.Key]; ok && size == o.Size {
			continue
		}
		if err := copyFile(ctx, s.Attachments, bucket, o.Key, prefix+o.Key); err != nil {
			errs = append(errs, fmt.Errorf("copy %s: %w", o.Key, err))
			if len(errs) >= 5 {
				break
			}
			continue
		}
		copied++
	}
	var gone, back []string
	for key := range have {
		if present[key] {
			back = append(back, key)
		} else {
			gone = append(gone, key)
		}
	}
	if len(errs) == 0 {
		if err := s.Queries.NoteFilesGone(ctx, gone); err != nil {
			return "", err
		}
	}
	if err := s.Queries.ForgetFilesGone(ctx, back); err != nil {
		return "", err
	}
	settings, err := s.Queries.BackupSettings(ctx)
	if err != nil {
		return "", err
	}
	days := settings.KeepDays
	if settings.KeepBy == "count" {
		// A count of backups made every so many hours.
		days = max(1, (settings.KeepCount*settings.DatabaseEveryHours+23)/24)
	}
	expired, err := s.Queries.FilesGoneBefore(ctx, days)
	if err != nil {
		return "", err
	}
	removed := []string{}
	for _, key := range expired {
		resp, err := bucket.Delete(ctx, prefix+key)
		if err != nil && !errors.Is(err, objectstore.ErrMissing) {
			errs = append(errs, fmt.Errorf("remove %s: %w", key, err))
			continue
		}
		if resp != nil {
			resp.Body.Close()
		}
		removed = append(removed, key)
	}
	if err := s.Queries.ForgetFilesGone(ctx, removed); err != nil {
		return "", err
	}
	detail := count(len(source), "file", "files") + ", " + fmt.Sprint(copied) + " new"
	if len(removed) > 0 {
		detail += fmt.Sprintf(", %d gone for %d days removed", len(removed), days)
	}
	return detail, errors.Join(errs...)
}

func copyFile(ctx context.Context, from, to *objectstore.S3, key, target string) error {
	resp, err := from.Get(ctx, key)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	file, err := os.CreateTemp("", product.Name+"-file-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), resp.Body)
	if err != nil {
		return err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	put, err := to.Put(ctx, target, file, size, hex.EncodeToString(hash.Sum(nil)))
	if err != nil {
		return err
	}
	return put.Body.Close()
}

// Failed tells Root that a backup failed: a notice in the inbox, and an email once a day when email is set up.
func (s Service) Failed(ctx context.Context, kind string, err error) {
	what := map[string]string{Database: "Database backup", Files: "File backup"}[kind]
	title := what + " failed"
	body := app.ErrorText(err)
	if putErr := s.Queries.PutAdminNotice(ctx, queries.PutAdminNoticeParams{Kind: noticeOf + kind, Title: title, Body: body, Link: settingsPage}); putErr != nil {
		s.NoteError(ctx, WorkName, "Telling Root that a backup failed", putErr)
	}
	if s.Email == nil {
		return
	}
	first, err2 := s.Queries.TakeBackupNotice(ctx, kind)
	if err2 != nil || first == 0 {
		return
	}
	roots, err2 := s.Queries.RootEmails(ctx)
	if err2 != nil {
		return
	}
	for _, to := range roots {
		_ = s.SendEmail(ctx, emailMessage(to, title, body, s.Origin+settingsPage))
	}
}

// Recovered removes the notice once the backup works again.
func (s Service) Recovered(ctx context.Context, kind string) {
	_ = s.Queries.SettleAdminNotice(ctx, noticeOf+kind)
}

// Resume turns on again what a restore turned off: one provider, or every provider, passkey or two-step setup.
func (s Service) Resume(ctx context.Context, q *queries.Queries, kind string, id *int64) error {
	kinds := []string{kind}
	if kind == "two_step" {
		kinds = append(kinds, "rules")
	}
	for _, k := range kinds {
		rows, err := q.TakePausedSignIn(ctx, queries.TakePausedSignInParams{Kind: k, ID: id})
		if err != nil {
			return err
		}
		for _, r := range rows {
			switch r.Kind {
			case "provider":
				if r.ProviderID.Valid {
					err = q.ResumeProvider(ctx, r.ProviderID.Bytes)
				}
			case "passkey":
				err = q.ResumePasskey(ctx, r.Data)
			case "two_step":
				err = q.ResumeTwoStep(ctx, r.Data)
			case "rules":
				err = q.ResumeRules(ctx, r.Data)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprint(n) + " " + many
}
