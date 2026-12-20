package app

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"sync"
	"time"

	"kam/internal/core/accounts/keys"

	"github.com/jackc/pgx/v5"
)

// ErrInvalidKey is every API key that does not let anyone in: broken, unknown, wrong, expired, or of an account that
// is off. They all get the same answer.
var ErrInvalidKey = errors.New("invalid key")

// keyLife is how long a checked key counts without asking the database. A change to a key, an account or a role clears
// the copies at once through the database's notices, so this only matters when those are lost.
const keyLife = time.Minute

// KeyCache keeps the keys that were checked a moment ago, by key id.
type KeyCache struct {
	mu   sync.Mutex
	keys map[string]checkedKey
}

type checkedKey struct {
	hash      []byte
	expiresAt time.Time
	person    Person
	checked   time.Time
	used      time.Time
}

func NewKeyCache() *KeyCache {
	return &KeyCache{keys: map[string]checkedKey{}}
}

// Forget clears every copy, after a key, an account or a role changed.
func (k *KeyCache) Forget() {
	k.mu.Lock()
	defer k.mu.Unlock()
	clear(k.keys)
}

// KeyPerson is the machine account whose API key this is.
func (s *App) KeyPerson(ctx context.Context, key string) (Person, error) {
	id, hash, ok := keys.Parse(key)
	if !ok {
		return Person{}, ErrInvalidKey
	}
	now := time.Now()
	s.Keys.mu.Lock()
	found, cached := s.Keys.keys[id]
	s.Keys.mu.Unlock()
	if !cached || now.Sub(found.checked) > keyLife {
		row, err := s.Shared().KeyPerson(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return Person{}, ErrInvalidKey
		}
		if err != nil {
			return Person{}, err
		}
		found = checkedKey{hash: row.SecretHash, person: Person{ID: row.ID, Email: row.Email, Name: row.Name, Role: row.Role, Permissions: row.Permissions}, checked: now}
		if row.ExpiresAt.Valid {
			found.expiresAt = row.ExpiresAt.Time
		}
		if row.LastUsedAt.Valid {
			found.used = row.LastUsedAt.Time
		}
	}
	if subtle.ConstantTimeCompare(found.hash, hash) != 1 || !found.expiresAt.IsZero() && !now.Before(found.expiresAt) {
		return Person{}, ErrInvalidKey
	}
	if now.Sub(found.used) > keyLife {
		// At most once a minute, so a busy key does not write at every request.
		if err := s.Shared().KeyUsed(context.WithoutCancel(ctx), id); err != nil {
			log.Printf("The last use of a key could not be kept: %v", err)
		}
		found.used = now
	}
	s.Keys.mu.Lock()
	s.Keys.keys[id] = found
	s.Keys.mu.Unlock()
	return found.person, nil
}
