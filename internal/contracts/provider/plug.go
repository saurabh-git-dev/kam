package provider

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"kam/internal/contracts/host"

	"github.com/google/uuid"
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
	// Env reads a setting of this provider from the environment, such as KAM_DEV_GITHUB_RELAY_URL: only the names
	// of its own kind, after KAM_ or KAM_DEV_. Any other name, or a Plug without it, gives "".
	Env func(name string) string
	// SaveError keeps the last error of the provider for its settings page. Doing says what kam tried.
	SaveError func(ctx context.Context, doing string, err error)
	// Announce tells open boards that a project changed.
	Announce func(ctx context.Context, project string)
	// Cores are what the provider's extension points hand it from the core of kam, one for each of its points that
	// has one, such as codehost.Core and pilot.Core. A provider takes each out with CoreOf, as the type its point
	// declares.
	Cores []any
	// Host are the services core offers every provider, whatever its points, such as Host.Items. The conformance test
	// hands none.
	Host host.Services
	// Worked tells how a round of background work went, for Settings → Background work: under the kind of work it
	// is, what kam was doing, and an error, or nil when it went well. Only the Plug of the provider's jobs has it.
	Worked func(ctx context.Context, work, doing string, err error)
}

// Setting is Env(name), or "" when the Plug has no Env, as in the conformance test.
func (p *Plug) Setting(name string) string {
	if p.Env == nil {
		return ""
	}
	return p.Env(name)
}

// CoreOf is the core of the point that declares the type C, such as pilot.Core, among those the Plug hands. A Plug
// without any, as the conformance test hands, gives C's zero value. A Plug with cores but none of C is a mistake in kam,
// a provider asking for a point it did not name, and stops at once rather than as a nil call later.
func CoreOf[C any](p *Plug) C {
	var core C
	for _, one := range p.Cores {
		if found, ok := one.(C); ok {
			return found
		}
	}
	if len(p.Cores) > 0 {
		panic(fmt.Sprintf("the Plug of %s hands no %v", p.Kind, reflect.TypeFor[C]()))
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

// Connector is a provider of a service that is connected to this kam once it is set up, for the first steps of setup.
type Connector interface {
	Connected(ctx context.Context, p *Plug) (bool, error)
}

// PersonRemover is a provider that keeps something of people. RemovePerson removes in tx what it keeps of a person whose account
// is deleted, such as their account there; core removes the rest of them in the same transaction.
type PersonRemover interface {
	RemovePerson(ctx context.Context, p *Plug, tx pgx.Tx, person uuid.UUID) error
}

// Sealer is a provider that keeps sealed secrets in its own tables.
type Sealer interface {
	Sealed(ctx context.Context, p *Plug) ([]Sealed, error)
}

// Sealed is one saved secret as it is in the database. What names it for people, such as "The API key of an AI account".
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
