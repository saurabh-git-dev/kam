package database

import (
	"context"
	"encoding/json"
	"errors"
	"kam/internal/integrations/all"
	"os"
	"slices"
	"strings"
	"testing"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/app"
	"kam/internal/core/notifications/channels"
	projectsq "kam/internal/core/projects/queries"
	"kam/internal/core/reminders"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestPersonalReminders checks that a note reminder runs once for each time it is due, moves on to its next time, and
// stays its owner's alone.
func TestPersonalReminders(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_INBOX_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_INBOX_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	owner, other := uuid.New(), uuid.New()
	if _, err := db.Exec(ctx, `WITH x(id,email,name) AS (VALUES ($1::uuid,'pr-owner@example.test','Pia'),($2,'pr-other@example.test','Ole')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x`, owner, other); err != nil {
		t.Fatal(err)
	}
	s := reminders.NewService(&app.App{DB: db})
	schedule, err := reminders.ParseSchedule([]byte(`{"kind":"day","at":"09:00"}`))
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Create(ctx, owner, reminders.Input{Kind: reminders.Note, Title: "Water the plants", Body: "The *ficus* too", Schedule: schedule})
	if err != nil {
		t.Fatal(err)
	}
	if !r.NextAt.Valid {
		t.Fatal("a new daily reminder has no next run")
	}
	runs := func() int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM reminder_runs WHERE reminder_id=$1", r.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	due := func() {
		t.Helper()
		if _, err := db.Exec(ctx, "UPDATE reminders SET next_at=now()-interval '1 minute' WHERE id=$1", r.ID); err != nil {
			t.Fatal(err)
		}
	}

	due()
	people, err := s.RunDue(ctx)
	if err != nil || len(people) != 1 || people[0] != owner || runs() != 1 {
		t.Fatalf("ran for %v, %d runs: %v", people, runs(), err)
	}
	if again, err := s.RunDue(ctx); err != nil || len(again) != 0 || runs() != 1 {
		t.Fatalf("ran again: %v %v", again, err)
	}
	after, err := s.Get(ctx, owner, r.ID)
	if err != nil || !after.NextAt.Valid || !after.NextAt.Time.After(r.NextAt.Time.AddDate(0, 0, -1)) || after.LastStatus != "sent" {
		t.Fatalf("after its run: %+v %v", after, err)
	}

	// Nobody else reads, changes, removes or runs it.
	if _, err := s.Get(ctx, other, r.ID); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person read it:", err)
	}
	title := "Mine now"
	if _, err := s.Edit(ctx, other, r.ID, reminders.Change{Title: &title}); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person changed it:", err)
	}
	if _, err := s.Remove(ctx, other, r.ID); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person removed it:", err)
	}
	if _, err := s.RunNow(ctx, other, r.ID); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person ran it:", err)
	}

	// Paused or removed, it does not run; restored, it runs again.
	paused := true
	if _, err := s.Edit(ctx, owner, r.ID, reminders.Change{Paused: &paused}); err != nil {
		t.Fatal(err)
	}
	due()
	if _, err := s.RunDue(ctx); err != nil || runs() != 1 {
		t.Fatalf("a paused reminder ran: %d %v", runs(), err)
	}
	if _, err := s.Remove(ctx, owner, r.ID); err != nil {
		t.Fatal(err)
	}
	if list, err := s.List(ctx, owner, false); err != nil || len(list) != 0 {
		t.Fatalf("a removed reminder is listed: %+v %v", list, err)
	}
	if _, err := s.RunDue(ctx); err != nil || runs() != 1 {
		t.Fatalf("a removed reminder ran: %d %v", runs(), err)
	}
	paused = false
	if _, err := s.Restore(ctx, owner, r.ID); err != nil {
		t.Fatal(err)
	}
	back, err := s.Edit(ctx, owner, r.ID, reminders.Change{Paused: &paused})
	if err != nil || !back.NextAt.Valid {
		t.Fatalf("restored and on again: %+v %v", back, err)
	}

	// After 90 days its old runs go, and so does a reminder removed that long ago, with its runs.
	if _, err := db.Exec(ctx, "UPDATE reminder_runs SET created_at=now()-interval '91 days' WHERE reminder_id=$1", r.ID); err != nil {
		t.Fatal(err)
	}
	gone, err := s.Create(ctx, owner, reminders.Input{Kind: reminders.Note, Title: "Old", Body: "Old", Schedule: schedule})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE reminders SET deleted_at=now()-interval '91 days' WHERE id=$1", gone.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DiscardOld(ctx); err != nil || runs() != 0 {
		t.Fatalf("old runs kept: %d %v", runs(), err)
	}
	if _, err := s.Get(ctx, owner, r.ID); err != nil {
		t.Error("a reminder in use was deleted:", err)
	}
	var left int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM reminders WHERE id=$1", gone.ID).Scan(&left); err != nil || left != 0 {
		t.Errorf("a reminder removed 91 days ago is kept: %d %v", left, err)
	}
}

