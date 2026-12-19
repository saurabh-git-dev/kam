// Package items has the rules for work items.
package items

import (
	"context"
	"errors"
	"slices"
	"time"
	"unicode/utf8"

	"kam/internal/core/items/queries"
	"kam/internal/platform/support"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const CommentFileLimit = 20

func ValidPriority(value string) bool {
	return slices.Contains([]string{"none", "low", "medium", "high", "urgent"}, value)
}

// CommentFilesText stands in for a comment with only files, because notifications and Slack show the text.
func CommentFilesText(files int) string {
	if files == 0 {
		return ""
	}
	return "Attached " + support.Plural(files, "file") + "."
}

const ItemTextLimit = 10000

// ValidDay accepts a day such as 2026-12-31. Nothing given keeps the current value, and empty clears it.
func ValidDay(day *string) bool {
	if day == nil || *day == "" {
		return true
	}
	parsed, err := time.Parse(time.DateOnly, *day)
	return err == nil && parsed.Year() >= 2000 && parsed.Year() < 2200
}

// WrongDates reports that an item would be due before it starts.
func WrongDates(err error) bool {
	var dbErr *pgconn.PgError
	return errors.As(err, &dbErr) && dbErr.ConstraintName == "work_item_dates"
}

func ValidComment(body string) bool {
	return body != "" && utf8.RuneCountInString(body) <= ItemTextLimit
}

func ChangeCommentFiles(ctx context.Context, q *queries.Queries, id int64, add, remove []uuid.UUID) error {
	if len(remove) > 0 {
		if removed, err := q.DiscardCommentFiles(ctx, queries.DiscardCommentFilesParams{CommentID: id, Files: remove}); err != nil {
			return err
		} else if int(removed) != len(remove) {
			return pgx.ErrNoRows
		}
	}
	if len(add) == 0 {
		return nil
	}
	if linked, err := q.LinkCommentFiles(ctx, queries.LinkCommentFilesParams{CommentID: id, Files: add}); err != nil {
		return err
	} else if int(linked) != len(add) {
		return pgx.ErrNoRows
	}
	if total, err := q.CountCommentFiles(ctx, id); err != nil {
		return err
	} else if total > CommentFileLimit {
		return pgx.ErrNoRows
	}
	return nil
}
