package backups

import (
	"archive/zip"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"kam/internal/core/backups/queries"
	"kam/internal/database/migration"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Manifest is the first part of a backup. It says what is in it, so a restore can be checked before anything changes.
type Manifest struct {
	Format int `json:"format"`
	// Version is the kam that made it. The migrations decide whether it can be restored, not this.
	Version    string     `json:"version,omitempty"`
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
	EmailSetUp bool `json:"emailSetUp"`
	// EmailSaved is email set up in the saved settings, which come back with the restore. Before, it was set up in
	// the server's environment, which a backup does not carry.
	EmailSaved      bool       `json:"emailSaved"`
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

// Dump writes the whole database, as one moment of it, into out. Extra fills in what the
// caller knows about this server.
func Dump(ctx context.Context, db *pgxpool.Pool, extra Manifest, out io.Writer) (Manifest, error) {
	tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Manifest{}, err
	}
	defer tx.Rollback(ctx)
	m := extra
	m.Format, m.Version, m.CreatedAt = formatVersion, product.Version, time.Now().UTC()
	if m.Migrations, err = migration.Applied(ctx, tx); err != nil {
		return m, err
	}
	if err := describe(ctx, tx, &m); err != nil {
		return m, err
	}
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return m, err
	}
	file := zip.NewWriter(out)
	add := func(name, start string) (io.Writer, error) {
		w, err := file.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: m.CreatedAt})
		if err == nil {
			_, err = io.WriteString(w, start)
		}
		return w, err
	}
	if _, err := add(partManifest, string(manifest)+"\n"); err != nil {
		return m, err
	}
	for _, t := range m.Tables {
		rows, err := add(tableFile(t.Name), byteOrderMark)
		if err != nil {
			return m, err
		}
		sql := fmt.Sprintf("COPY %s (%s) TO STDOUT WITH (%s)", pgx.Identifier{t.Name}.Sanitize(), columnList(t.Columns), csvWithHeader)
		if _, err := tx.Conn().PgConn().CopyTo(ctx, rows, sql); err != nil {
			return m, fmt.Errorf("copy %s: %w", t.Name, err)
		}
	}
	return m, file.Close()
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