// TestFinishedRemindersAreRemoved checks that a reminder whose last run was sent is removed, and can be restored: a
// once reminder after its run, and one whose end date has passed. One with runs left stays.
func TestFinishedRemindersAreRemoved(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_INBOX_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_INBOX_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	owner := uuid.New()
	if _, err := db.Exec(ctx, `WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,'fr-owner@example.test','Fia'))
 INSERT INTO person_roles(person_id,role) VALUES ($1,'member')`, owner); err != nil {
		t.Fatal(err)
	}
	s := reminders.NewService(&app.App{DB: db})
	daily, err := reminders.ParseSchedule([]byte(`{"kind":"day","at":"09:00"}`))
	if err != nil {
		t.Fatal(err)
	}
	add := func(title, setup string) uuid.UUID {
		t.Helper()
		r, err := s.Create(ctx, owner, reminders.Input{Kind: reminders.Note, Title: title, Body: title, Schedule: daily})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "UPDATE reminders SET next_at=now()-interval '1 minute'"+setup+" WHERE id=$1", r.ID); err != nil {
			t.Fatal(err)
		}
		return r.ID
	}
	once := add("Call Ana", `,schedule='{"kind":"once","at":"2026-01-02T09:00"}'`)
	ended := add("Stand-up notes", ",ends_on=current_date-2")
	going := add("Water the plants", "")
	if _, err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	for id, removed := range map[uuid.UUID]bool{once: true, ended: true, going: false} {
		var gone bool
		var runs int
		if err := db.QueryRow(ctx, "SELECT deleted_at IS NOT NULL,(SELECT count(*) FROM reminder_runs x WHERE x.reminder_id=r.id) FROM reminders r WHERE id=$1",
			id).Scan(&gone, &runs); err != nil {
			t.Fatal(err)
		}
		if gone != removed || runs != 1 {
			t.Errorf("reminder %v: removed %v after %d runs, want removed %v after 1", id, gone, runs, removed)
		}
	}
	if _, err := s.Restore(ctx, owner, once); err != nil {
		t.Error("a finished reminder can't be restored:", err)
	}
}

