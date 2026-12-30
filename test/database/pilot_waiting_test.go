package database

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
	"kam/internal/core/services"
)

var testPlace sync.Once

// testPilotWaiting answers the messages of a session together, holds them when the answer fails, and runs an
// answer again by itself once after its app stopped. It uses a surface of its own, which keeps what it is handed.
func testPilotWaiting(t *testing.T, s suggestionTest, script func(...string)) {
	posts := make(chan pilotpoint.Post, 10)
	var marks []string
	var marksLock sync.Mutex
	testPlace.Do(func() {
		pilotpoint.Surfaces.Implement("testplace", pilotpoint.Surface{Label: "Test place", Shows: pilotpoint.Shows{Markup: "plain"},
			Mark: func(*provider.Plug) func(context.Context, json.RawMessage, string) error {
				return func(_ context.Context, origin json.RawMessage, mark string) error {
					marksLock.Lock()
					defer marksLock.Unlock()
					marks = append(marks, mark+" "+string(origin))
					return nil
				}
			},
			Post: func(*provider.Plug) func(context.Context, pilotpoint.Post) (json.RawMessage, error) {
				return func(_ context.Context, post pilotpoint.Post) (json.RawMessage, error) {
					posts <- post
					return json.RawMessage(`{"posted":true}`), nil
				}
			}})
	})
	ctx := t.Context()
	pilot := services.New(&s.server).Pilot
	message := func(text string) pilotpoint.Message {
		return pilotpoint.Message{Asker: pilotpoint.Asker{ID: s.member, Name: "Jordan"}, Text: text, Surface: "testplace", PlaceKey: "room",
			Origin: json.RawMessage(`{"said":"` + text + `"}`), Ongoing: true}
	}
	ask := func(text string) func(context.Context) {
		t.Helper()
		run, err := pilot.Ask(ctx, message(text))
		if err != nil {
			t.Fatal(err)
		}
		return run
	}
	posted := func() pilotpoint.Post {
		t.Helper()
		select {
		case post := <-posts:
			return post
		case <-time.After(10 * time.Second):
			t.Fatal("nothing was posted")
		}
		return pilotpoint.Post{}
	}

	// A place has a session to go on in only once the person wrote there.
	talking := func() bool {
		t.Helper()
		going, err := pilot.Talking(ctx, nil, message(""))
		if err != nil {
			t.Fatal(err)
		}
		return going
	}
	if talking() {
		t.Fatal("a place nobody wrote at has a session")
	}
	// A message that comes while one waits is answered with it, once, under the last.
	script(scripted("end_turn", block{"text", "Both answered.", ""}))
	first, second := ask("first"), ask("second")
	if !talking() {
		t.Fatal("the place does not go on in its session")
	}
	second(ctx)
	first(ctx)
	post := posted()
	if post.Answer.Text != "Both answered." || post.Answer.Asked != "first\n\nsecond" || string(post.Origin) != `{"said": "second"}` {
		t.Fatalf("the waiting messages were not answered together: %+v %s", post.Answer, post.Origin)
	}
	if n := s.number("SELECT count(DISTINCT request_id) FROM pilot_messages WHERE text IN ('first','second') AND request_id IS NOT NULL AND state=''"); n != 1 {
		t.Fatalf("%d requests took the two messages", n)
	}
	if n := s.number(`SELECT count(*) FROM pilot_requests WHERE delivered='{"posted":true}'`); n != 1 {
		t.Fatal("what the surface posted was not kept")
	}
	session := post.Session
	if n := s.number("SELECT count(*) FROM pilot_sessions WHERE surface='testplace' AND place_key='room'"); n != 1 {
		t.Fatalf("%d sessions at one place", n)
	}

	// A message sent while an answer runs waits, and is marked so; the next answer takes it with the later one and
	// hands the surface its origin, so it is marked answered too.
	s.exec("UPDATE pilot_sessions SET working_until=now()+interval '1 minute' WHERE id=$1", session)
	ask("busy")(ctx)
	marksLock.Lock()
	got := slices.Clone(marks)
	marksLock.Unlock()
	if len(got) != 1 || got[0] != `waiting {"said":"busy"}` {
		t.Fatalf("the waiting message was not marked: %v", got)
	}
	s.exec("UPDATE pilot_sessions SET working_until=NULL WHERE id=$1", session)
	script(scripted("end_turn", block{"text", "Both answered.", ""}))
	ask("after")(ctx)
	if post = posted(); len(post.Taken) != 1 || !strings.Contains(string(post.Taken[0]), "busy") || !strings.Contains(string(post.Origin), "after") {
		t.Fatalf("the answer should hand over the message that waited: %+v", post)
	}

	// A message that waited while an answer was written is kept after that answer, where its own answer follows.
	script(scripted("end_turn", block{"text", "Late answered.", ""}))
	late := ask("late")
	s.exec(`INSERT INTO pilot_messages(session_id,role,content,text) VALUES($1,'assistant','[{"kind":"text","text":"meanwhile"}]','meanwhile')`, session)
	late(ctx)
	if post = posted(); post.Answer.Text != "Late answered." {
		t.Fatalf("the late message was not answered: %+v", post.Answer)
	}
	if n := s.number(`SELECT count(*) FROM pilot_messages a JOIN pilot_messages b ON b.session_id=a.session_id
 WHERE a.text='late' AND b.text='meanwhile' AND a.id>b.id AND a.origin='{"said": "late"}' AND a.request_id IS NOT NULL`); n != 1 {
		t.Fatal("a message that waited was kept before the answer written meanwhile")
	}

	// An answer that fails holds its message, and the person is told where they asked.
	held := func() int64 {
		return s.number("SELECT count(*) FROM pilot_messages WHERE session_id=$1 AND state='held'", session)
	}
	script("not a stream")
	ask("third")(ctx)
	if post = posted(); !post.Answer.Failed || !post.Answer.Held || held() != 1 || !strings.Contains(string(post.Origin), "third") {
		t.Fatalf("a failed answer did not hold its message: %+v", post.Answer)
	}
	// Run again answers it as a new request; Remove takes held messages away.
	script(scripted("end_turn", block{"text", "Third answered.", ""}))
	again, err := pilot.RunAgain(ctx, s.member, session)
	if err != nil {
		t.Fatal(err)
	}
	again(ctx)
	if post = posted(); post.Answer.Text != "Third answered." || held() != 0 {
		t.Fatalf("running again did not answer: %+v", post.Answer)
	}
	if _, err := pilot.RunAgain(ctx, s.owner, session); err == nil {
		t.Fatal("someone else ran the person's messages again")
	}
	script("not a stream")
	ask("fourth")(ctx)
	posted()
	if err := pilot.RemoveHeldMessages(ctx, s.member, session); err != nil || held() != 0 {
		t.Fatalf("held messages were not removed: %v", err)
	}

	// An answer whose app stopped a short while ago runs again by itself, once; then its messages are held.
	stopped := func(text string) {
		t.Helper()
		var request int64
		if err := s.db.QueryRow(ctx, `INSERT INTO pilot_requests(person_id,session_id,surface,kind,created_at)
 VALUES($1,$2,'testplace','answer',now()-interval '3 minutes') RETURNING id`, s.member, session).Scan(&request); err != nil {
			t.Fatal(err)
		}
		s.exec(`INSERT INTO pilot_messages(session_id,role,content,text,origin,request_id) VALUES($1,'user','[]',$2,'{}',$3)`, session, text, request)
		s.exec("UPDATE pilot_sessions SET working_until=now()-interval '2 minutes' WHERE id=$1", session)
		s.exec("UPDATE pilot_requests SET trigger=$2 WHERE id=$1", request, map[bool]string{true: "again", false: "message"}[text == "sixth"])
	}
	// An answer that never says it works, such as a comment's, is left alone however long it takes.
	var long int64
	if err := s.db.QueryRow(ctx, `INSERT INTO pilot_requests(person_id,session_id,surface,kind,created_at)
 VALUES($1,$2,'testplace','answer',now()-interval '5 minutes') RETURNING id`, s.member, session).Scan(&long); err != nil {
		t.Fatal(err)
	}
	if err := pilot.Interrupted(ctx); err != nil || s.number("SELECT count(*) FROM pilot_requests WHERE id=$1 AND status='running'", long) != 1 {
		t.Fatalf("an answer without a heartbeat was taken as stopped: %v", err)
	}
	s.exec("DELETE FROM pilot_requests WHERE id=$1", long)
	stopped("fifth")
	script(scripted("end_turn", block{"text", "Fifth answered.", ""}))
	if err := pilot.Interrupted(ctx); err != nil {
		t.Fatal(err)
	}
	if post = posted(); post.Answer.Text != "Fifth answered." || s.number("SELECT count(*) FROM pilot_requests WHERE status='interrupted'") != 1 {
		t.Fatalf("an interrupted answer did not run again: %+v", post.Answer)
	}
	stopped("sixth")
	if err := pilot.Interrupted(ctx); err != nil {
		t.Fatal(err)
	}
	if post = posted(); !post.Answer.Held || held() != 1 {
		t.Fatalf("an answer interrupted twice was not held: %+v", post.Answer)
	}
}
