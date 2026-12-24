package database

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	backupsq "kam/internal/core/backups/queries"

	"kam/internal/core/app"
	"kam/internal/core/backups"
	"kam/internal/core/services"
	"kam/internal/database/migration"
	"kam/internal/platform/config"
	"kam/internal/platform/email"
	"kam/internal/platform/objectstore"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type bucketServer struct {
	sync.Mutex
	files map[string][]byte
	url   string
}

func newBucketServer(t *testing.T) *bucketServer {
	b := &bucketServer{files: map[string][]byte{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b.Lock()
		defer b.Unlock()
		_, key, _ := strings.Cut(strings.TrimPrefix(req.URL.Path, "/"), "/")
		switch {
		case req.Method == http.MethodGet && req.URL.Query().Get("list-type") == "2":
			type object struct {
				Key  string `xml:"Key"`
				Size int64  `xml:"Size"`
			}
			result := struct {
				XMLName  xml.Name `xml:"ListBucketResult"`
				Contents []object
			}{}
			for k, v := range b.files {
				if strings.HasPrefix(k, req.URL.Query().Get("prefix")) {
					result.Contents = append(result.Contents, object{k, int64(len(v))})
				}
			}
			_ = xml.NewEncoder(w).Encode(result)
		case req.Method == http.MethodPut:
			body, _ := io.ReadAll(req.Body)
			b.files[key] = body
		case req.Method == http.MethodDelete:
			delete(b.files, key)
			w.WriteHeader(http.StatusNoContent)
		default:
			body, ok := b.files[key]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			http.ServeContent(w, req, "", time.Time{}, bytes.NewReader(body))
		}
	}))
	t.Cleanup(server.Close)
	b.url = server.URL
	return b
}

func (b *bucketServer) keys() string {
	b.Lock()
	defer b.Unlock()
	var keys []string
	for k := range b.files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, " ")
}