// TestReminderDeliveries checks where a run goes: the person's default reminder channels unless the reminder names
// its own, whatever their quiet hours, and again while a channel asks to wait.
func TestReminderDeliveries(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_INBOX_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_INBOX_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	channels.Register()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	person := uuid.New()
	exec(`WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,'pd@example.test','Pat')) INSERT INTO person_roles(person_id,role) VALUES ($1,'member')`, person)
	s := reminders.NewService(&app.App{DB: db})
	emailReady := true
	s.Ready = func(_ context.Context, kind string) (bool, error) { return kind != "email" || emailReady, nil }
	var sent []string
	answer := notification.Later(0, errors.New("try later"))
	s.Send = func(_ context.Context, kind string, to uuid.UUID, note notification.Note) notification.Outcome {
		// Runs of other tests in this database go too.
		if to != person {
			return notification.Sent()
		}
		sent = append(sent, kind+":"+note.Title+":"+note.Path)
		return answer
	}
	schedule, _ := reminders.ParseSchedule([]byte(`{"kind":"day","at":"09:00"}`))
	pending := func(id uuid.UUID) (string, bool) {
		t.Helper()
		var got string
		var held bool
		if err := db.QueryRow(ctx, `SELECT array_to_string(pending,','),coalesce(retry_at>now()+interval '30 seconds',false) FROM reminder_runs WHERE reminder_id=$1 ORDER BY id DESC LIMIT 1`, id).Scan(&got, &held); err != nil {
			t.Fatal(err)
		}
		return got, held
	}

	// The team's defaults: email, not web push.
	r, err := s.Create(ctx, person, reminders.Input{Kind: reminders.Note, Title: "Stretch", Body: "Stand up", Schedule: schedule})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunNow(ctx, person, r.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := pending(r.ID); got != "email" {
		t.Fatalf("defaults went to %q", got)
	}
	// A server without email set up leaves it out.
	emailReady = false
	if _, err := s.RunNow(ctx, person, r.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := pending(r.ID); got != "" {
		t.Fatalf("defaults without email went to %q", got)
	}
	emailReady = true
	// Its own channels win, and only channels that can be used are taken: a refusal says why, saves nothing, and
	// names what can go instead.
	if _, err := s.Create(ctx, person, reminders.Input{Kind: reminders.Note, Title: "X", Body: "x", Schedule: schedule, Channels: []string{"slack"}}); err == nil {
		t.Error("a channel the person has no account in was taken")
	}
	s.Reach = func(_ context.Context, kind string, _ uuid.UUID) (string, error) {
		switch {
		case kind == "web":
			return "You have no browser set up for push notifications.", nil
		case kind == "email" && !emailReady:
			return "Email is currently not available.", nil
		}
		return "", nil
	}
	var refusal reminders.Refusal
	_, err = s.Create(ctx, person, reminders.Input{Kind: reminders.Note, Title: "No push", Body: "x", Schedule: schedule, Channels: []string{"web"}})
	if !errors.As(err, &refusal) || !strings.HasPrefix(refusal.Detail, "You have no browser") || !slices.Equal(refusal.Instead, []string{"email"}) {
		t.Fatalf("a channel that can't reach the person: %+v %v", refusal, err)
	}
	// Of several named, one that can't reach the person refuses them all and offers the others that can.
	_, err = s.Create(ctx, person, reminders.Input{Kind: reminders.Note, Title: "No push", Body: "x", Schedule: schedule, Channels: []string{"email", "web"}})
	if !errors.As(err, &refusal) || !strings.HasPrefix(refusal.Detail, "You have no browser") || !slices.Equal(refusal.Instead, []string{"email"}) ||
		!strings.Contains(refusal.Detail, "It can go to Email instead, or to the inbox alone.") {
		t.Fatalf("one of several: %+v %v", refusal, err)
	}
	// A channel that isn't there, by whatever word was asked for.
	_, err = s.Create(ctx, person, reminders.Input{Kind: reminders.Note, Title: "No push", Body: "x", Schedule: schedule, Channels: []string{"fax"}})
	if !errors.As(err, &refusal) || !strings.HasPrefix(refusal.Detail, "Reminders can't be sent by fax. Nothing was saved.") {
		t.Fatalf("an unknown channel: %+v %v", refusal, err)
	}
	// One that isn't available in this server, with nothing else that reaches the person: the inbox alone.
	emailReady = false
	_, err = s.Create(ctx, person, reminders.Input{Kind: reminders.Note, Title: "No push", Body: "x", Schedule: schedule, Channels: []string{"email"}})
	if !errors.As(err, &refusal) || refusal.Detail != "Email is currently not available. Nothing was saved. It can still go to the inbox alone." || len(refusal.Instead) != 0 {
		t.Fatalf("a channel not available: %+v %v", refusal, err)
	}
	list, err := s.Channels(ctx, person)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range list {
		if one.Key == "email" && (one.Available || one.Default || !slices.Equal(one.Words, []string{"mail"})) || one.Key == "web" && !one.Available {
			t.Fatalf("channels while email is not available: %+v", list)
		}
	}
	emailReady = true
	var saved int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM reminders WHERE person_id=$1 AND title='No push'`, person).Scan(&saved); err != nil || saved != 0 {
		t.Fatalf("a refused reminder was saved: %d %v", saved, err)
	}
	// The list of channels has the one that can't reach the person too, with why, and not as a default.
	list, err = s.Channels(ctx, person)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range list {
		if one.Key == "web" && (one.Why == "" || one.Default) || one.Key == "email" && (one.Why != "" || !one.Default) {
			t.Fatalf("channels: %+v", list)
		}
	}
	s.Reach = nil
	webOnly := []string{"web"}
	if _, err := s.Edit(ctx, person, r.ID, reminders.Change{Channels: &webOnly}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunNow(ctx, person, r.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := pending(r.ID); got != "web" {
		t.Fatalf("own channels went to %q", got)
	}

	// A channel that asks to wait is tried again later; one that takes it is done.
	exec("UPDATE reminder_runs SET pending='{}' WHERE reminder_id=$1 AND 'email'=ANY(pending)", r.ID)
	if err := s.Deliver(ctx); err == nil || len(sent) != 1 || sent[0] != "web:Stretch:/reminders" {
		t.Fatalf("sent %v: %v", sent, err)
	}
	if got, held := pending(r.ID); got != "web" || !held {
		t.Fatalf("after a failed try: %q, held %v", got, held)
	}
	// A retry does not take the run out of the inbox, as a snooze does.
	var shown bool
	if err := db.QueryRow(ctx, `SELECT deliver_at<=now() FROM reminder_runs WHERE reminder_id=$1 ORDER BY id DESC LIMIT 1`, r.ID).Scan(&shown); err != nil || !shown {
		t.Fatalf("a retried run left the inbox: %v", err)
	}
	exec("UPDATE reminder_runs SET retry_at=now() WHERE reminder_id=$1", r.ID)
	answer = notification.Sent()
	if err := s.Deliver(ctx); err != nil || len(sent) != 2 {
		t.Fatalf("sent %v: %v", sent, err)
	}
	if got, _ := pending(r.ID); got != "" {
		t.Fatalf("still pending %q", got)
	}

	// A channel that gives up is named in the run's reason, which its history shows.
	if _, err := s.RunNow(ctx, person, r.ID); err != nil {
		t.Fatal(err)
	}
	answer = notification.Failed(nil)
	if err := s.Deliver(ctx); err != nil {
		t.Fatal(err)
	}
	var status, reason string
	if err := db.QueryRow(ctx, `SELECT status,reason FROM reminder_runs WHERE reminder_id=$1 ORDER BY id DESC LIMIT 1`, r.ID).Scan(&status, &reason); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !strings.HasSuffix(reason, ": not delivered") {
		t.Fatalf("after a channel gave up: %s, %q", status, reason)
	}
	answer = notification.Sent()

	// Quiet hours and a snooze of everything do not hold a reminder: the person asked for it at that time.
	exec(`INSERT INTO quiet_hours(person_id,enabled,start_time,end_time,snoozed_until) VALUES ($1,true,'00:00','23:59',now()+interval '1 day')`, person)
	exec("UPDATE reminders SET next_at=now()-interval '1 minute' WHERE id=$1", r.ID)
	if _, err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	if got, held := pending(r.ID); got != "web" || held {
		t.Fatalf("in quiet hours: %q, held %v", got, held)
	}
}

// TestReminderItemAndPlaces checks that a reminder keeps the work item it is about, named only while its owner may
// read it, and that a place a channel posts it in sends each run to that channel too.
func TestReminderItemAndPlaces(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_INBOX_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_INBOX_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	channels.Register()
	all.MustRegister()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	owner, other := uuid.New(), uuid.New()
	exec(`WITH x(id,email,name) AS (VALUES ($1::uuid,'rp-owner@example.test','Rae'),($2,'rp-other@example.test','Oli')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x`, owner, other)
	project, err := newTestQueries(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "RPL", Name: "Places", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT s.project_id,1,'Fix   the export',s.id,$2 FROM project_states s WHERE s.project_id=$1 AND s.state_group='unstarted' LIMIT 1`, project.ID, owner)
	s := reminders.NewService(&app.App{DB: db})
	s.Ready = func(context.Context, string) (bool, error) { return true, nil }
	schedule, _ := reminders.ParseSchedule([]byte(`{"kind":"day","at":"09:00"}`))

	// With no title, the item names it.
	r, err := s.Create(ctx, owner, reminders.Input{Kind: reminders.Note, Body: "Check it", Schedule: schedule, Item: "rpl-1"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Item != "RPL-1" || r.Title != "RPL-1 · Fix the export" || len(r.Places) != 0 {
		t.Fatalf("made %+v", r)
	}
	// Someone who can't read the item can't name it.
	if _, err := s.Create(ctx, other, reminders.Input{Kind: reminders.Note, Body: "Peek", Schedule: schedule, Item: "RPL-1"}); !errors.As(err, new(reminders.Refusal)) {
		t.Fatalf("an item someone can't read was taken: %v", err)
	}
	// A place is asked only of what its channel declares it can do: email posts nowhere, Slack can do it all.
	emailPlace := map[string]json.RawMessage{"email": json.RawMessage(`{"at":{}}`)}
	if _, err := s.Edit(ctx, owner, r.ID, reminders.Change{Places: &emailPlace}); !errors.As(err, new(reminders.Refusal)) {
		t.Fatalf("email took a place: %v", err)
	}
	everything := map[string]json.RawMessage{"slack": json.RawMessage(`{"at":{"channel":"C1"},"thread":true,"mention":["Alex"],"only_me":true}`)}
	if r, err = s.Edit(ctx, owner, r.ID, reminders.Change{Places: &everything}); err != nil || !r.Places["slack"].OnlyMe || !r.Places["slack"].Fades {
		t.Fatalf("slack refused what it declares: %+v %v", r.Places, err)
	}
	// A place for a channel posts each run there too, in place of the owner's own message there.
	web := []string{"web"}
	places := map[string]json.RawMessage{"slack": json.RawMessage(`{"at":{"channel":"C1"}}`)}
	r, err = s.Edit(ctx, owner, r.ID, reminders.Change{Channels: &web, Places: &places})
	if _, ok := r.Places["slack"]; err != nil || !ok || len(r.Places) != 1 {
		t.Fatalf("place not kept: %+v %v", r, err)
	}
	if _, err := s.RunNow(ctx, owner, r.ID); err != nil {
		t.Fatal(err)
	}
	var pending string
	if err := db.QueryRow(ctx, `SELECT array_to_string(pending,',') FROM reminder_runs WHERE reminder_id=$1 ORDER BY id DESC LIMIT 1`, r.ID).Scan(&pending); err != nil || pending != "web,slack" {
		t.Fatalf("a run with a place went to %q: %v", pending, err)
	}
	// With no channels of its own, it goes only to its place, not also to the owner's defaults.
	none := []string{}
	if _, err := s.Edit(ctx, owner, r.ID, reminders.Change{Channels: &none}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunNow(ctx, owner, r.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT array_to_string(pending,',') FROM reminder_runs WHERE reminder_id=$1 ORDER BY id DESC LIMIT 1`, r.ID).Scan(&pending); err != nil || pending != "slack" {
		t.Fatalf("a run with only a place went to %q: %v", pending, err)
	}
	bad := map[string]json.RawMessage{"nowhere": json.RawMessage(`{}`)}
	if _, err := s.Edit(ctx, owner, r.ID, reminders.Change{Places: &bad}); !errors.As(err, new(reminders.Refusal)) {
		t.Fatalf("a place of no channel was taken: %v", err)
	}
	// Another item renames a title the old one gave; a removed item leaves a plain reminder.
	exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT s.project_id,2,'Ship it',s.id,$2 FROM project_states s WHERE s.project_id=$1 AND s.state_group='unstarted' LIMIT 1`, project.ID, owner)
	second := "RPL-2"
	if r, err = s.Edit(ctx, owner, r.ID, reminders.Change{Item: &second}); err != nil || r.Title != "RPL-2 · Ship it" {
		t.Fatalf("after another item: %+v %v", r, err)
	}
	exec("DELETE FROM work_items WHERE project_id=$1 AND number=2", project.ID)
	if r, err = s.Get(ctx, owner, r.ID); err != nil || r.Item != "" || r.Title != "RPL-2 · Ship it" {
		t.Fatalf("after its item was removed: %+v %v", r, err)
	}
}
