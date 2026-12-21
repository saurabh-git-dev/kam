//go:build e2e

package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/files"
	"kam/internal/platform/config"
	"kam/test/harness"

	"github.com/google/uuid"
)

// storage keeps the files that kam stores in memory, as S3 would.
type storage struct {
	sync.Mutex
	files map[string][]byte
	fails bool
}

func (s *storage) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(req.Body)
	s.Lock()
	defer s.Unlock()
	key := path.Base(req.URL.Path)
	stored, ok := s.files[key]
	switch {
	case s.fails:
		w.WriteHeader(http.StatusForbidden)
	case req.Method == http.MethodPut:
		s.files[key] = body
	case req.Method == http.MethodDelete:
		delete(s.files, key)
		w.WriteHeader(http.StatusNoContent)
	case !ok:
		w.WriteHeader(http.StatusNotFound)
	default:
		_, _ = w.Write(stored)
	}
}

func (s *storage) count() int {
	s.Lock()
	defer s.Unlock()
	return len(s.files)
}

func use(t *testing.T, agent *harness.Client, tool string, input any) (string, bool) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": input}})
	if err != nil {
		t.Fatal(err)
	}
	return text(t, call(t, agent, string(body)))
}

func mustUse(t *testing.T, agent *harness.Client, tool string, input any) string {
	t.Helper()
	got, failed := use(t, agent, tool, input)
	if failed {
		t.Fatalf("%s: %s", tool, got)
	}
	return got
}

func refused(t *testing.T, agent *harness.Client, tool string, input any, want string) {
	t.Helper()
	if got, failed := use(t, agent, tool, input); !failed || !strings.Contains(got, want) {
		t.Fatalf("%s: got %q, want a refusal with %q", tool, got, want)
	}
}

var uploadCommand = regexp.MustCompile(`(?m)^curl .* "(http\S+)(/api/uploads/[A-Za-z0-9_-]+)"$`)

type object = map[string]any

