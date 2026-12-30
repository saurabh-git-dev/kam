// Package support has small helpers without any knowledge of kam features.
package support

import (
	"crypto/sha256"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type H = map[string]any

func Maybe(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: id != uuid.Nil} }

// Refusal is an error whose text says to the person why kam does not do what they asked, such as a role they may not
// give. It is answered as it is.
type Refusal string

func (e Refusal) Error() string { return string(e) }

func Digest(value string) []byte {
	hash := sha256.Sum256([]byte(value))
	return hash[:]
}
