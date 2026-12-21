//go:build e2e

// Package backups tests backups and restore over HTTP, which only Root may use: saving where backups go, making one,
// listing it, checking it and restoring it. The storage is an S3 bucket in memory here; nothing leaves the machine.
// The HTTP API has no download of a backup: a backup is read only by the restore itself, so that is what is tested.
package backups

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/platform/config"
	"kam/internal/platform/product"
	"kam/test/harness"
)

const (
	settings = "/api/settings/backups"
	project  = "/api/v1/projects/" + harness.Project
)

type bucket struct {
	sync.Mutex
	files map[string][]byte
	URL   string
}

func newBucket(t *testing.T) *bucket {
	b := &bucket{files: map[string][]byte{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.Lock()
		defer b.Unlock()
		_, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		switch {
		case r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2":
			type object struct {
				Key  string `xml:"Key"`
				Size int64  `xml:"Size"`
			}
			list := struct {
				XMLName  xml.Name `xml:"ListBucketResult"`
				Contents []object
			}{}
			for k, v := range b.files {
				if strings.HasPrefix(k, r.URL.Query().Get("prefix")) {
					list.Contents = append(list.Contents, object{k, int64(len(v))})
				}
			}
			_ = xml.NewEncoder(w).Encode(list)
		case r.Method == http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			b.files[key] = body
		case r.Method == http.MethodDelete:
			delete(b.files, key)
			w.WriteHeader(http.StatusNoContent)
		default:
			body, ok := b.files[key]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
		}
	}))
	t.Cleanup(server.Close)
	b.URL = server.URL
	return b
}

func (b *bucket) file(key string) []byte {
	b.Lock()
	defer b.Unlock()
	return b.files[key]
}

// put writes a file, or removes it when there is no content.
func (b *bucket) put(key string, content []byte) {
	b.Lock()
	defer b.Unlock()
	if b.files[key] = content; content == nil {
		delete(b.files, key)
	}
}

func storage(endpoint string) map[string]any {
	return map[string]any{"endpoint": endpoint, "bucket": "kam", "region": "us-east-1", "prefix": "e2e", "accessKey": "e2e-access", "secretKey": "e2e-secret-not-real"}
}

func backupSettings(endpoint string) map[string]any {
	return map[string]any{"databaseOn": true, "databaseEveryHours": 24, "keepBy": "count", "keepDays": 30, "keepCount": 10,
		"filesEveryHours": 24, "database": storage(endpoint)}
}

type listed struct {
	Items []struct {
		Key  string `json:"key"`
		Name string `json:"name"`
		Size int64  `json:"size"`
	} `json:"items"`
}