// TestUploads sends files as an agent does: it asks for an address, sends the bytes there without a session, and puts
// the ID on work.
func TestUploads(t *testing.T) {
	stored := &storage{files: map[string][]byte{}}
	s3 := httptest.NewServer(stored)
	t.Cleanup(s3.Close)
	env := harness.Start(t, harness.Options{Configure: func(c *config.Config) {
		c.Storage = config.Storage{Endpoint: s3.URL, Bucket: "kam-test", AccessKey: "test", SecretKey: "test"}
	}})
	// Whoever sends the bytes has no session, so it cannot read what it made.
	env.FollowCreated = false
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	anyone := env.NewClient("curl")
	agent := anyone.WithToken(connect(t, env, people.Admin, []string{"project.read", "items.write", "comments.write"}))
	curl := anyone.WithToken("")

	reserve := func(t *testing.T, name string, size int) string {
		t.Helper()
		got := mustUse(t, agent, "upload_file", object{"name": name, "size": size})
		found := uploadCommand.FindStringSubmatch(got)
		if found == nil || found[1] != env.URL {
			t.Fatalf("no command for %s in %q", env.URL, got)
		}
		return found[2]
	}
	upload := func(t *testing.T, name string, content []byte) string {
		t.Helper()
		var file struct{ ID string }
		curl.Send(t, "POST", reserve(t, name, len(content)), "", content, nil).Want(201).JSON(&file)
		return file.ID
	}
	exec := func(t *testing.T, sql string, args ...any) {
		t.Helper()
		if _, err := env.DB.Exec(context.Background(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	shows := func(t *testing.T, id string, content []byte) {
		t.Helper()
		if got := people.Viewer.Get(t, "/api/v1/files/"+id).Want(200); !bytes.Equal(got.Body, content) {
			t.Fatalf("%s has %d other bytes", id, len(got.Body))
		}
	}
	png := append([]byte("\x89PNG\r\n\x1a\n\x00\xff"), bytes.Repeat([]byte{0, 1, 2, 250}, 5000)...)
	key := ""
	secret, err := app.NewSecretKey(harness.SecretKey)
	if err != nil {
		t.Fatal(err)
	}
	service := files.Service{App: &app.App{IntegrationCipher: secret}}
	seal := func(u files.Upload) string {
		token, err := service.SealUpload(u)
		if err != nil {
			t.Fatal(err)
		}
		return "/api/uploads/" + token
	}
	// grant is the access of the agent, as its own address has it.
	grant := func(t *testing.T) uuid.UUID {
		t.Helper()
		opened, err := service.OpenUpload(path.Base(reserve(t, "x", 1)))
		if err != nil {
			t.Fatal(err)
		}
		return opened.Grant
	}

	t.Run("a new item, an existing one and a comment", func(t *testing.T) {
		id := upload(t, "Screen [1].png", png)
		people.Viewer.Get(t, "/api/v1/files/"+id).Want(404)
		people.Admin.Get(t, "/api/v1/files/"+id).Want(200)
		before := stored.count()
		saved := mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "With a file", "files": []string{id}}}})
		key = regexp.MustCompile(harness.Project + `-\d+`).FindString(saved)
		shows(t, id, png)
		if stored.count() != before {
			t.Error("attaching an uploaded file made a second copy of it")
		}
		if got := mustUse(t, agent, "get_item", object{"key": key}); !strings.Contains(got, "Screen [1].png") {
			t.Errorf("the item does not list the file: %s", got)
		}

		second := upload(t, "notes.txt", []byte("notes"))
		mustUse(t, agent, "update_items", object{"changes": []object{{"key": key, "files": []string{second}}}})
		shows(t, second, []byte("notes"))

		third := upload(t, "log.txt", png)
		mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "See it", "files": []string{third}})
		shows(t, third, png)
		var item string
		if err := env.DB.QueryRow(context.Background(), "SELECT id::text FROM work_items ORDER BY number DESC LIMIT 1").Scan(&item); err != nil {
			t.Fatal(err)
		}
		var comments struct {
			Comments []struct{ Files []struct{ ID, Type string } }
		}
		people.Viewer.Get(t, "/api/v1/projects/"+harness.Project+"/items/"+item+"/comments").Want(200).JSON(&comments)
		if len(comments.Comments) != 1 || len(comments.Comments[0].Files) != 1 || comments.Comments[0].Files[0].ID != third || comments.Comments[0].Files[0].Type != "image/png" {
			t.Errorf("the comment does not have the file, or not what its bytes say it is: %+v", comments)
		}

		// A file that is on work already is attached as a copy, as before.
		before = stored.count()
		mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "The same file", "files": []string{id}}}})
		if stored.count() != before+1 {
			t.Error("a file of another item was not copied")
		}
	})

	t.Run("in the text of a comment and a description, and next to it", func(t *testing.T) {
		inside, below, described := upload(t, "inside.png", png), upload(t, "below.txt", []byte("below")), upload(t, "described.png", png)
		mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "Before\n\n![inside.png](file:" + inside + ")\n\nafter", "files": []string{below}})
		shows(t, inside, png)
		shows(t, below, []byte("below"))
		started, beside := upload(t, "started.png", png), upload(t, "beside.txt", []byte("beside"))
		mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "All at once", "description": "See ![started.png](file:" + started + ")", "files": []string{beside}}}})
		shows(t, started, png)
		shows(t, beside, []byte("beside"))
		mustUse(t, agent, "update_items", object{"changes": []object{{"key": key, "description": "See ![described.png](file:" + described + ")"}}})
		shows(t, described, png)
		var item string
		if err := env.DB.QueryRow(context.Background(), "SELECT item_id::text FROM item_attachments WHERE id=$1", inside).Scan(&item); err != nil {
			t.Fatal(err)
		}
		var comments struct {
			Comments []struct {
				Body  string
				Files []struct{ ID string }
			}
		}
		people.Viewer.Get(t, "/api/v1/projects/"+harness.Project+"/items/"+item+"/comments").Want(200).JSON(&comments)
		newest := comments.Comments[len(comments.Comments)-1]
		if !strings.Contains(newest.Body, "](file:"+inside+")") || len(newest.Files) != 1 || newest.Files[0].ID != below {
			t.Errorf("%+v", newest)
		}
		// An agent reads such a file as [File: name], so writing that back would lose it.
		refused(t, agent, "update_items", object{"changes": []object{{"key": key, "description": "Now see [File: described.png]"}}}, "has files")
	})

	t.Run("an address works once", func(t *testing.T) {
		address := reserve(t, "once.txt", 3)
		curl.Send(t, "POST", address, "", []byte("one"), nil).Want(201)
		if got := curl.Send(t, "POST", address, "", []byte("two"), nil).Want(404); !strings.Contains(string(got.Body), "used already") {
			t.Errorf("%s", got.Body)
		}
	})

	t.Run("of many sends at once, one is kept", func(t *testing.T) {
		address, before := env.URL+reserve(t, "race.bin", len(png)), stored.count()
		answers := make(chan int, 8)
		for range cap(answers) {
			go func() {
				answer, err := http.Post(address, "", bytes.NewReader(png))
				if err != nil {
					answers <- 0
					return
				}
				answer.Body.Close()
				answers <- answer.StatusCode
			}()
		}
		counts := map[int]int{}
		for range cap(answers) {
			counts[<-answers]++
		}
		if counts[201] != 1 || counts[404] != cap(answers)-1 || stored.count() != before+1 {
			t.Errorf("answers %v, and %d files more in storage", counts, stored.count()-before)
		}
	})

	t.Run("another size is refused, and the right file can still be sent", func(t *testing.T) {
		address, before := reserve(t, "five.txt", 5), stored.count()
		for _, wrong := range []string{"", "1234", "123456"} {
			got := curl.Send(t, "POST", address, "", []byte(wrong), nil).Want(400)
			if !strings.Contains(string(got.Body), "exactly 5 bytes") {
				t.Errorf("%q: %s", wrong, got.Body)
			}
			// Without a length in the header, only the bytes can tell.
			answer, err := http.Post(env.URL+address, "", io.MultiReader(strings.NewReader(wrong)))
			if err != nil {
				t.Fatal(err)
			}
			answer.Body.Close()
			if answer.StatusCode != 400 {
				t.Errorf("%q without a length: %d", wrong, answer.StatusCode)
			}
		}
		cut, err := net.Dial("tcp", strings.TrimPrefix(env.URL, "http://"))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(cut, "POST "+address+" HTTP/1.1\r\nHost: kam\r\nContent-Length: 5\r\n\r\n123")
		_ = cut.(*net.TCPConn).CloseWrite()
		if answer, _ := io.ReadAll(cut); !strings.HasPrefix(string(answer), "HTTP/1.1 400") {
			t.Errorf("a cut send: %.80s", answer)
		}
		cut.Close()
		if stored.count() != before {
			t.Error("a refused send left a file in storage")
		}
		curl.Send(t, "POST", address, "", []byte("12345"), nil).Want(201)
	})

	t.Run("too old", func(t *testing.T) {
		first := seal(files.Upload{Grant: grant(t), File: uuid.New(), Name: "late.txt", Size: 4, Ends: time.Now().Add(-time.Second)})
		curl.Send(t, "POST", first, "", []byte("late"), nil).Want(404)
	})

	t.Run("an address that was changed or made up", func(t *testing.T) {
		address, before := reserve(t, "mine.txt", 4), stored.count()
		token := path.Base(address)
		middle := len(token) / 2
		other := byte('A')
		if token[middle] == other {
			other = 'B'
		}
		for _, wrong := range []string{token[:middle] + string(other) + token[middle+1:], token[:middle], token + "AAAA", strings.Repeat("a", 43), "a", "%20"} {
			curl.Send(t, "POST", "/api/uploads/"+wrong, "", []byte("mine"), nil).Want(404)
		}
		// Sealed with the key itself, as saved secrets are, and not with the one for addresses.
		plain, _ := json.Marshal(files.Upload{Grant: grant(t), File: uuid.New(), Name: "x.txt", Size: 4, Ends: time.Now().Add(time.Minute)})
		direct := base64.RawURLEncoding.EncodeToString(secret.Seal(nil, nil, plain, nil))
		curl.Send(t, "POST", "/api/uploads/"+direct, "", []byte("mine"), nil).Want(404)
		if stored.count() != before {
			t.Error("a refused send left a file in storage")
		}
		curl.Send(t, "POST", address, "", []byte("mine"), nil).Want(201)
	})

	t.Run("after the storage failed, the address still works", func(t *testing.T) {
		address := reserve(t, "again.txt", 5)
		stored.Lock()
		stored.fails = true
		stored.Unlock()
		curl.Send(t, "POST", address, "", []byte("again"), nil).Want(502)
		stored.Lock()
		stored.fails = false
		stored.Unlock()
		curl.Send(t, "POST", address, "", []byte("again"), nil).Want(201)
	})

	t.Run("the answer says how to use the file", func(t *testing.T) {
		got := mustUse(t, agent, "upload_file", object{"name": "a.png", "size": 1})
		if !strings.Contains(got, "in files of") || !strings.Contains(got, "![name](file:ID)") {
			t.Error(got)
		}
	})

	t.Run("what the tool refuses", func(t *testing.T) {
		refused(t, agent, "upload_file", object{"name": "../etc/passwd", "size": 1}, "without folders")
		refused(t, agent, "upload_file", object{"name": "big.iso", "size": 200_000_001}, "up to 200 MB")
		refused(t, agent, "upload_file", object{"name": "x.txt"}, "exact size")
		refused(t, agent, "upload_file", object{"name": "x.txt", "size": -1}, "exact size")
	})

	t.Run("nobody uses another person's file", func(t *testing.T) {
		var theirs struct{ ID string }
		people.Member.Send(t, "POST", "/api/v1/files?name=private.txt", "application/octet-stream", []byte("private"), nil).Want(201).JSON(&theirs)
		for _, files := range [][]string{{theirs.ID}, {upload(t, "mine.txt", []byte("mine")), theirs.ID}} {
			refused(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Stolen", "files": files}}}, "Not found")
			refused(t, agent, "update_items", object{"changes": []object{{"key": key, "files": files}}}, "Not found")
			refused(t, agent, "comment_on_item", object{"key": key, "comment": "Stolen", "files": files}, "Not found")
		}
		people.Viewer.Get(t, "/api/v1/files/"+theirs.ID).Want(404)
		people.Admin.Get(t, "/api/v1/files/"+theirs.ID).Want(404)
	})

	t.Run("an app without the right", func(t *testing.T) {
		request := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"upload_file","arguments":{"name":"x.txt","size":1}}}`
		for _, rights := range [][]string{{"project.read"}, {"project.read", "comments.write"}} {
			limited := anyone.WithToken(connect(t, env, people.Admin, rights))
			for _, one := range tools(t, limited) {
				if one.Name == "upload_file" {
					t.Errorf("%v offers upload_file", rights)
				}
			}
			got := call(t, limited, request).Want(200)
			if errorCode(t, got) != -32602 || !strings.Contains(string(got.Body), "This connection may not do that") {
				t.Errorf("%v: %s", rights, got.Body)
			}
			if len(rights) > 1 {
				refused(t, limited, "comment_on_item", object{"key": key, "comment": "Hi", "files": []string{upload(t, "own.txt", []byte("own"))}}, "not attach files")
				mustUse(t, limited, "comment_on_item", object{"key": key, "comment": "Hi"})
			}
		}
	})

	t.Run("a file that nothing uses goes after a day", func(t *testing.T) {
		id := upload(t, "unused.txt", []byte("unused"))
		exec(t, "UPDATE files SET created_at=now()-interval '25 hours' WHERE id=$1", id)
		for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(200 * time.Millisecond) {
			var left int
			if err := env.DB.QueryRow(context.Background(), "SELECT count(*) FROM files WHERE id=$1", id).Scan(&left); err != nil {
				t.Fatal(err)
			}
			stored.Lock()
			_, kept := stored.files[id]
			stored.Unlock()
			if left == 0 && !kept {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%d rows left, bytes kept: %v", left, kept)
			}
		}
	})

	t.Run("losing the right, MCP or the app ends what was asked for", func(t *testing.T) {
		first, second := reserve(t, "a.txt", 1), reserve(t, "b.txt", 1)
		app := "/api/connected-apps/" + grant(t).String()
		people.Admin.Post(t, app, object{"rights": []string{"project.read"}}).Want(204)
		if got := curl.Send(t, "POST", first, "", []byte("a"), nil).Want(403); !strings.Contains(string(got.Body), "may not attach files any more") {
			t.Errorf("%s", got.Body)
		}
		people.Admin.Post(t, app, object{"rights": []string{"project.read", "items.write"}}).Want(204)
		exec(t, "UPDATE instance_settings SET mcp=false")
		curl.Send(t, "POST", first, "", []byte("a"), nil).Want(403)
		exec(t, "UPDATE instance_settings SET mcp=true")
		curl.Send(t, "POST", first, "", []byte("a"), nil).Want(201)
		people.Admin.Post(t, app+"/remove", nil).Want(204)
		curl.Send(t, "POST", second, "", []byte("b"), nil).Want(403)
	})

	t.Run("a person who was deactivated", func(t *testing.T) {
		agent = anyone.WithToken(connect(t, env, people.Admin, []string{"project.read", "items.write"}))
		address := reserve(t, "c.txt", 1)
		var me struct{ ID string }
		people.Admin.Get(t, "/api/me").Want(200).JSON(&me)
		// By hand, so that the app's access stays and only the person counts.
		exec(t, "UPDATE people SET active=false WHERE id=$1", me.ID)
		curl.Send(t, "POST", address, "", []byte("c"), nil).Want(403)
		exec(t, "UPDATE people SET active=true WHERE id=$1", me.ID)
		people.Owner.Post(t, "/api/settings/people/"+me.ID+"/deactivate", object{}).Want(200)
		curl.Send(t, "POST", address, "", []byte("c"), nil).Want(403)
	})
}

func TestUploadsWithoutStorage(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	agent := env.NewClient("agent").WithToken(connect(t, env, people.Admin, []string{"project.read", "items.write"}))
	refused(t, agent, "upload_file", object{"name": "x.txt", "size": 1}, "no file storage")
}
