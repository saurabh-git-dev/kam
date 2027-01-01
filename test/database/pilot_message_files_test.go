package database

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
	"kam/internal/core/pilot"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/services"

	"github.com/google/uuid"
)

// placeFile is a file at the fake place. open holds its content back until it is closed.
type placeFile struct {
	content          io.Reader
	gone, notAllowed bool
	err              error
	open             chan struct{}
}

// placeFiles are the files of the fake place by their keys, with how often each was asked for.
type placeFiles struct {
	sync.Mutex
	files map[string]placeFile
	asked map[string]int
}

func (p *placeFiles) set(key string, file placeFile) {
	p.Lock()
	defer p.Unlock()
	p.files[key] = file
}

func (p *placeFiles) askedFor(key string) int {
	p.Lock()
	defer p.Unlock()
	return p.asked[key]
}

func (p *placeFiles) File(ctx context.Context, _ json.RawMessage, key string) (pilotpoint.FileContent, error) {
	p.Lock()
	p.asked[key]++
	file := p.files[key]
	p.Unlock()
	if file.open != nil {
		select {
		case <-file.open:
		case <-ctx.Done():
			return pilotpoint.FileContent{}, ctx.Err()
		}
	}
	if file.content == nil {
		return pilotpoint.FileContent{Gone: file.gone, NotAllowed: file.notAllowed}, file.err
	}
	return pilotpoint.FileContent{Content: io.NopCloser(file.content)}, nil
}

var (
	filePlace      sync.Once
	filePlacePosts = make(chan pilotpoint.Post, 20)
	filePlaceFiles = &placeFiles{files: map[string]placeFile{}, asked: map[string]int{}}
)

