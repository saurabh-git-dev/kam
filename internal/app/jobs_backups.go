package app

import (
	"context"
	"errors"
	"fmt"
	"log"

	"kam/internal/core/backups"
	"kam/internal/platform/product"
)

// backUpRound makes the database and file backups when they are due or asked for. Each run is claimed in the
// database, so with several kam processes only one makes it. A backup that has not gone well for a day past its
// schedule, for example because kam was off, counts as failed.
func (s Jobs) backUpRound(ctx context.Context) {
	for _, kind := range []string{backups.Database, backups.Files} {
		claimed, err := backups.ClaimBackupRun(ctx, s.DB, kind)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("A backup could not be started: %v", err)
			}
			return
		}
		if claimed == 0 {
			continue
		}
		detail, err := s.backUp(ctx, kind)
		if ctx.Err() != nil {
			return
		}
		failure := ""
		if err != nil {
			log.Printf("The %s backup failed: %v", kind, err)
			failure = err.Error()
			s.Backups.Failed(ctx, kind, err)
		} else {
			s.Backups.Recovered(ctx, kind)
		}
		if err := backups.FinishBackupRun(ctx, s.DB, backups.FinishBackupRunParams{Kind: kind, Error: failure, Detail: detail}); err != nil {
			log.Printf("How a backup went could not be saved: %v", err)
		}
		s.saveRun(ctx, workBackups, failed(map[string]string{backups.Database: "Backing up the database", backups.Files: "Backing up the files"}[kind], err))
	}
	overdue, err := backups.OverdueBackups(ctx, s.DB)
	if err != nil {
		return
	}
	for _, o := range overdue {
		since := "It has not gone well yet."
		if o.OkAt.Valid {
			since = "The last one that went well was on " + o.OkAt.Time.UTC().Format("2 January 2006 at 15:04 UTC") + "."
		}
		err := errors.New("no backup was made on schedule. " + product.Name + " may have been off, or every run failed. " + since)
		s.Backups.Failed(ctx, o.Kind, err)
		s.saveRun(ctx, workBackups, failed("Checking that backups run on schedule", err))
	}
}

func (s Jobs) backUp(ctx context.Context, kind string) (string, error) {
	if kind == backups.Files {
		return s.Backups.SyncFiles(ctx)
	}
	made, err := s.Backups.BackUp(ctx)
	if err != nil {
		return "", err
	}
	if made.Size < 1e6 {
		return fmt.Sprintf("%d KB", max(1, made.Size/1000)), nil
	}
	return fmt.Sprintf("%.1f MB", float64(made.Size)/1e6), nil
}
