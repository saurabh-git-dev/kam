package backups

import (
	"bufio"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/backups/queries"
	"kam/internal/database/migration"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Manifest is the first part of a backup. It says what is in it, so a restore can be checked before anything changes.
type Manifest struct {
	Format     int        `json:"format"`
	CreatedAt  time.Time  `json:"createdAt"`
	Origin     string     `json:"origin"`
	Migrations []string   `json:"migrations"`
	Tables     []Table    `json:"tables"`
	Sequences  []Sequence `json:"sequences"`
	Summary    Summary    `json:"summary"`
	SignIn     SignIn     `json:"signIn"`
	Files      FileStore  `json:"files"`
	// KeyFingerprint is of the KAM_SECRET_KEY that the secrets in it are sealed with. The key itself is never in it.
	KeyFingerprint string `json:"keyFingerprint"`
}

type Table struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Rows    int64    `json:"rows"`
}

type Sequence struct {
	Name   string `json:"name"`
	Last   int64  `json:"last"`
	Called bool   `json:"called"`
}

type Summary struct {
	Instance  string `json:"instance"`
	People    int64  `json:"people"`
	Projects  int64  `json:"projects"`
	Items     int64  `json:"items"`
	WikiPages int64  `json:"wikiPages"`
	Files     int64  `json:"files"`
}

// UnmarshalJSON also reads backups from when kam had workspaces, which named the workspace where the name of the kam is now.
func (s *Summary) UnmarshalJSON(data []byte) error {
	type plain Summary
	var read struct {
		plain
		Workspace string `json:"workspace"`
	}
	if err := json.Unmarshal(data, &read); err != nil {
		return err
	}
	*s = Summary(read.plain)
	if s.Instance == "" {
		s.Instance = read.Workspace
	}
	return nil
}

type SignIn struct {
	EmailSetUp      bool       `json:"emailSetUp"`
	TwoStepRequired bool       `json:"twoStepRequired"`
	RootTwoStep     bool       `json:"rootTwoStep"`
	StepEmail       bool       `json:"stepEmail"`
	TwoSteps        int64      `json:"twoSteps"`
	Passkeys        int64      `json:"passkeys"`
	RootEmailOnly   []string   `json:"rootEmailOnly"`
	Providers       []Provider `json:"providers"`
}

type Provider struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Issuer   string `json:"issuer"`
	Required bool   `json:"required"`
}

// Files says where the stored files were. They are not in the backup: the file backup holds them.
type FileStore struct {
	Storage string   `json:"storage"`
	Sample  []string `json:"sample"`
}

// formatWithKey is the format before KAM_SECRET_KEY. Its second part is the key itself, which is only compared.
const (
	formatVersion = 2
	formatWithKey = 1
)

const (
	partManifest = "manifest.json"
	partKey      = "integration.key" // Only in formatWithKey.
	partTable    = "table:"
)

// part writes one part: its name, then its content in pieces with their length, and an empty piece at the end.
type partWriter struct{ w *bufio.Writer }

func (p partWriter) begin(name string) error {
	if err := binary.Write(p.w, binary.BigEndian, uint16(len(name))); err != nil {
		return err
	}
	_, err := p.w.WriteString(name)
	return err
}

func (p partWriter) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	if err := binary.Write(p.w, binary.BigEndian, uint32(len(b))); err != nil {
		return 0, err
	}
	return p.w.Write(b)
}

func (p partWriter) end() error { return binary.Write(p.w, binary.BigEndian, uint32(0)) }

func (p partWriter) whole(name string, b []byte) error {
	if err := p.begin(name); err != nil {
		return err
	}
	if _, err := p.Write(b); err != nil {
		return err
	}
	return p.end()
}

// Dump writes the whole database, as one moment of it, into out. Extra fills in what the
// caller knows about this server.
func Dump(ctx context.Context, db *pgxpool.Pool, extra Manifest, out io.Writer) (Manifest, error) {
	tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Manifest{}, err
	}
	defer tx.Rollback(ctx)
	m := extra
	m.Format, m.CreatedAt = formatVersion, time.Now().UTC()
	if m.Migrations, err = migration.Applied(ctx, tx); err != nil {
		return m, err
	}
	if err := describe(ctx, tx, &m); err != nil {
		return m, err
	}
	zipped := gzip.NewWriter(out)
	buffered := bufio.NewWriterSize(zipped, 256<<10)
	parts := partWriter{buffered}
	manifest, err := json.Marshal(m)
	if err != nil {
		return m, err
	}
	if err := parts.whole(partManifest, manifest); err != nil {
		return m, err
	}
	for _, t := range m.Tables {
		if err := parts.begin(partTable + t.Name); err != nil {
			return m, err
		}
		sql := fmt.Sprintf("COPY %s (%s) TO STDOUT", pgx.Identifier{t.Name}.Sanitize(), columnList(t.Columns))
		if _, err := tx.Conn().PgConn().CopyTo(ctx, parts, sql); err != nil {
			return m, fmt.Errorf("copy %s: %w", t.Name, err)
		}
		if err := parts.end(); err != nil {
			return m, err
		}
	}
	if err := buffered.Flush(); err != nil {
		return m, err
	}
	return m, zipped.Close()
}

func columnList(columns []string) string {
	var list strings.Builder
	for i, c := range columns {
		if i > 0 {
			list.WriteString(",")
		}
		list.WriteString(pgx.Identifier{c}.Sanitize())
	}
	return list.String()
}

// tableColumns lists the tables that a backup holds, with the columns that can be written.
const tableColumns = `SELECT c.relname::text,array_agg(a.attname::text ORDER BY a.attnum)
 FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND a.attgenerated=''
 WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','p') AND NOT c.relispartition
  AND c.relname NOT IN ('schema_history','schema_detached')
 GROUP BY c.relname ORDER BY c.relname`

