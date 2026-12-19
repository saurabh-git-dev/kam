// Package support has small helpers without any knowledge of kam features.
package support

import (
	"crypto/sha256"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// H is a JSON object. Messages for Slack are built from it.
type H = map[string]any

func Maybe(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: id != uuid.Nil} }

// Kept is a change that kam refuses, with the reason to show.
type Kept string

func (e Kept) Error() string { return string(e) }

func Digest(value string) []byte {
	hash := sha256.Sum256([]byte(value))
	return hash[:]
}
