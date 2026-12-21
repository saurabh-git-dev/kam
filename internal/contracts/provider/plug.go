package provider

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Plug is what kam hands a provider. Register gets only Kind: a process registers its providers once, and the tests
// run more than one kam in it. What a provider adds to one kam, such as its addresses, its jobs or the place of a
// code host, gets the Plug of that kam, with everything below.
type Plug struct {
	Kind string
	// DB is the database of this kam, for the provider's own store: queries on its own tables, generated beside it.
	DB      DB
	Secrets Secrets
	// SealScope is in the scope of every secret that kam seals. It never changes, or sealed secrets stop opening.
	SealScope string
	// Origin is the address of this kam, such as https://kam.example.com.
	Origin string
	// Relay is the address that forwards webhooks to an kam in development, or "".
	Relay string
	// Note keeps the last error of the provider for its settings page. Doing says what kam tried.
	Note func(ctx context.Context, doing string, err error)
	// Announce tells open boards that a project changed.
	Announce func(ctx context.Context, project string)
	// Core is what the provider's extension point hands it from the core of kam, such as codehost.Core. A provider
	// takes it out with CoreOf, as the type that its point declares.
	Core any
	// Worked tells how a round of background work went, for Settings → Background work: under the kind of work it
	// is, what kam was doing, and an error, or nil when it went well. Only the Plug of the provider's jobs has it.
	Worked func(ctx context.Context, work, doing string, err error)
}

// CoreOf is the core that the point of a Plug hands its providers, as the type that the point declares, such as
// chat.Core. A Plug without one, as the conformance test hands, gives C's zero value. One of another type is a mistake
// in kam, and stops at once rather than as a nil call later.
func CoreOf[C any](p *Plug) C {
	var core C
	if p.Core == nil {
		return core
	}
	core, ok := p.Core.(C)
	if !ok {
		panic(fmt.Sprintf("the Plug of %s hands %T, not %v", p.Kind, p.Core, reflect.TypeFor[C]()))
	}
	return core
}

type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Secrets seals and opens secrets with the key of this kam. A secret opens only with the scope it was sealed with.
type Secrets interface {
	Seal(plain, scope []byte) []byte
	Open(sealed, scope []byte) ([]byte, error)
}

// Sealer is a provider that keeps sealed secrets in its own tables.
type Sealer interface {
	Sealed(ctx context.Context, p *Plug) ([]Sealed, error)
}

// Sealed is one saved secret as it is in the database. What names it for people, such as "The API key of Claude".
type Sealed struct {
	What         string
	Value, Scope []byte
}

// Job is background work of a provider, on the one schedule: what it is called, how long after the start it first
// runs, and how long it waits after each round.
type Job struct {
	Name         string
	First, Every time.Duration
	Round        func(ctx context.Context)
}

type Scheduled interface {
	Jobs(p *Plug) []Job
}