func TestBackups(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	anyone := env.NewClient("anyone")
	store := newBucket(t)
	root := people.Owner

	// Backups hold everything, so they stay with Root, like sign-in (internal/core/app.go).
	t.Run("only Root reads or changes backups", func(t *testing.T) {
		root.Get(t, settings).Want(200)
		for _, c := range []*harness.Client{people.Admin, people.Member, people.Viewer, people.Outsider} {
			c.Get(t, settings).Want(403)
			c.Get(t, settings+"/list").Want(403)
			c.Post(t, settings, backupSettings(store.URL)).Want(403)
			c.Post(t, settings+"/test", map[string]any{"purpose": "database", "storage": storage(store.URL)}).Want(403)
			c.Post(t, settings+"/run", map[string]any{"kind": "database"}).Want(403)
			c.Post(t, settings+"/check", map[string]any{"key": "e2e/x"}).Want(403)
			c.Post(t, settings+"/restore", map[string]any{"key": "e2e/x", "confirm": "x"}).Want(403)
		}
		anyone.Get(t, settings).Want(401)
		anyone.Post(t, settings+"/run", map[string]any{"kind": "database"}).Want(401)
		anyone.Post(t, settings+"/restore", map[string]any{"key": "e2e/x", "confirm": "x"}).Want(401)
	})

	t.Run("without storage there is nothing to run or list", func(t *testing.T) {
		root.Post(t, settings+"/run", map[string]any{"kind": "database"}).Want(409)
		root.Get(t, settings+"/list").Want(409)
		root.Post(t, settings+"/run", map[string]any{"kind": "everything"}).Want(400, 422)
	})

	t.Run("settings that can't work are refused", func(t *testing.T) {
		bad := backupSettings(store.URL)
		bad["keepBy"] = "mood"
		root.Post(t, settings, bad).Want(400, 422)
		bad = backupSettings(store.URL)
		bad["database"].(map[string]any)["prefix"] = "../elsewhere"
		root.Post(t, settings, bad).Want(409)
		bad = backupSettings("ftp://storage.example.test")
		root.Post(t, settings, bad).Want(409)
	})

	t.Run("testing storage says no where nothing listens and yes on the bucket", func(t *testing.T) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		nowhere := "http://" + listener.Addr().String()
		listener.Close()
		root.Post(t, settings+"/test", map[string]any{"purpose": "database", "storage": storage(nowhere)}).Want(409)
		root.Post(t, settings+"/test", map[string]any{"purpose": "database", "storage": storage(store.URL)}).Want(204)
	})

	t.Run("Root saves the settings, and they are shown without the secret key", func(t *testing.T) {
		root.Post(t, settings, backupSettings(store.URL)).Want(204)
		answer := root.Get(t, settings).Want(200)
		var shown struct {
			Settings struct {
				DatabaseOn bool `json:"databaseOn"`
				Database   *struct {
					Bucket    string `json:"bucket"`
					HasSecret bool   `json:"hasSecret"`
				} `json:"database"`
			} `json:"settings"`
		}
		answer.JSON(&shown)
		if s := shown.Settings; !s.DatabaseOn || s.Database == nil || s.Database.Bucket != "kam" || !s.Database.HasSecret {
			t.Errorf("saved settings: %s", answer.Body)
		}
		if strings.Contains(string(answer.Body), "e2e-secret-not-real") {
			t.Error("the settings show the secret key")
		}
	})

	var made string
	t.Run("Root asks for a backup, and it is listed once the background work made it", func(t *testing.T) {
		root.Post(t, settings+"/run", map[string]any{"kind": "database"}).Want(204)
		deadline := time.Now().Add(50 * time.Second) // The background work looks every 30 seconds.
		for made == "" && time.Now().Before(deadline) {
			var list listed
			root.Get(t, settings+"/list").Want(200).JSON(&list)
			if len(list.Items) > 0 {
				made = list.Items[0].Key
				if !strings.HasPrefix(made, "e2e/kam-") || list.Items[0].Size <= 0 {
					t.Errorf("the backup: %+v", list.Items[0])
				}
				break
			}
			time.Sleep(time.Second)
		}
		if made == "" {
			t.Fatalf("no backup within 50 seconds: %s", root.Get(t, settings).Body)
		}
		if !strings.HasSuffix(made, ".zip") {
			t.Errorf("the backup is called %s", made)
		}
		file := store.file(made)
		zipped, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
		if err != nil {
			t.Fatal(err)
		}
		var content []byte
		for _, name := range []string{"manifest.json", "tables/people.csv", "tables/backup_storages.csv"} {
			if _, err := zipped.Open(name); err != nil {
				t.Error(err)
			}
		}
		for _, one := range zipped.File {
			in, err := one.Open()
			if err != nil {
				t.Fatal(err)
			}
			part, err := io.ReadAll(in)
			if err != nil {
				t.Fatal(err)
			}
			content = append(content, part...)
		}
		if !bytes.Contains(content, []byte("owner@example.test")) {
			t.Fatal("the backup does not hold the accounts")
		}
		// Whoever can read the file reads this, so what is sealed or hashed in the database has to be so here.
		for _, secret := range []string{"e2e-secret-not-real", harness.Password, harness.SecretKey, string(root.AppSecret)} {
			if secret != "" && bytes.Contains(content, []byte(secret)) {
				t.Errorf("the backup holds %q in clear", secret)
			}
		}
	})
	if made == "" {
		t.FailNow()
	}

	var kam string
	t.Run("checking a backup needs a listed key, and changes nothing", func(t *testing.T) {
		root.Post(t, settings+"/check", map[string]any{"key": "elsewhere/" + made}).Want(400, 422)
		// Files of older versions are encrypted, and only they ask for a passphrase.
		older := "e2e/kam-20250101-000000.kam-backup"
		store.put(older, []byte("KAMBK1 and a salt, then what a passphrase opens"))
		var refused struct {
			Errors []struct {
				Pointer string `json:"pointer"`
			} `json:"errors"`
		}
		root.Post(t, settings+"/check", map[string]any{"key": older}).Want(422).JSON(&refused)
		if len(refused.Errors) != 1 || refused.Errors[0].Pointer != "#/passphrase" {
			t.Errorf("an encrypted backup without a passphrase: %+v", refused)
		}
		store.put(older, []byte("KAMBK2 but damaged after that"))
		root.Post(t, settings+"/check", map[string]any{"key": older}).Want(409)
		store.put(older, nil)
		// A cut file is found without reading all of it.
		file := store.file(made)
		cut := "e2e/kam-20250101-000000.zip"
		store.put(cut, file[:len(file)-100])
		root.Post(t, settings+"/check", map[string]any{"key": cut}).Want(409)
		store.put(cut, nil)
		var check struct {
			Instance string `json:"instance"`
			SameKey  bool   `json:"sameKey"`
			Version  string `json:"version"`
			Summary  struct {
				People int `json:"people"`
			} `json:"summary"`
			Warnings []struct {
				Blocks bool `json:"blocks"`
			} `json:"warnings"`
		}
		answer := root.Post(t, settings+"/check", map[string]any{"key": made}).Want(200).JSON(&check)
		kam = check.Instance
		if !check.SameKey {
			t.Errorf("the key of this very server is not recognized: %s", answer.Body)
		}
		if check.Version != product.Version {
			t.Errorf("the version of the backup is not shown: %s", answer.Body)
		}
		if kam == "" {
			t.Errorf("no name of this Instance: %s", answer.Body)
		}
		for _, w := range check.Warnings {
			if w.Blocks {
				t.Errorf("a backup of this very kam is blocked: %s", answer.Body)
			}
		}
	})

	var board struct {
		States []struct {
			ID string `json:"id"`
		} `json:"states"`
	}
	people.Member.Get(t, project+"/board").Want(200).JSON(&board)
	if len(board.States) == 0 {
		t.Fatal("the board has no states")
	}
	var later struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, project+"/items", map[string]any{"title": "Made after the backup", "stateId": board.States[0].ID}).Want(201).JSON(&later)

	t.Run("a restore must be confirmed with the name of this kam", func(t *testing.T) {
		root.Post(t, settings+"/restore", map[string]any{"key": made, "confirm": "not the name"}).Want(400, 422)
		root.Post(t, settings+"/restore", map[string]any{"key": "elsewhere/x", "confirm": kam}).Want(400, 422)
		people.Member.Get(t, project+"/items/"+later.ID).Want(200)
	})

	t.Run("Root restores the backup, and what came after it is gone", func(t *testing.T) {
		// With one backup kept, the one made before the restore must not push out the one being restored.
		one := backupSettings(store.URL)
		one["keepCount"] = 1
		root.Post(t, settings, one).Want(204)
		root.Post(t, settings+"/restore", map[string]any{"key": made, "confirm": kam}).Want(202)
		var progress struct {
			Running bool   `json:"running"`
			Done    bool   `json:"done"`
			Error   string `json:"error"`
		}
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) {
			// Anyone may ask: after a restore, nobody may be signed in.
			anyone.Get(t, "/api/restore-status").Want(200).JSON(&progress)
			if !progress.Running {
				break
			}
			time.Sleep(300 * time.Millisecond)
		}
		if progress.Running || !progress.Done || progress.Error != "" {
			t.Fatalf("the restore: %+v", progress)
		}
		member := people.Member
		if member.Get(t, "/api/me").Status == 401 {
			member = env.SignIn(t, "member", "member@example.test")
		}
		member.Get(t, project+"/items/"+later.ID).Want(404)
		var list listed
		root.Get(t, settings+"/list").Want(200).JSON(&list)
		if len(list.Items) < 2 {
			t.Errorf("the restore didn't back up what was there first: %+v", list.Items)
		}
		if store.file(made) == nil {
			t.Error("the restore removed the backup it restored")
		}
	})

	t.Run("the restore offered at setup is refused once kam has a Root", func(t *testing.T) {
		anyone.Post(t, "/api/auth/setup/backups", map[string]any{"code": "not-the-code", "storage": storage(store.URL)}).Want(409, 429)
	})

	t.Run("a new kam restores the backup instead of starting empty, without a code", func(t *testing.T) {
		fresh := harness.Start(t, harness.Options{Configure: func(c *config.Config) { c.SecretKey = harness.OtherSecretKey }})
		setup := func(step string, more map[string]any) *harness.Response {
			body := map[string]any{"storage": storage(store.URL)}
			maps.Copy(body, more)
			return fresh.NewClient("anyone").Post(t, "/api/auth/setup"+step, body)
		}
		var found listed
		setup("/backups", nil).Want(200).JSON(&found)
		if len(found.Items) == 0 {
			t.Fatal("no backups in the storage")
		}
		choice := map[string]any{"key": made}
		// Its key is not the one of the backup, so the person has to say that the saved secrets may be lost.
		if check := setup("/check", choice).Want(200).Map(); check["sameKey"] != false {
			t.Fatalf("the check says %v", check)
		}
		if refused := setup("/restore", choice).Want(400); !strings.Contains(string(refused.Body), "KAM_SECRET_KEY") {
			t.Fatalf("the refusal doesn't name the key: %s", refused.Body)
		}
		choice["otherKey"] = true
		setup("/restore", choice).Want(202)
		deadline := time.Now().Add(60 * time.Second)
		access := ""
		for access != "closed" && time.Now().Before(deadline) {
			time.Sleep(300 * time.Millisecond)
			access, _ = fresh.NewClient("anyone").Get(t, "/api/auth/setup").Want(200).Map()["access"].(string)
		}
		if access != "closed" {
			t.Fatalf("setup is %q after the restore", access)
		}
		fresh.SignIn(t, "member", "member@example.test").Get(t, project).Want(200)
	})
}