func describe(ctx context.Context, tx pgx.Tx, m *Manifest) error {
	rows, err := tx.Query(ctx, tableColumns)
	if err != nil {
		return err
	}
	tables, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Table, error) {
		var t Table
		return t, r.Scan(&t.Name, &t.Columns)
	})
	if err != nil {
		return err
	}
	for i := range tables {
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{tables[i].Name}.Sanitize()).Scan(&tables[i].Rows); err != nil {
			return err
		}
	}
	m.Tables = tables
	rows, err = tx.Query(ctx, `SELECT c.relname::text FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind='S'
 ORDER BY 1`)
	if err != nil {
		return err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	m.Sequences = nil
	for _, n := range names {
		s := Sequence{Name: n}
		if err := tx.QueryRow(ctx, "SELECT last_value,is_called FROM "+pgx.Identifier{n}.Sanitize()).Scan(&s.Last, &s.Called); err != nil {
			return err
		}
		m.Sequences = append(m.Sequences, s)
	}
	q := queries.New(tx)
	summary, err := q.BackupSummary(ctx)
	if err != nil {
		return err
	}
	m.Summary = Summary{Instance: cmp.Or(summary.InstanceName, product.Name), People: summary.People, Projects: summary.Projects, Items: summary.Items, WikiPages: summary.WikiPages, Files: summary.Files}
	signIn, err := q.BackupSignIn(ctx)
	if err != nil {
		return err
	}
	m.SignIn.TwoStepRequired, m.SignIn.RootTwoStep, m.SignIn.StepEmail = signIn.TwoStepRequired, signIn.RootTwoStep, signIn.StepEmail
	m.SignIn.TwoSteps, m.SignIn.Passkeys, m.SignIn.RootEmailOnly = signIn.TwoSteps, signIn.Passkeys, signIn.RootEmailOnly
	providers, err := q.BackupProviders(ctx)
	if err != nil {
		return err
	}
	m.SignIn.Providers = []Provider{}
	for _, p := range providers {
		m.SignIn.Providers = append(m.SignIn.Providers, Provider{Name: p.Name, Kind: p.Kind, Issuer: p.Issuer, Required: p.Required})
	}
	if m.Files.Sample, err = q.BackupFileSample(ctx); err != nil {
		return err
	}
	return nil
}

type reader struct {
	r      *bufio.Reader
	left   uint32
	done   bool
	inPart bool
}

func newReader(r io.Reader) (*reader, error) {
	zipped, err := gzip.NewReader(r)
	if err != nil {
		if _, kept := errors.AsType[support.Kept](err); kept {
			return nil, err
		}
		return nil, fmt.Errorf("the backup can't be read: %w", err)
	}
	return &reader{r: bufio.NewReaderSize(zipped, 256<<10)}, nil
}

func (p *reader) next() (string, error) {
	if p.inPart && !p.done {
		// The previous part was not read to its end.
		if _, err := io.Copy(io.Discard, p); err != nil {
			return "", err
		}
	}
	var size uint16
	if err := binary.Read(p.r, binary.BigEndian, &size); err != nil {
		return "", err
	}
	name := make([]byte, size)
	if _, err := io.ReadFull(p.r, name); err != nil {
		return "", err
	}
	p.done, p.left, p.inPart = false, 0, true
	return string(name), nil
}

func (p *reader) Read(b []byte) (int, error) {
	if p.done {
		return 0, io.EOF
	}
	if p.left == 0 {
		if err := binary.Read(p.r, binary.BigEndian, &p.left); err != nil {
			return 0, err
		}
		if p.left == 0 {
			p.done = true
			return 0, io.EOF
		}
	}
	if uint32(len(b)) > p.left {
		b = b[:p.left]
	}
	n, err := p.r.Read(b)
	p.left -= uint32(n)
	return n, err
}

func (p *reader) whole(want string, limit int64) ([]byte, error) {
	name, err := p.next()
	if err != nil {
		return nil, err
	}
	if name != want {
		return nil, fmt.Errorf("the backup is damaged: %s is missing", want)
	}
	b, err := io.ReadAll(io.LimitReader(p, limit))
	if err != nil {
		return nil, err
	}
	if !p.done {
		return nil, fmt.Errorf("the backup is damaged: %s is too large", want)
	}
	return b, nil
}

// readHead opens a backup and reads its manifest. The reader is then at the first table.
func readHead(in io.Reader, passphrase string) (*reader, Manifest, error) {
	var m Manifest
	plain, err := Open(in, passphrase)
	if err != nil {
		return nil, m, err
	}
	parts, err := newReader(plain)
	if err != nil {
		return nil, m, err
	}
	raw, err := parts.whole(partManifest, 16<<20)
	if err != nil {
		return nil, m, err
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, m, errors.New("the backup is damaged: its manifest can't be read")
	}
	if m.Format != formatVersion && m.Format != formatWithKey {
		return nil, m, errors.New("this backup has a format that this " + product.Name + " does not know. Update " + product.Name + " first")
	}
	if m.Format == formatWithKey {
		key, err := parts.whole(partKey, 64)
		if err != nil {
			return nil, m, err
		}
		m.KeyFingerprint = app.FingerprintOf(key)
	}
	if m.KeyFingerprint == "" {
		return nil, m, errors.New("the backup is damaged: it doesn't say which KAM_SECRET_KEY it belongs to")
	}
	return parts, m, nil
}

func Inspect(in io.Reader, passphrase string) (Manifest, error) {
	_, m, err := readHead(in, passphrase)
	return m, err
}
