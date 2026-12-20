// Command collect combines every migration of kam into internal/database/migrations: core's, from
// internal/core/migrations, and each integration's, from internal/integrations/<kind>/migrations. It checks them
// first (package rules). It also writes what sqlc reads: the ways up in internal/database/schema and internal/database/sqlc.yaml.
// Run it with go generate ./internal/database/migrations; what it writes is gitignored.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"kam/internal/database/migration/rules"
)

// File is one migration as the manifest lists it.
type File struct {
	Name     string `json:"name"`
	Checksum string `json:"checksum"`
	// Needs is the migration of core an integration's runs after, as core/NNNN_<words>.
	Needs string `json:"needs,omitempty"`
}

// Owner is core or one provider, with its migrations in order.
type Owner struct {
	Owner   string `json:"owner"`
	Prefix  string `json:"prefix,omitempty"`
	Queries bool   `json:"queries,omitempty"`
	Files   []File `json:"files"`
}

func main() {
	root, err := repository()
	if err != nil {
		log.Fatal(err)
	}
	if err := collect(root); err != nil {
		log.Fatal(err)
	}
}

// repository finds the folder with go.mod, from where go generate runs.
func repository() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", errors.New("no go.mod above " + dir)
		}
		dir = up
	}
}

func collect(root string) error {
	owners, err := Providers(filepath.Join(root, "internal", "integrations"))
	if err != nil {
		return err
	}
	out := filepath.Join(root, "internal", "database", "migrations")
	schema := filepath.Join(root, "internal", "database", "schema")
	if err := clear(out, "files.go", "README.md"); err != nil {
		return err
	}
	if err := os.RemoveAll(schema); err != nil {
		return err
	}
	var manifest []Owner
	core, err := copyOwner(rules.Core, filepath.Join(root, "internal", "core", "migrations"), out, schema, owners, nil)
	if err != nil {
		return err
	}
	manifest = append(manifest, core)
	for _, owner := range owners {
		dir := filepath.Join(root, "internal", "integrations", owner)
		o, err := copyOwner(owner, filepath.Join(dir, "migrations"), out, schema, owners, core.Files)
		if err != nil {
			return err
		}
		if info, err := os.Stat(filepath.Join(dir, "queries")); err == nil && info.IsDir() {
			o.Queries = true
		}
		manifest = append(manifest, o)
	}
	text, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "manifest.json"), append(text, '\n'), 0o644); err != nil {
		return err
	}
	shared, areas, err := coreAreas(filepath.Join(root, "internal", "core"))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "internal", "database", "sqlc.yaml"), []byte(sqlc(manifest, shared, areas)), 0o644)
}

// coreAreas lists the folders of core with queries: areas keeps them in <area>/queries, and shared lists those that
// still keep them beside their code, for the one store in internal/core/store (ATL-234 moves them one by one).
func coreAreas(dir string) (shared, areas []string, err error) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range list {
		if !entry.IsDir() || entry.Name() == "migrations" {
			continue
		}
		if files, _ := filepath.Glob(filepath.Join(dir, entry.Name(), "queries", "*.sql")); len(files) > 0 {
			areas = append(areas, entry.Name())
		}
		if files, _ := filepath.Glob(filepath.Join(dir, entry.Name(), "*.sql")); len(files) > 0 {
			shared = append(shared, entry.Name())
		}
	}
	return shared, areas, nil
}

// Providers lists the integrations in internal/integrations, by their folders' names, which are their kinds: a
// folder with Go files is one, except all, which lists them.
func Providers(dir string) ([]string, error) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var owners []string
	for _, entry := range list {
		if entry.IsDir() && entry.Name() != "all" && goFiles(filepath.Join(dir, entry.Name())) {
			owners = append(owners, entry.Name())
		}
	}
	return owners, nil
}

func goFiles(dir string) bool {
	list, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	return len(list) > 0
}

// copyOwner checks the migrations of one owner and copies them, and their ways up for sqlc. core are core's
// migrations, which an integration's name with -- needs.
func copyOwner(owner, from, out, schema string, providers []string, core []File) (Owner, error) {
	o := Owner{Owner: owner, Files: []File{}}
	if owner != rules.Core {
		o.Prefix = rules.Prefix(owner)
	}
	list, err := filepath.Glob(filepath.Join(from, "*"))
	if err != nil {
		return o, err
	}
	var names []string
	for _, path := range list {
		names = append(names, filepath.Base(path))
	}
	slices.Sort(names)
	if err := rules.Numbered(names); err != nil {
		return o, fmt.Errorf("%s: %w", owner, err)
	}
	folder := owner
	after := 0
	for _, name := range names {
		body, err := os.ReadFile(filepath.Join(from, name))
		if err != nil {
			return o, err
		}
		text := strings.ReplaceAll(string(body), "\r\n", "\n")
		up, down, err := rules.Split(name, text)
		if err != nil {
			return o, fmt.Errorf("%s: %w", owner, err)
		}
		if owner == rules.Core {
			err = rules.CheckCore(name, up+down, providers)
		} else {
			err = rules.CheckProvider(owner, name, up+down)
		}
		if err != nil {
			return o, err
		}
		file := File{Name: name, Checksum: rules.Checksum(text)}
		if owner != rules.Core {
			if after, err = needs(owner, name, text, core, after); err != nil {
				return o, err
			}
			file.Needs = rules.Core + "/" + strings.TrimSuffix(core[after-1].Name, ".sql")
		}
		o.Files = append(o.Files, file)
		if err := write(filepath.Join(out, folder, name), text); err != nil {
			return o, err
		}
		if err := write(filepath.Join(schema, folder, name), strings.TrimSpace(up)+"\n"); err != nil {
			return o, err
		}
	}
	return o, nil
}

