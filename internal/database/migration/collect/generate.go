package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// folder holds what generate keeps in the checkout: the lock, the stamp and, while it runs, the staged files. Go and
// git ignore it.
const folder = ".generate"

// stamp says what the last run read and wrote, so that a run with the same inputs and files has nothing to do.
type stamp struct {
	Inputs  string            `json:"inputs"`
	Outputs map[string]string `json:"outputs"`
}

// generate writes the files that changed since the last run, and nothing when none did. It makes them all in a stage
// first and only then replaces them one by one, so a build at the same time never finds one missing.
func generate(root string) error {
	dir := filepath.Join(root, filepath.FromSlash(folder))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	unlock, err := lock(filepath.Join(dir, "lock"))
	if err != nil {
		return err
	}
	defer unlock()

	inputs, err := hashInputs(root)
	if err != nil {
		return err
	}
	stampPath := filepath.Join(dir, "stamp.json")
	if isCurrent(root, stampPath, inputs) {
		return nil
	}
	stage := filepath.Join(dir, "stage")
	if err := os.RemoveAll(stage); err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := collect(root, stage); err != nil {
		return err
	}
	if err := copyQueries(root, stage); err != nil {
		return err
	}
	if err := runSQLC(root, filepath.Join(stage, "internal", "database", "sqlc.yaml")); err != nil {
		return err
	}
	outputs, err := install(root, stage)
	if err != nil {
		return err
	}
	text, err := json.MarshalIndent(stamp{Inputs: inputs, Outputs: outputs}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stampPath, text, 0o644)
}