// testPilotMessageFiles sends files with messages from a place outside kam: those Pilot can read are fetched when an
// answer takes the message, any other only for a step that attaches it, and each that is left out says why.
func testPilotMessageFiles(t *testing.T, s suggestionTest, stored *testStorage, script func(...string), sent func() []string) {
	filePlace.Do(func() {
		pilotpoint.Surfaces.Implement("fileplace", pilotpoint.Surface{Label: "File place", Shows: pilotpoint.Shows{Buttons: true, Markup: "markdown"},
			File: func(*provider.Plug) func(context.Context, json.RawMessage, string) (pilotpoint.FileContent, error) {
				return filePlaceFiles.File
			},
			Post: func(*provider.Plug) func(context.Context, pilotpoint.Post) (json.RawMessage, error) {
				return func(_ context.Context, post pilotpoint.Post) (json.RawMessage, error) {
					filePlacePosts <- post
					return nil, nil
				}
			}})
	})
	ctx, place := t.Context(), filePlaceFiles
	service := services.New(&s.server).Pilot
	service.Fetches = pilot.NewFileFetches(20 * time.Second)
	mode := func(to string) { s.call("owner", "POST", "/projects/TST/pilot", `{"mode":"`+to+`"}`, 204) }
	mode("propose")
	posted := func() pilotpoint.Post {
		t.Helper()
		select {
		case post := <-filePlacePosts:
			return post
		case <-time.After(10 * time.Second):
			t.Fatal("nothing was posted")
		}
		return pilotpoint.Post{}
	}
	ask := func(text string, files ...pilotpoint.File) pilotpoint.Post {
		t.Helper()
		run, err := service.Ask(ctx, pilotpoint.Message{Asker: pilotpoint.Asker{ID: s.owner, Name: "Casey"}, Text: text, Surface: "fileplace", PlaceKey: "files",
			Origin: json.RawMessage(`{}`), Ongoing: true, Files: files})
		if err != nil {
			t.Fatal(err)
		}
		run(ctx)
		return posted()
	}
	listed := func(text string) map[string]engine.MessageFile {
		t.Helper()
		var raw []byte
		if err := s.db.QueryRow(ctx, "SELECT files FROM pilot_messages WHERE text=$1", text).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var list []engine.MessageFile
		if err := json.Unmarshal(raw, &list); err != nil {
			t.Fatal(err)
		}
		byName := map[string]engine.MessageFile{}
		for _, file := range list {
			byName[file.Name] = file
		}
		return byName
	}
	until := func(what string, done func() bool) {
		t.Helper()
		for range 200 {
			if done() {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("it never came to this: " + what)
	}
	isStored := func(id string) bool { return s.number("SELECT count(*) FROM files WHERE id=$1::uuid", id) == 1 }
	attachedTo := func(id string) int64 {
		return s.number("SELECT count(*) FROM item_attachments WHERE id=$1::uuid AND deleted_at IS NULL", id)
	}
	last := func() string { all := sent(); return all[len(all)-1] }
	again := func(text string) {
		t.Helper()
		s.exec("UPDATE pilot_messages SET state='held' WHERE text=$1", text)
		script(scripted("end_turn", block{"text", "Again.", ""}))
		run, err := service.RunAgain(ctx, s.owner, sessionOf(t, s, text))
		if err != nil {
			t.Fatal(err)
		}
		run(ctx)
		posted()
	}

	picture := "\x89PNG\r\n\x1a\n" + strings.Repeat("q", 40)
	video := "\x00\x00\x00\x18ftypmp42" + strings.Repeat("v", 60)
	place.set("shot", placeFile{content: strings.NewReader(picture)})
	place.set("log", placeFile{content: strings.NewReader("the export broke at step 7")})
	place.set("keys", placeFile{content: strings.NewReader("password=hunter2hunter2")})
	videoOpen := make(chan struct{})
	place.set("video", placeFile{content: strings.NewReader(video), open: videoOpen})
	place.set("lost", placeFile{gone: true})
	place.set("closed", placeFile{notAllowed: true})
	place.set("down", placeFile{err: errors.New("the place is down")})
	script(scripted("end_turn", block{"text", "Got them.", ""}))
	ask("look at these", pilotpoint.File{Key: "shot", Name: "image.png", MediaType: "image/png", Size: 48},
		pilotpoint.File{Key: "log", Name: "error.log", MediaType: "text/plain", Size: 26},
		pilotpoint.File{Key: "keys", Name: "notes.txt", MediaType: "text/plain", Size: 23},
		pilotpoint.File{Key: "video", Name: "demo.mp4", MediaType: "video/mp4", Size: 38 << 20},
		pilotpoint.File{Key: "zip", Name: "build.zip", MediaType: "application/zip", Size: 120_000_000},
		pilotpoint.File{Key: "gone", Name: "old.pdf", MediaType: "application/pdf", Size: 10, Gone: true},
		pilotpoint.File{Key: "lost", Name: "lost.png", MediaType: "image/png", Size: 10},
		pilotpoint.File{Key: "closed", Name: "closed.png", MediaType: "image/png", Size: 10},
		pilotpoint.File{Key: "down", Name: "down.png", MediaType: "image/png", Size: 10})
	s.check(last(), true, "sent these files with the message in File place", "image.png · image/png · 48 bytes · read_file shows it",
		"demo.mp4 · video/mp4 · 38.0 MB · can be attached, but not read", "build.zip · application/zip · 114.4 MB · too large to attach here (100 MB at most), tell the person",
		"old.pdf · application/pdf · 10 bytes · not available in File place any more, tell the person")
	files := listed("look at these")
	shot, video1, log := files["image.png"].ID, files["demo.mp4"].ID, files["error.log"].ID
	until("the files Pilot can read are stored", func() bool { return isStored(shot) && isStored(log) })
	for name, left := range map[string]string{"notes.txt": "secret", "build.zip": "too_large", "old.pdf": "gone", "lost.png": "gone", "closed.png": "not_allowed", "down.png": "failed",
		"image.png": "", "error.log": "", "demo.mp4": ""} {
		until(name+" is left out as "+left, func() bool { return listed("look at these")[name].Left == left })
	}
	if files["build.zip"].ID != "" || files["old.pdf"].ID != "" || place.askedFor("zip")+place.askedFor("gone")+place.askedFor("video") != 0 {
		t.Fatalf("a file nobody can use yet was fetched: %+v", files)
	}
	if n := s.number("SELECT count(*) FROM pilot_session_files WHERE id IN ($1::uuid,$2::uuid)", shot, log); n != 2 {
		t.Fatalf("%d of the files Pilot can read belong to the session", n)
	}

	// The session's page lists them, and says which kam does not have. Nobody else opens them.
	page := "/pilot/sessions/" + sessionOf(t, s, "look at these").String()
	s.check(s.call("owner", "GET", page, "", 200), true, `{"id":"`+shot+`","name":"image.png","mediaType":"image/png","size":48}`,
		`{"id":"`+video1+`","name":"demo.mp4","mediaType":"video/mp4","size":39845888,"missing":true}`, `"name":"build.zip","mediaType":"application/zip","size":120000000,"missing":true`)
	s.call("owner", "GET", page+"/files/"+video1, "", 404)
	s.check(s.call("owner", "GET", page+"/files/"+shot, "", 200), true, "qqqq")
	s.call("member", "GET", page+"/files/"+shot, "", 404)

	// read_file shows the picture and reads the text. A file that can only be attached is not fetched to be read.
	script(scripted("tool_use", block{"tool", "read_file", `{"id":"` + shot + `"}`}), scripted("tool_use", block{"tool", "read_file", `{"id":"` + log + `"}`}),
		scripted("tool_use", block{"tool", "read_file", `{"id":"` + video1 + `"}`}), scripted("end_turn", block{"text", "Step 7.", ""}))
	ask("what is in them?")
	s.check(last(), true, `"media_type":"image/png"`, "the export broke at step 7", "can be attached, but not read")
	if place.askedFor("video") != 0 {
		t.Fatal("a file that can't be read was fetched to read it")
	}

	// A step that names the video starts to fetch it. Apply before it is there says so, and attaches it after that:
	// the video itself, and a copy of the picture.
	script(scripted("tool_use", block{"tool", "suggest_changes", `{"changes":[{"key":"TST-1","comment":"With files","files":["` + shot + `","` + video1 + `"]}]}`}), scripted("end_turn"))
	post := ask("comment with them on TST-1")
	if len(post.Answer.Plan) != 1 || post.Answer.Plan[0].State != "open" || !strings.Contains(post.Answer.Plan[0].Details, "demo.mp4") {
		t.Fatalf("the step should list the files: %+v", post.Answer.Plan)
	}
	press := func(post pilotpoint.Post, how string) pilotpoint.Decided {
		t.Helper()
		decided, err := service.Decide(ctx, s.owner, pilotpoint.Pressed{Session: post.Session, Step: post.Answer.Plan[0].ID, Press: how})
		if err != nil {
			t.Fatal(err)
		}
		return decided
	}
	if decided := press(post, "apply"); !strings.Contains(decided.Problem, "still being fetched from File place") || decided.Plan[0].State != "open" {
		t.Fatalf("Apply should say that a file is on its way: %+v", decided)
	}
	close(videoOpen)
	until("the video is stored", func() bool { return isStored(video1) })
	s.check(s.call("owner", "GET", page+"/files/"+video1, "", 200), true, "vvvv")
	s.call("member", "GET", page+"/files/"+video1, "", 404)
	attachments := s.number("SELECT count(*) FROM item_attachments WHERE deleted_at IS NULL")
	if decided := press(post, "apply"); decided.Problem != "" || decided.Plan[0].State != "applied" {
		t.Fatalf("Apply did not attach: %+v", decided)
	}
	if attachedTo(video1) != 1 || attachedTo(shot) != 0 || s.number("SELECT count(*) FROM item_attachments WHERE deleted_at IS NULL") != attachments+2 {
		t.Fatal("the video should be attached itself, and the picture as a copy")
	}
	if bytes := stored.all()[video1]; bytes != video || place.askedFor("video") != 1 {
		t.Fatalf("the video was fetched %d times", place.askedFor("video"))
	}
	if decided := press(post, "undo"); decided.Plan[0].State != "undone" || s.number("SELECT count(*) FROM item_attachments WHERE deleted_at IS NULL") != attachments {
		t.Fatalf("Undo did not take the files back: %+v", decided)
	}

	// Run again fetches only what is missing, under the same ID: what failed, and what a restart lost.
	place.set("down", placeFile{content: strings.NewReader(picture)})
	place.set("log", placeFile{content: strings.NewReader("the export broke at step 7")})
	s.exec("DELETE FROM pilot_session_files WHERE id=$1::uuid", log)
	s.exec("DELETE FROM files WHERE id=$1::uuid", log)
	service.Fetches = pilot.NewFileFetches(20 * time.Second)
	again("look at these")
	down := listed("look at these")["down.png"]
	until("the missing files are stored", func() bool { return isStored(log) && isStored(down.ID) })
	if now := listed("look at these"); now["error.log"].ID != log || now["image.png"].ID != shot || down.ID != files["down.png"].ID || down.Left != "" {
		t.Fatalf("the files changed their IDs: %+v", now)
	}
	if place.askedFor("shot") != 1 || place.askedFor("log") != 2 || place.askedFor("keys") != 1 {
		t.Fatal("run again fetched a file that kam had, or one it leaves out")
	}

	// Messages that one answer takes together each keep their own files, also for the next answers.
	script(scripted("end_turn", block{"text", "Both.", ""}))
	waiting, err := service.Ask(ctx, pilotpoint.Message{Asker: pilotpoint.Asker{ID: s.owner, Name: "Casey"}, Text: "one of two", Surface: "fileplace", PlaceKey: "files",
		Origin: json.RawMessage(`{}`), Ongoing: true, Files: []pilotpoint.File{{Key: "zip", Name: "first.zip", MediaType: "application/zip", Size: 120_000_000}}})
	if err != nil {
		t.Fatal(err)
	}
	ask("two of two", pilotpoint.File{Key: "zip", Name: "second.zip", MediaType: "application/zip", Size: 120_000_000})
	waiting(ctx)
	s.check(last(), true, "first.zip · application/zip", "second.zip · application/zip")
	script(scripted("end_turn", block{"text", "Yes.", ""}))
	ask("still there?")
	s.check(last(), true, "first.zip · application/zip", "second.zip · application/zip")

	// Where Pilot acts, the step waits for its file.
	mode("act")
	defer mode("propose")
	clipOpen := make(chan struct{})
	place.set("clip", placeFile{content: strings.NewReader(video), open: clipOpen})
	place.set("late", placeFile{content: strings.NewReader(picture), open: clipOpen})
	script(scripted("end_turn", block{"text", "Got it.", ""}))
	ask("a clip", pilotpoint.File{Key: "clip", Name: "clip.mov", MediaType: "video/quicktime", Size: 72},
		pilotpoint.File{Key: "late", Name: "late.png", MediaType: "image/png", Size: 48})
	clip, late := listed("a clip")["clip.mov"].ID, listed("a clip")["late.png"].ID
	time.AfterFunc(300*time.Millisecond, func() { close(clipOpen) })
	script(scripted("tool_use", block{"tool", "read_file", `{"id":"` + late + `"}`}),
		scripted("tool_use", block{"tool", "suggest_changes", `{"do":true,"changes":[{"key":"TST-1","files":["` + clip + `"]}]}`}), scripted("end_turn"))
	if post = ask("attach the clip to TST-1"); len(post.Answer.Plan) != 1 || post.Answer.Plan[0].State != "applied" || attachedTo(clip) != 1 {
		t.Fatalf("the clip should be attached at once: %+v", post.Answer)
	}
	s.check(last(), true, "late.png", `"media_type":"image/png"`)

	// A file that takes too long is given up, for reading and for a step alike, and says so.
	service.Fetches = pilot.NewFileFetches(50 * time.Millisecond)
	never := make(chan struct{})
	defer close(never)
	place.set("slow", placeFile{content: strings.NewReader(picture), open: never})
	place.set("slowclip", placeFile{content: strings.NewReader(video), open: never})
	place.set("endless", placeFile{content: io.LimitReader(endless{}, engine.MaxMessageFile+1)})
	script(scripted("end_turn", block{"text", "Got it.", ""}))
	ask("slow ones", pilotpoint.File{Key: "slow", Name: "slow.png", MediaType: "image/png", Size: 48},
		pilotpoint.File{Key: "slowclip", Name: "slow.mov", MediaType: "video/quicktime", Size: 72},
		pilotpoint.File{Key: "endless", Name: "endless.bin", MediaType: "application/octet-stream", Size: 10})
	slow := listed("slow ones")
	script(scripted("tool_use", block{"tool", "read_file", `{"id":"` + slow["slow.png"].ID + `"}`}),
		scripted("tool_use", block{"tool", "suggest_changes", `{"do":true,"changes":[{"key":"TST-1","files":["` + slow["slow.mov"].ID + `"]}]}`}), scripted("end_turn", block{"text", "No.", ""}))
	post = ask("read and attach the slow ones")
	s.check(last(), true, "slow.png: could not be fetched from File place", "slow.mov: could not be fetched from File place")
	if left := listed("slow ones"); len(post.Answer.Plan) != 0 || left["slow.png"].Left != "failed" || left["slow.mov"].Left != "failed" {
		t.Fatalf("files that never came are not left out: %+v %+v", left, post.Answer.Plan)
	}

	// A file larger than its place said is stopped at the limit.
	mode("propose")
	attach := `{"changes":[{"key":"TST-1","files":["` + slow["endless.bin"].ID + `"]}]}`
	script(scripted("tool_use", block{"tool", "suggest_changes", attach}), scripted("end_turn"))
	post = ask("attach the endless one")
	until("the endless file is too large", func() bool { return listed("slow ones")["endless.bin"].Left == "too_large" })
	if decided := press(post, "apply"); !strings.Contains(decided.Problem, "too large to attach here (100 MB at most)") {
		t.Fatalf("Apply should say why the file is left out: %+v", decided)
	}

	// Apply fetches a file again that a restart lost, but not one the cleanup took a day later.
	place.set("film", placeFile{content: strings.NewReader(video)})
	script(scripted("end_turn", block{"text", "Got it.", ""}))
	ask("a film", pilotpoint.File{Key: "film", Name: "film.mp4", MediaType: "video/mp4", Size: 72})
	film := listed("a film")["film.mp4"].ID
	script(scripted("tool_use", block{"tool", "suggest_changes", `{"changes":[{"key":"TST-1","files":["` + film + `"]}]}`}), scripted("end_turn"))
	post = ask("attach the film")
	until("the film is stored", func() bool { return isStored(film) })
	s.exec("DELETE FROM files WHERE id=$1::uuid", film)
	s.exec("UPDATE pilot_messages SET created_at=now()-interval '25 hours' WHERE text='a film'")
	if decided := press(post, "apply"); !strings.Contains(decided.Problem, "film.mp4 can no longer be opened") || place.askedFor("film") != 1 {
		t.Fatalf("a file the cleanup took should no longer be there: %+v", decided)
	}
	s.exec("UPDATE pilot_messages SET created_at=now() WHERE text='a film'")
	place.set("film", placeFile{content: strings.NewReader(video)})
	until("the first fetch has ended", func() bool { return strings.Contains(press(post, "apply").Problem, "still being fetched") })
	until("the film is stored again", func() bool { return isStored(film) })
	if decided := press(post, "apply"); decided.Problem != "" || attachedTo(film) != 1 {
		t.Fatalf("the film was not attached: %+v", decided)
	}

	testFetchedAhead(t, s, place, script, last, ask, func(text, name string) string { return listed(text)[name].ID }, until)
	testShownFiles(t, s, script, sent)

	// Nobody else can use the files of someone's message.
	theirs := strings.TrimSpace(s.call("member", "POST", "/pilot/sessions", `{}`, 201))
	var made struct{ ID string }
	if err := json.Unmarshal([]byte(theirs), &made); err != nil {
		t.Fatal(err)
	}
	script(scripted("tool_use", block{"tool", "suggest_changes", `{"changes":[{"key":"TST-1","files":["` + files["demo.mp4"].ID + `"]}]}`}),
		scripted("tool_use", block{"tool", "read_file", `{"id":"` + log + `"}`}), scripted("end_turn", block{"text", "No.", ""}))
	s.call("member", "POST", "/pilot/sessions/"+made.ID+"/messages", `{"text":"Attach that"}`, 200)
	s.check(last(), true, "Not found, or not available")
	s.check(last(), false, "the export broke at step 7")
}

// sessionOf is the session of a message.
func sessionOf(t *testing.T, s suggestionTest, text string) (session uuid.UUID) {
	t.Helper()
	if err := s.db.QueryRow(t.Context(), "SELECT session_id FROM pilot_messages WHERE text=$1", text).Scan(&session); err != nil {
		t.Fatal(err)
	}
	return session
}