func (b *bucketServer) store(t *testing.T) *objectstore.S3 {
	s, err := objectstore.Open(config.Storage{Endpoint: b.url, Bucket: "bucket", AccessKey: "k", SecretKey: "s"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestBackups makes a backup, changes the data, and restores it on a "new server" with another key and address.
func TestBackups(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_BACKUPS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_BACKUPS_DATABASE_URL to an empty test database")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err, sql)
		}
	}
	text := func(sql string, args ...any) (value string) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatal(err, sql)
		}
		return value
	}
	exec(`INSERT INTO people(email,name) VALUES('ada@example.test','Ada'),('bo@example.test','Bo')`)
	exec(`INSERT INTO members(person_id,role) SELECT id,'root' FROM people WHERE email='ada@example.test'`)
	exec(`INSERT INTO instance_history(actor,action) VALUES('test','one'),('test','two')`)
	exec(`INSERT INTO passkeys(person_id,name,credential_id,credential) SELECT id,'Laptop','\x01','{}' FROM people WHERE name='Ada'`)
	exec(`INSERT INTO two_steps(person_id,email) SELECT id,true FROM people WHERE name='Ada'`)
	exec(`UPDATE instance_settings SET root_two_step=true,step_email=true`)
	exec(`INSERT INTO sign_in_providers(name,issuer,client_id,enabled,required_roles) VALUES('Keycloak','https://id.example.test','kam',true,'{member}')`)
	// Text that a CSV could get wrong, as the first cell of a row, in lists and in JSON, and NULL next to empty text.
	exec(`INSERT INTO projects(key,name) VALUES('CSV','Commas, "quotes" and more')`)
	for i, odd := range []string{"", " ", "NULL", `\N`, `\.`, "before\n\\.\nafter", `"`, `""`, `a,b;c`, `"a","b"`, "one\ntwo\r\nthree\rfour\n", "tab\t",
		"Zoë, 日本語 🚀", "=1+1", "\ufeffmark", `{"not":"parsed"}`, `C:\new\table`} {
		exec(`INSERT INTO workspace_logos(name,image,type) VALUES($1,$2,$1)`, odd, []byte("\x00\xff\",\n\\"+odd))
		exec(`INSERT INTO labels(project_id,name,color,default_key) SELECT id,$1,'#000000',$2 FROM projects`, fmt.Sprint("odd-", i), odd)
		exec(`INSERT INTO item_imports(project_id,started_by,source,label,phase,people_missing)
 SELECT p.id,(SELECT id FROM people WHERE name='Ada'),'csv',$1,'done',$2 FROM projects p`, odd, []string{odd, "", "NULL"})
		exec(`INSERT INTO saved_views(project_id,owner_id,name,layout,search,priority,only_mine,display,slug)
 SELECT p.id,(SELECT id FROM people WHERE name='Ada'),$1,'list',$2,'',false,jsonb_build_object($2::text,jsonb_build_array($2::text,NULL)),$1 FROM projects p`, fmt.Sprint(i), odd)
	}
	exec(`INSERT INTO labels(project_id,name,color,default_key) SELECT id,'odd-null','#000000',NULL FROM projects`)
	odd := func() string {
		return text(`SELECT (SELECT string_agg(encode(convert_to(name,'UTF8'),'hex')||w::text,'|' ORDER BY name) FROM workspace_logos w)
 ||(SELECT string_agg(l::text,'|' ORDER BY id) FROM labels l)||(SELECT string_agg(v::text,'|' ORDER BY id) FROM saved_views v)
 ||(SELECT string_agg(i::text,'|' ORDER BY id) FROM item_imports i)`)
	}
	oddBefore := odd()

	oldKeys := newSecretKey(t, fakeSecretKey)
	files, backupBucket := newBucketServer(t), newBucketServer(t)
	old := &app.App{DB: db, IntegrationCipher: oldKeys, Origin: "https://old.example.test", Attachments: files.store(t)}
	service := backups.NewService(old)
	storage := &backups.StorageInput{Endpoint: backupBucket.url, Bucket: "bucket", Prefix: "/kam/", AccessKey: "key", SecretKey: "secret"}
	const passphrase = "correct horse battery"
	settings := backups.SettingsInput{DatabaseOn: true, DatabaseEveryHours: 12, KeepBy: "count", KeepDays: 14, KeepCount: 2,
		FilesOn: true, FilesEveryHours: 12, FilesSameStorage: true, Database: storage}
	save := func(in backups.SettingsInput) error {
		return old.Tx(ctx, func(tx pgx.Tx) error { return service.Save(ctx, backupsq.New(tx), in) })
	}
	if err := save(settings); err != nil {
		t.Fatal(err)
	}
	// The secret is sealed, and an empty one keeps it.
	if got := text(`SELECT encode(sealed_secret,'escape') FROM backup_storages`); strings.Contains(got, "secret") {
		t.Fatal("the secret key is stored in plain text")
	}
	again := settings
	again.Database = &backups.StorageInput{Endpoint: storage.Endpoint, Bucket: "bucket", Prefix: "kam", AccessKey: "key"}
	if err := save(again); err != nil {
		t.Fatal(err)
	}
	if err := service.Test(ctx, backups.Database, *again.Database); err != nil {
		t.Fatal(err)
	}
	view, err := service.Settings(ctx)
	if err != nil || view.Database == nil || !view.Database.HasSecret || view.Database.Prefix != "kam/" {
		t.Fatalf("%+v %v", view, err)
	}

	// The scheduled run is open while its backup is made.
	if n, err := newTestQueries(old.DB).ClaimBackupRun(ctx, backups.Database); err != nil || n != 1 {
		t.Fatal("the first backup was not due", err)
	}
	made, err := service.BackUp(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(made.Key, "kam/kam-") || !strings.HasSuffix(made.Key, ".zip") || backupBucket.keys() != made.Key {
		t.Fatal(made, backupBucket.keys())
	}
	archive := backupBucket.files[made.Key]
	plain, older := olderFiles(t, db, archive, passphrase, "only for tests, never a real key")
	before := text(`SELECT string_agg(name,',' ORDER BY name) FROM people`)

	files.files["11111111-1111-1111-1111-111111111111"] = []byte("one")
	files.files["22222222-2222-2222-2222-222222222222"] = []byte("two")
	if detail, err := service.SyncFiles(ctx); err != nil || !strings.Contains(detail, "2 new") {
		t.Fatal(detail, err)
	}
	if detail, err := service.SyncFiles(ctx); err != nil || !strings.Contains(detail, "0 new") {
		t.Fatal(detail, err)
	}
	delete(files.files, "22222222-2222-2222-2222-222222222222")
	if _, err := service.SyncFiles(ctx); err != nil || !strings.Contains(backupBucket.keys(), "kam/files/2222") {
		t.Fatal("a file that left the storage was removed from the backup at once", err)
	}
	exec(`UPDATE missing_backup_files SET gone_at=now()-interval '400 days'`)
	if _, err := service.SyncFiles(ctx); err != nil || strings.Contains(backupBucket.keys(), "kam/files/2222") || !strings.Contains(backupBucket.keys(), "kam/files/1111") {
		t.Fatal(backupBucket.keys(), err)
	}

	// Things change after the backup.
	exec(`DELETE FROM passkeys`)
	exec(`DELETE FROM instance_history`)
	exec(`DELETE FROM people WHERE name='Bo'`)
	exec(`INSERT INTO people(email,name) VALUES('cy@example.test','Cy')`)
	exec(`UPDATE people SET name='Ada Lovelace' WHERE name='Ada'`)

	// A new server: another address, another key, and no email.
	newKeys := newSecretKey(t, otherSecretKey)
	fresh := &app.App{DB: db, IntegrationCipher: newKeys, Origin: "https://new.example.test", Attachments: files.store(t)}
	restorer := services.New(fresh).Backups
	manifest, err := backups.Read(ctx, backupBucket.store(t), made.Key, "")
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Summary.People != 2 || manifest.Origin != "https://old.example.test" || manifest.Version != product.Version {
		t.Fatalf("%+v", manifest)
	}
	// The same server, at the same address and with email: nothing to warn about, nothing turned off.
	mailer := testMailer(func(email.Message) error { return nil })
	same := backups.NewService(&app.App{DB: db, IntegrationCipher: oldKeys, Origin: "https://OLD.example.test/", Email: mailer, Attachments: files.store(t)})
	if w := same.Check(ctx, manifest); len(w) != 0 {
		t.Fatalf("warnings for the same server: %+v", w)
	}
	if off := same.TurnsOff(manifest); off != (backups.TurnOff{}) {
		t.Fatalf("the same server turns off %+v", off)
	}
	// Only the port differs: passkeys still work, providers don't.
	port := backups.NewService(&app.App{DB: db, IntegrationCipher: oldKeys, Origin: "https://old.example.test:8443", Email: mailer, Attachments: files.store(t)})
	if off := port.TurnsOff(manifest); off != (backups.TurnOff{Providers: true}) {
		t.Fatalf("another port turns off %+v", off)
	}
	// Another address and no email: each says that it is turned off for now.
	offs, kinds := "", ""
	for _, w := range restorer.Check(ctx, manifest) {
		if w.Blocks {
			t.Fatal("blocked:", w.Text)
		}
		kinds += w.Kind + " "
		if w.Off != "" {
			offs += w.Off + " "
			if !strings.Contains(w.Text, "off for now") {
				t.Fatal("doesn't say it is turned off:", w.Text)
			}
		}
	}
	for _, want := range []string{"provider", "passkeys", "connections", "two-step"} {
		if !strings.Contains(kinds, want) {
			t.Fatal("no warning about", want, "in", kinds)
		}
	}
	if offs != "providers passkeys twoStep " {
		t.Fatal("turned off:", offs)
	}
	newer := manifest
	newer.Migrations, newer.Version = append(slices.Clone(manifest.Migrations), "core/9999"), "9.8.7"
	const refusal = "This backup was made with kam 9.8.7 and has database changes that this kam (dev) doesn't know. Update this kam first, then restore."
	if w := restorer.Check(ctx, newer); len(w) == 0 || !w[0].Blocks || w[0].Text != refusal {
		t.Fatalf("a backup from a newer kam was not stopped: %+v", w)
	}

	names := func() string { return text(`SELECT string_agg(name,',' ORDER BY name) FROM people`) }
	continued := backups.Choices{OtherKey: true}
	first := func(manifest map[string]any, list string) map[string]any {
		return manifest[list].([]any)[0].(map[string]any)
	}
	crafted := func(change func(manifest map[string]any, tables []zipEntry) []zipEntry) []byte {
		return rezipped(t, archive, change)
	}
	renamed := func(name string) []byte {
		return crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			first(manifest, "tables")["name"] = name
			tables[0].name = "tables/" + name + ".csv"
			return tables
		})
	}
	// A byte of a table's data, not of the zip's headers, some of which nothing reads.
	flipped := bytes.Clone(archive)
	flipped[largestData(t, archive)] ^= 1
	oldFlipped := bytes.Clone(plain)
	oldFlipped[len(oldFlipped)/2] ^= 1
	const damaged, cut, changed = "The backup file is damaged", "The backup file is cut off", "This backup is not as kam made it"
	refused := map[string]struct {
		file []byte
		want string
	}{
		"a changed byte":                {flipped, damaged},
		"a file that is cut":            {archive[:len(archive)-10], cut},
		"a file that is cut in half":    {archive[:len(archive)/2], cut},
		"an older file, a changed byte": {oldFlipped, damaged},
		"an older file that is cut":     {plain[:len(plain)-10], cut},
		"a table with SQL in its name":  {renamed(`people" (name) FROM STDIN; DROP TABLE people; --`), "does not make"},
		"a table outside of the folder": {renamed("../../people"), "does not make"},
		"a table of Postgres":           {renamed("pg_authid"), "does not make"},
		"the history of migrations":     {renamed("schema_history"), "does not make"},
		"a backup of a newer kam": {crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			manifest["version"], manifest["migrations"] = "9.8.7", append(manifest["migrations"].([]any), "core/9999")
			return tables
		}), refusal},
		"a table that the manifest names twice": {crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			manifest["tables"] = append(manifest["tables"].([]any), first(manifest, "tables"))
			return tables
		}), changed},
		"a table that comes twice": {crafted(func(_ map[string]any, tables []zipEntry) []zipEntry { return append(tables, tables[0]) }), changed},
		"a column with SQL in its name": {crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			first(manifest, "tables")["columns"] = []any{`id") FROM STDIN; DROP TABLE people; --`}
			return tables
		}), "does not make"},
		"no columns": {crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			first(manifest, "tables")["columns"] = []any{}
			return tables
		}), "has no columns"},
		"columns in another order than the rows": {crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			slices.Reverse(first(manifest, "tables")["columns"].([]any))
			return tables
		}), "column name mismatch"},
		"a row that is missing": {crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			first(manifest, "tables")["rows"] = 1234
			return tables
		}), "rows instead of 1234"},
		"a sequence that kam does not have": {crafted(func(manifest map[string]any, tables []zipEntry) []zipEntry {
			first(manifest, "sequences")["name"] = "elsewhere"
			return tables
		}), "does not make"},
	}
	now, oddNow := names(), odd()
	if !strings.Contains(now, "Cy") {
		t.Fatal(now)
	}
	for name, one := range refused {
		if err := restorer.Restore(ctx, bytes.NewReader(one.file), "", continued); err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: %v", name, err)
		}
		if names() != now || odd() != oddNow {
			t.Fatalf("%s changed the data", name)
		}
	}

	// Another key stops the restore, until the person goes on without the saved secrets.
	if restorer.SameKey(manifest) || !same.SameKey(manifest) {
		t.Fatal("the fingerprint in the backup is not the one of its server")
	}
	if err := restorer.Restore(ctx, bytes.NewReader(archive), "", backups.Choices{}); !errors.Is(err, backups.ErrOtherKey) {
		t.Fatal("restored with another key:", err)
	}
	if names() != now {
		t.Fatal("a stopped restore changed the data:", names())
	}
	restore := func(service backups.Service, file []byte, passphrase string, choices backups.Choices) {
		t.Helper()
		exec(`DELETE FROM labels WHERE name LIKE 'odd-%'`)
		exec(`UPDATE workspace_logos SET type='changed'`)
		if err := service.Restore(ctx, bytes.NewReader(file), passphrase, choices); err != nil {
			t.Fatal(err)
		}
		if odd() != oddBefore {
			t.Fatal("text, bytes, JSON or lists came back differently")
		}
	}
	fingerprint := func() string { return text(`SELECT secret_key_fingerprint FROM instance_settings`) }
	restore(restorer, archive, "", continued)
	if fingerprint() != newKeys.Fingerprint() {
		t.Fatal("the database does not go with the key of this server after the restore")
	}
	if _, err := restorer.List(ctx); err == nil || !strings.Contains(err.Error(), "KAM_SECRET_KEY") {
		t.Fatal("the storage key that another key sealed:", err)
	}
	if got := text(`SELECT body FROM admin_notices WHERE kind='secret-key' AND dismissed_at IS NULL`); !strings.Contains(got, "S3 secret key") {
		t.Fatal("not told what to enter again:", got)
	}

	atNewAddress := services.New(&app.App{DB: db, IntegrationCipher: oldKeys, Origin: fresh.Origin, Attachments: files.store(t)}).Backups
	// A backup from before KAM_SECRET_KEY is encrypted, and holds the key. The key is only compared.
	inspect := func(file []byte, passphrase string) (backups.Manifest, error) {
		return backups.Inspect(bytes.NewReader(file), int64(len(file)), passphrase)
	}
	if m, err := inspect(older, passphrase); err != nil || !same.SameKey(m) || restorer.SameKey(m) {
		t.Fatal("the key in an older backup is not compared:", err)
	}
	for typed, want := range map[string]error{"": backups.ErrNeedsPassphrase, "wrong passphrase": backups.ErrPassphrase} {
		if _, err := inspect(older, typed); !errors.Is(err, want) {
			t.Fatalf("an encrypted backup with the passphrase %q: %v", typed, err)
		}
		if err := atNewAddress.Restore(ctx, bytes.NewReader(older), typed, backups.Choices{}); !errors.Is(err, want) {
			t.Fatalf("restoring an encrypted backup with the passphrase %q: %v", typed, err)
		}
	}
	if err := restorer.Restore(ctx, bytes.NewReader(older), passphrase, backups.Choices{}); !errors.Is(err, backups.ErrOtherKey) {
		t.Fatal("an older backup was restored with another key:", err)
	}
	restore(restorer, older, passphrase, continued)
	if fingerprint() != newKeys.Fingerprint() {
		t.Fatal("the key of the older backup was taken over")
	}
	restore(atNewAddress, older, passphrase, backups.Choices{})
	// One of kam 0.1.0 names no version.
	if m, err := inspect(plain, ""); err != nil || m.Version != "" || !same.SameKey(m) || m.Summary != manifest.Summary {
		t.Fatalf("%+v %v", m, err)
	}
	restore(atNewAddress, plain, "", backups.Choices{})
	restore(atNewAddress, archive, "", backups.Choices{})
	if fingerprint() != oldKeys.Fingerprint() {
		t.Fatal("wrong fingerprint after a restore with the same key")
	}
	if got := text(`SELECT count(*)::text FROM admin_notices WHERE kind='secret-key'`); got != "0" {
		t.Fatal("told to enter secrets again that this key opens")
	}
	fresh, restorer = atNewAddress.App, atNewAddress
	if got := text(`SELECT string_agg(name,',' ORDER BY name) FROM people`); got != before {
		t.Fatal(got, "want", before)
	}
	// The run that made the backup is done in the restored data, not running for hours.
	if got := text(`SELECT (finished_at>=started_at AND ok_at IS NOT NULL)::text FROM backup_runs WHERE kind='database'`); got != "true" {
		t.Fatal("the restored backup run is still open")
	}
	// The sequences go on where they were, and the secrets of the backup open with the same key.
	exec(`INSERT INTO instance_history(actor,action) VALUES('test','three')`)
	if got := text(`SELECT string_agg(id::text,',' ORDER BY id) FROM instance_history`); got != "1,2,3" {
		t.Fatal(got)
	}
	if _, err := restorer.List(ctx); err != nil {
		t.Fatal(err)
	}
	if got := text(`SELECT count(*)::text FROM schema_history`); got != text(`SELECT $1::int::text`, len(manifest.Migrations)) {
		t.Fatal("migrations:", got)
	}
	// Sign-in that can't work here is off without being asked, and kept to turn on again.
	if got := text(`SELECT (SELECT count(*) FROM passkeys)||'/'||(SELECT count(*) FROM two_steps)||'/'||(SELECT count(*) FROM sign_in_providers WHERE enabled)||'/'||(SELECT root_two_step FROM instance_settings)`); got != "0/0/0/false" {
		t.Fatal(got)
	}
	paused, err := newTestQueries(fresh.DB).PausedSignIn(ctx)
	if err != nil || len(paused) != 4 {
		t.Fatal(paused, err)
	}
	for _, kind := range []string{"provider", "passkey", "two_step"} {
		if err := fresh.Tx(ctx, func(tx pgx.Tx) error { return restorer.Resume(ctx, backupsq.New(tx), kind, nil) }); err != nil {
			t.Fatal(kind, err)
		}
	}
	if got := text(`SELECT (SELECT count(*) FROM passkeys)||'/'||(SELECT count(*) FROM two_steps WHERE email)||'/'||(SELECT count(*) FROM sign_in_providers WHERE enabled)||'/'||(SELECT root_two_step FROM instance_settings)||'/'||(SELECT count(*) FROM sign_in_pauses)`); got != "1/1/1/true/0" {
		t.Fatal(got)
	}

	// Only the newest backups stay, also when an older version made them. Names are by the second.
	backupBucket.files["kam/kam-20250102-030405.kam-backup"] = plain
	if list, err := restorer.List(ctx); err != nil || len(list) != 2 || list[1].Name != "kam-20250102-030405.kam-backup" {
		t.Fatal(list, err)
	}
	time.Sleep(1100 * time.Millisecond)
	if _, err := restorer.BackUp(ctx); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	last, err := restorer.BackUp(ctx)
	if err != nil {
		t.Fatal(err)
	}
	list, err := restorer.List(ctx)
	if err != nil || len(list) != 2 || list[0].Key != last.Key || strings.Contains(backupBucket.keys(), made.Key) || strings.Contains(backupBucket.keys(), ".kam-backup") {
		t.Fatal(list, err, backupBucket.keys())
	}

	// Runs are claimed once, and a backup that never ran for a day counts as failed.
	q := newTestQueries(fresh.DB)
	exec(`UPDATE backup_runs SET started_at=NULL,finished_at=NULL,ok_at=NULL,requested_at=NULL`)
	if n, _ := q.ClaimBackupRun(ctx, backups.Database); n != 1 {
		t.Fatal("a due backup was not claimed")
	}
	if n, _ := q.ClaimBackupRun(ctx, backups.Database); n != 0 {
		t.Fatal("a running backup was claimed twice")
	}
	if err := q.FinishBackupRun(ctx, backupsq.FinishBackupRunParams{Kind: backups.Database, Error: "boom"}); err != nil {
		t.Fatal(err)
	}
	if n, _ := q.ClaimBackupRun(ctx, backups.Database); n != 0 {
		t.Fatal("a backup ran before its time")
	}
	if err := q.RequestBackupRun(ctx, backups.Database); err != nil {
		t.Fatal(err)
	}
	if n, _ := q.ClaimBackupRun(ctx, backups.Database); n != 1 {
		t.Fatal("Back up now was not claimed")
	}
	exec(`UPDATE backup_settings SET changed_at=now()-interval '3 days'`)
	overdue, err := q.OverdueBackups(ctx)
	if err != nil || len(overdue) != 2 {
		t.Fatal(overdue, err)
	}
	restorer.Failed(ctx, backups.Database, errors.New("no backup was made on schedule"))
	restorer.Failed(ctx, backups.Database, errors.New("still none"))
	notices, err := q.AdminNotices(ctx)
	if err != nil || len(notices) != 1 || notices[0].Body != "still none" {
		t.Fatal(notices, err)
	}
	restorer.Recovered(ctx, backups.Database)
	if notices, _ := q.AdminNotices(ctx); len(notices) != 0 {
		t.Fatal(notices)
	}
}

// largestData is the middle of the data of the largest file in a zip.
func largestData(t *testing.T, archive []byte) int64 {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	var at, size int64
	for _, f := range r.File {
		if n := int64(f.CompressedSize64); n > size {
			if at, err = f.DataOffset(); err != nil {
				t.Fatal(err)
			}
			size = n
		}
	}
	return at + size/2
}