// lock waits until no other run in this checkout has the lock.
func lock(path string) (unlock func(), err error) {
	for waited := false; ; waited = true {
		file, held, err := tryLock(path)
		if err != nil {
			return nil, fmt.Errorf("lock %s: %w", path, err)
		}
		if !held {
			return func() { file.Close() }, nil
		}
		if !waited {
			fmt.Fprintln(os.Stderr, "Waiting for another go generate in this checkout.")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// hashInputs covers everything the generated files are made from: the migrations, the queries, the providers' folders,
// this program with its rules, the version of sqlc and that of Go, whose formatter sqlc uses.
func hashInputs(root string) (string, error) {
	paths, err := queryFiles(root)
	if err != nil {
		return "", err
	}
	for _, pattern := range []string{
		"internal/core/migrations/*",
		"internal/integrations/*/migrations/*",
		"internal/database/migration/collect/*.go",
		"internal/database/migration/rules/*.go",
	} {
		found, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		if err != nil {
			return "", err
		}
		paths = append(paths, found...)
	}
	providers, err := Providers(filepath.Join(root, "internal", "integrations"))
	if err != nil {
		return "", err
	}
	module, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	fmt.Fprintln(hash, runtime.Version(), providers)
	for line := range strings.Lines(string(module)) {
		if strings.Contains(line, "sqlc-dev/sqlc") {
			fmt.Fprintln(hash, strings.TrimSpace(line))
		}
	}
	slices.Sort(paths)
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		sum, err := hashFile(path)
		if err != nil {
			return "", err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return "", err
		}
		fmt.Fprintln(hash, filepath.ToSlash(relative), sum)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func hashFile(path string) (string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

// isCurrent answers whether the last run read the same inputs and every file it wrote is still there as it wrote it.
func isCurrent(root, stampPath, inputs string) bool {
	text, err := os.ReadFile(stampPath)
	if err != nil {
		return false
	}
	var last stamp
	if json.Unmarshal(text, &last) != nil || last.Inputs != inputs || len(last.Outputs) == 0 {
		return false
	}
	for name, sum := range last.Outputs {
		if now, err := hashFile(filepath.Join(root, filepath.FromSlash(name))); err != nil || now != sum {
			return false
		}
	}
	return true
}

// queryFiles lists the SQL that sqlc reads: each area's and integration's queries folder, and the files that areas
// still keep beside their code.
func queryFiles(root string) ([]string, error) {
	var files []string
	for _, pattern := range []string{"internal/core/*/queries/*.sql", "internal/core/*/*.sql", "internal/integrations/*/queries/*.sql"} {
		found, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		if err != nil {
			return nil, err
		}
		for _, file := range found {
			if filepath.Dir(file) != filepath.Join(root, "internal", "core", "migrations") {
				files = append(files, file)
			}
		}
	}
	return files, nil
}

// copyQueries puts the queries in the stage, where sqlc's configuration looks for them and sqlc writes beside them.
func copyQueries(root, stage string) error {
	files, err := queryFiles(root)
	if err != nil {
		return err
	}
	for _, file := range files {
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if err := write(filepath.Join(stage, relative), string(body)); err != nil {
			return err
		}
	}
	return nil
}

// runSQLC runs the sqlc pinned in go.mod. Its parser is C, so building it needs cgo; MinGW's gcc on Windows also needs
// libssp for the stack protector its code is compiled with, which it is not given by default.
func runSQLC(root, config string) error {
	command := exec.Command("go", "tool", "sqlc", "generate", "-f", config)
	command.Dir = root
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	command.Env = os.Environ()
	if runtime.GOOS == "windows" && os.Getenv("CGO_LDFLAGS") == "" {
		command.Env = append(command.Env, "CGO_LDFLAGS=-lssp")
	}
	if err := command.Run(); err != nil {
		return fmt.Errorf("sqlc: %w (run go generate ./... again once it is fixed)", err)
	}
	return nil
}

// install replaces the files whose content differs from the staged ones, and then removes what an earlier run wrote and
// this one did not. It answers the hash of every generated file.
func install(root, stage string) (map[string]string, error) {
	outputs := map[string]string{}
	var names []string
	err := filepath.WalkDir(stage, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(stage, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(relative)
		isQuery := strings.HasSuffix(name, ".sql") && !strings.HasPrefix(name, "internal/database/")
		if isQuery {
			return nil
		}
		if outputs[name], err = hashFile(path); err != nil {
			return err
		}
		names = append(names, name)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// The files that name others come after them: the manifest after its migrations, the querier after its queries.
	isLast := func(name string) int {
		if strings.HasSuffix(name, "/manifest.json") || strings.HasSuffix(name, "/querier.gen.go") {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(names, func(a, b string) int { return isLast(a) - isLast(b) })
	for _, name := range names {
		path := filepath.Join(root, filepath.FromSlash(name))
		if sum, err := hashFile(path); err == nil && sum == outputs[name] {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		if err := whenFree(func() error { return os.Rename(filepath.Join(stage, filepath.FromSlash(name)), path) }); err != nil {
			return nil, err
		}
	}
	return outputs, removeStale(root, outputs)
}

// whenFree tries again for a while, because Windows refuses to replace or remove a file that a build is reading.
func whenFree(change func() error) error {
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		err := change()
		if err == nil || errors.Is(err, fs.ErrNotExist) || time.Now().After(deadline) {
			return err
		}
	}
}

// removeStale removes generated files that are not among the outputs, such as those of a query file that was moved, and
// the folders this leaves empty.
func removeStale(root string, outputs map[string]string) error {
	database := filepath.Join(root, "internal", "database")
	var old []string
	for _, dir := range []string{filepath.Join(database, "migrations"), filepath.Join(database, "schema")} {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			if name := entry.Name(); filepath.Dir(path) != dir || name != "files.go" && name != "README.md" {
				old = append(old, path)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	// Some held generated code before areas had a queries folder.
	for _, pattern := range []string{"core/*/queries/*.go", "core/store/*.go", "integrations/*/queries/*.go", "integrations/*/store/*.go"} {
		files, err := filepath.Glob(filepath.Join(root, "internal", filepath.FromSlash(pattern)))
		if err != nil {
			return err
		}
		for _, file := range files {
			body, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			if bytes.HasPrefix(body, []byte("// Code generated by sqlc")) {
				old = append(old, file)
			}
		}
	}
	for _, path := range old {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if _, isOutput := outputs[filepath.ToSlash(relative)]; isOutput {
			continue
		}
		if err := whenFree(func() error { return os.Remove(path) }); err != nil {
			return err
		}
		// Fails, as it should, while the folder still holds something.
		_ = os.Remove(filepath.Dir(path))
	}
	return nil
}