// needs checks the line -- needs: of an integration's migration: it names a migration of core by its number and name
// as they are, and not one before what the integration's previous migration needs (after), so that they run in their
// own order. It answers the number of the migration it needs.
func needs(owner, name, text string, core []File, after int) (int, error) {
	want, err := rules.Needs(owner+"/"+name, text)
	if err != nil {
		return 0, err
	}
	n, _ := rules.Number(want)
	switch {
	case n > len(core):
		return 0, fmt.Errorf("%s/%s needs core/%s, which core does not have", owner, name, strings.TrimSuffix(want, ".sql"))
	case core[n-1].Name != want:
		return 0, fmt.Errorf("%s/%s needs core/%s, but core's %04d is %s: write its name as it is now", owner, name, strings.TrimSuffix(want, ".sql"), n, core[n-1].Name)
	case n < after:
		return 0, fmt.Errorf("%s/%s needs core/%s, before what %s's earlier migrations need", owner, name, strings.TrimSuffix(want, ".sql"), owner)
	}
	return n, nil
}

func write(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// clear empties a folder but for the files named.
func clear(dir string, keep ...string) error {
	list, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range list {
		if !slices.Contains(keep, entry.Name()) {
			if err := os.RemoveAll(filepath.Join(dir, entry.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

// options name every file sqlc writes *.gen.go, so that git ignores them with one rule and they read as generated.
const options = `        sql_package: pgx/v5
        output_files_suffix: .gen
        output_db_file_name: db.gen.go
        output_models_file_name: models.gen.go
        output_querier_file_name: querier.gen.go
        output_batch_file_name: batch.gen.go
        output_copyfrom_file_name: copyfrom.gen.go
        emit_json_tags: true
        json_tags_case_style: camel
        emit_interface: true
        emit_empty_slices: true
        emit_pointers_for_null_types: true
%s        overrides:
          - db_type: uuid
            go_type: github.com/google/uuid.UUID
`

// sqlc writes the configuration of sqlc: core's queries see only core's tables; a provider's see core's and its own.
// Each writes package queries into the folder of its queries, with only the models of the tables it reads.
func sqlc(manifest []Owner, shared, areas []string) string {
	var b strings.Builder
	b.WriteString("# Written by go generate ./internal/database/migrations (internal/database/migration/collect). Do not edit.\n")
	b.WriteString("version: \"2\"\nsql:\n")
	if len(shared) > 0 {
		b.WriteString("  - engine: postgresql\n    schema: schema/core\n    queries:\n")
		for _, area := range shared {
			fmt.Fprintf(&b, "      - ../core/%s\n", area)
		}
		b.WriteString("    gen:\n      go:\n        package: store\n        out: ../core/store\n")
		b.WriteString(fmt.Sprintf(options, ""))
	}
	for _, area := range areas {
		fmt.Fprintf(&b, "  - engine: postgresql\n    schema: schema/core\n    queries: ../core/%s/queries\n", area)
		fmt.Fprintf(&b, "    gen:\n      go:\n        package: queries\n        out: ../core/%s/queries\n", area)
		b.WriteString(fmt.Sprintf(options, "        omit_unused_structs: true\n"))
	}
	for _, o := range manifest[1:] {
		if !o.Queries {
			continue
		}
		fmt.Fprintf(&b, "  # The queries of %s: on its own tables.\n", o.Owner)
		b.WriteString("  - engine: postgresql\n    schema:\n      - schema/core\n")
		if len(o.Files) > 0 {
			fmt.Fprintf(&b, "      - schema/%s\n", o.Owner)
		}
		fmt.Fprintf(&b, "    queries: ../integrations/%s/queries\n    gen:\n      go:\n        package: queries\n        out: ../integrations/%s/queries\n", o.Owner, o.Owner)
		b.WriteString(fmt.Sprintf(options, "        omit_unused_structs: true\n"))
	}
	return b.String()
}
