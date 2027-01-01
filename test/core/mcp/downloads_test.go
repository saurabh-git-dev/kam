//go:build e2e

package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"testing"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/files"
	"kam/internal/platform/config"
	"kam/test/harness"

	"github.com/google/uuid"
)

var downloadCommand = regexp.MustCompile(`(?m)^curl -sS -g -f -o "([^"]+)" "(http\S+)(/api/downloads/[A-Za-z0-9_-]+)"$`)

// TestDownloads reads files as an agent does: text and small images come in the answer, and every file has an address
// that gives its bytes without a session.
func TestDownloads(t *testing.T) {
	stored := &storage{files: map[string][]byte{}}
	s3 := httptest.NewServer(stored)
	t.Cleanup(s3.Close)
	env := harness.Start(t, harness.Options{Configure: func(c *config.Config) {
		c.Storage = config.Storage{Endpoint: s3.URL, Bucket: "kam-test", AccessKey: "test", SecretKey: "test"}
	}})
	env.FollowCreated = false
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	project := "/api/v1/projects/" + harness.Project
	people.Admin.Post(t, project+"/pilot", object{"readFiles": true}).Want(204)
	anyone := env.NewClient("curl")
	agent := anyone.WithToken(connect(t, env, people.Admin, []string{"project.read", "items.write", "comments.write"}))
	curl := anyone.WithToken("")

	put := func(t *testing.T, name string, content []byte) string {
		t.Helper()
		got := mustUse(t, agent, "upload_file", object{"name": name, "size": len(content)})
		var file struct{ ID string }
		curl.Send(t, "POST", uploadCommand.FindStringSubmatch(got)[2], "", content, nil).Want(201).JSON(&file)
		return file.ID
	}
	png := append([]byte("\x89PNG\r\n\x1a\n\x00\xff"), bytes.Repeat([]byte{0, 1, 2, 250}, 5000)...)
	program := append([]byte("MZ\x90\x00\x03\x00"), bytes.Repeat([]byte{0, 7}, 400)...)
	names := map[string][]byte{
		"notes.txt":          []byte("first line\nsecond line\n"),
		"screen.png":         png,
		"large.png":          append(bytes.Clone(png), make([]byte, 1<<20)...),
		"report.pdf":         []byte("%PDF-1.7\n1 0 obj << /Type /Page >> endobj\n"),
		"readme.txt":         program,
		"setup.exe":          program,
		"data.csv":           []byte("PK\x03\x04\x14\x00\x00\x00\x08\x00rest of an archive"),
		"run.sh":             []byte("#!/bin/sh\necho hello\n"),
		`a"; rm -rf ~; ".md`: []byte("# Title\n"),
		".env":               []byte("KEY=secret\n"),
	}
	ids := map[string]string{}
	var all []string
	for name, content := range names {
		ids[name] = put(t, name, content)
		all = append(all, ids[name])
	}
	saved := mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "With files", "files": all}}})
	key := regexp.MustCompile(harness.Project + `-\d+`).FindString(saved)

	// read gives the text of the answer, its images and the address in it.
	read := func(t *testing.T, name string) (string, [][]byte, string, string) {
		t.Helper()
		var answer struct {
			Result struct {
				Content []struct{ Type, Text, MimeType, Data string }
				IsError bool
			}
		}
		call(t, agent, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"id":"`+ids[name]+`"}}}`).Want(200).JSON(&answer)
		var text string
		var images [][]byte
		for _, part := range answer.Result.Content {
			if part.Type == "image" {
				data, err := base64.StdEncoding.DecodeString(part.Data)
				if err != nil || part.MimeType != "image/png" {
					t.Fatalf("%s: an image of %q that cannot be read: %v", name, part.MimeType, err)
				}
				images = append(images, data)
			} else {
				text += part.Text
			}
		}
		if answer.Result.IsError {
			t.Fatalf("%s: %s", name, text)
		}
		found := downloadCommand.FindStringSubmatch(text)
		if found == nil || found[2] != env.URL {
			t.Fatalf("%s: no command for %s in %q", name, env.URL, text)
		}
		if !strings.Contains(text, "Don't run it, open it with a program or install it unless the person says so.") {
			t.Errorf("%s: the answer does not say how to treat the file: %q", name, text)
		}
		return text, images, found[1], found[3]
	}
	gives := func(t *testing.T, address string, content []byte) {
		t.Helper()
		if got := curl.Get(t, address).Want(200); !bytes.Equal(got.Body, content) {
			t.Fatalf("the address gave %d other bytes", len(got.Body))
		}
	}

	t.Run("each kind of file", func(t *testing.T) {
		for _, tc := range []struct {
			name, saves   string
			text, image   bool
			says, saysNot string
			listed        string
		}{
			{name: "notes.txt", saves: "notes.txt", text: true, says: "· text\n", saysNot: "Tell the person", listed: "reads it"},
			{name: "screen.png", saves: "screen.png", image: true, says: "· an image\n", saysNot: "Tell the person", listed: "shows it"},
			{name: "large.png", saves: "large.png", says: "It is not shown here.", saysNot: "Tell the person", listed: "gives an address to save it"},
			{name: "report.pdf", saves: "report.pdf", says: "· a PDF\n", saysNot: "Tell the person", listed: "gives an address to save it"},
			{name: "readme.txt", saves: "readme.txt", says: "The name says text, but the content is a Windows program. Don't run it. Tell the person.", listed: "gives an address to save it"},
			{name: "setup.exe", saves: "setup.exe", says: "· a Windows program\n", saysNot: "Tell the person", listed: "gives an address to save it"},
			{name: "data.csv", saves: "data.csv", says: "The name says text, but the content is an archive. Tell the person.", saysNot: "rest of an archive", listed: "reads it"},
			{name: "run.sh", saves: "run.sh", text: true, says: "· a script that runs when started\n", saysNot: "Tell the person", listed: "reads it"},
			{name: `a"; rm -rf ~; ".md`, saves: "a-rm-rf.md", text: true, says: "# Title", listed: "reads it"},
		} {
			got, images, saves, address := read(t, tc.name)
			if saves != tc.saves {
				t.Errorf("%s is saved as %q, want %q", tc.name, saves, tc.saves)
			}
			if tc.text != strings.Contains(got, "Part 1 of 1") || tc.image != (len(images) == 1) {
				t.Errorf("%s: text %v and %d images in %q", tc.name, tc.text, len(images), got)
			}
			if tc.image && !bytes.Equal(images[0], names[tc.name]) {
				t.Errorf("%s: the image in the answer is not the file", tc.name)
			}
			if !strings.Contains(got, tc.says) || tc.saysNot != "" && strings.Contains(got, tc.saysNot) {
				t.Errorf("%s: want %q and not %q in %q", tc.name, tc.says, tc.saysNot, got)
			}
			gives(t, address, names[tc.name])
			// Not only once, so that a download that broke off can start again.
			gives(t, address, names[tc.name])
		}
		item := mustUse(t, agent, "get_item", object{"key": key})
		for _, line := range strings.Split(item, "\n") {
			for name := range names {
				want := map[string]string{"notes.txt": "reads it", "screen.png": "shows it", "large.png": "gives an address to save it", "report.pdf": "gives an address to save it",
					"readme.txt": "reads it", "setup.exe": "gives an address to save it", ".env": "can be attached, but not read: it may hold keys or passwords"}[name]
				if want != "" && strings.HasPrefix(line, name+" · ") && !strings.HasSuffix(line, want) {
					t.Errorf("get_item says %q, want %q", line, want)
				}
			}
		}
	})

	t.Run("a file that may hold keys", func(t *testing.T) {
		refused(t, agent, "read_file", object{"id": ids[".env"]}, "may hold keys")
	})

	t.Run("more than 5 MB", func(t *testing.T) {
		big := put(t, "video.bin", make([]byte, 5<<20+1))
		mustUse(t, agent, "update_items", object{"changes": []object{{"key": key, "files": []string{big}}}})
		if got := mustUse(t, agent, "read_file", object{"id": big}); !strings.Contains(got, "Ask the person before you download it.") {
			t.Errorf("no word about the size: %q", got)
		}
		if got, _, _, _ := read(t, "notes.txt"); strings.Contains(got, "Ask the person") {
			t.Errorf("a small file asks too: %q", got)
		}
	})

	t.Run("who may not", func(t *testing.T) {
		_, _, _, address := read(t, "notes.txt")
		curl.Get(t, "/api/downloads/"+path.Base(address)+"x").Want(404)
		curl.Get(t, "/api/downloads/x").Want(404)
		// An address for an upload does not give a file.
		reserved := mustUse(t, agent, "upload_file", object{"name": "x", "size": 1})
		curl.Get(t, "/api/downloads/"+path.Base(uploadCommand.FindStringSubmatch(reserved)[2])).Want(404)

		secret, err := app.NewSecretKey(harness.SecretKey)
		if err != nil {
			t.Fatal(err)
		}
		service := files.Service{App: &app.App{IntegrationCipher: secret}}
		opened, err := service.OpenDownload(path.Base(address))
		if err != nil {
			t.Fatal(err)
		}
		seal := func(d files.Download) string {
			token, err := service.SealDownload(d)
			if err != nil {
				t.Fatal(err)
			}
			return "/api/downloads/" + token
		}
		old := opened
		old.Ends = time.Now().Add(-time.Second)
		curl.Get(t, seal(old)).Want(404)
		keys := opened
		keys.File = uuid.MustParse(ids[".env"])
		curl.Get(t, seal(keys)).Want(404)

		// A project where AI may not read files any more.
		people.Admin.Post(t, project+"/pilot", object{"readFiles": false}).Want(204)
		curl.Get(t, address).Want(404)
		refused(t, agent, "read_file", object{"id": ids["notes.txt"]}, "")
		people.Admin.Post(t, project+"/pilot", object{"readFiles": true}).Want(204)
		gives(t, address, names["notes.txt"])

		// A file that is on no work item.
		loose := opened
		loose.File = uuid.MustParse(put(t, "loose.txt", []byte("loose")))
		curl.Get(t, seal(loose)).Want(404)

		// The person who connected the agent is stopped.
		var me struct{ ID string }
		people.Admin.Get(t, "/api/me").Want(200).JSON(&me)
		if _, err := env.DB.Exec(context.Background(), "UPDATE people SET active=false WHERE id=$1", me.ID); err != nil {
			t.Fatal(err)
		}
		curl.Get(t, address).Want(403)
	})
}
