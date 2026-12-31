//go:build e2e

// Package reminders tests personal reminders end to end: each person makes, changes, deletes and restores their own,
// a run shows in their inbox, and nobody else can see or touch them.
package reminders

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"kam/test/harness"
)

type reminder struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	ScheduleWords string `json:"scheduleWords"`
	NextAt        string `json:"nextAt"`
	DeletedAt     string `json:"deletedAt"`
	LastStatus    string `json:"lastStatus"`
}

type list struct {
	Items []reminder `json:"items"`
}

func TestReminders(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	me := people.Member
	new := map[string]any{"kind": "note", "title": "Stand-up notes", "body": "Write **yesterday** down",
		"schedule": map[string]any{"kind": "week", "days": []int{1, 2, 3, 4, 5}, "at": "09:00"}}
	var r reminder
	me.Post(t, "/api/v1/reminders", new).Want(201).JSON(&r)
	if r.ScheduleWords != "Weekdays at 09:00" || r.NextAt == "" {
		t.Fatalf("made %+v", r)
	}

	// A viewer's role has no reminders.
	people.Viewer.Get(t, "/api/v1/reminders").Want(403)
	people.Viewer.Post(t, "/api/v1/reminders", new).Want(403)

	// Wrong values are refused with what to change.
	bad := map[string]any{"kind": "note", "title": "Bad", "body": "x", "schedule": map[string]any{"kind": "month", "days": []int{0}, "at": "09:00"}}
	me.Post(t, "/api/v1/reminders", bad).Want(422)
	me.Post(t, "/api/v1/reminders/preview", map[string]any{"schedule": map[string]any{"kind": "day", "every": 2, "at": "09:00"}}).Want(422)
	fax := map[string]any{"kind": "note", "title": "Fax", "body": "x", "schedule": new["schedule"], "channels": []string{"fax"}}
	problem := me.Post(t, "/api/v1/reminders", fax).Want(422).Map()
	if !slices.ContainsFunc(problem["errors"].([]any), func(e any) bool {
		return strings.HasPrefix(e.(map[string]any)["detail"].(string), "Reminders can't be sent by fax. Nothing was saved.")
	}) {
		t.Fatalf("an unknown channel: %+v", problem)
	}
	var preview struct {
		Words string   `json:"words"`
		Next  []string `json:"next"`
	}
	me.Post(t, "/api/v1/reminders/preview", map[string]any{"schedule": map[string]any{"kind": "month", "days": []int{-1}, "at": "18:00"}}).Want(200).JSON(&preview)
	if len(preview.Next) != 3 {
		t.Fatalf("preview %+v", preview)
	}

	// Nobody else sees or touches it, nor does anyone signed out.
	for _, other := range []*harness.Client{people.Owner, people.Admin, people.Outsider} {
		var theirs list
		other.Get(t, "/api/v1/reminders").Want(200).JSON(&theirs)
		if len(theirs.Items) != 0 {
			t.Fatalf("another person lists %+v", theirs.Items)
		}
		other.Get(t, "/api/v1/reminders/"+r.ID).Want(404)
		other.Post(t, "/api/v1/reminders/"+r.ID, map[string]any{"title": "Mine"}).Want(404)
		other.Post(t, "/api/v1/reminders/"+r.ID+"/remove", nil).Want(404)
		other.Post(t, "/api/v1/reminders/"+r.ID+"/run", nil).Want(404)
		other.Get(t, "/api/v1/reminders/"+r.ID+"/runs").Want(404)
	}
	env.NewClient("anyone").Get(t, "/api/v1/reminders").Want(401)

	me.Post(t, "/api/v1/reminders/"+r.ID, map[string]any{"title": "Daily notes", "schedule": map[string]any{"kind": "day", "at": "08:30"}}).Want(200).JSON(&r)
	if r.Title != "Daily notes" || r.ScheduleWords != "Every day at 08:30" {
		t.Fatalf("changed %+v", r)
	}
	// Only me keeps it with the person; a place is never picked here.
	var alone struct {
		Places map[string]struct{} `json:"places"`
	}
	me.Post(t, "/api/v1/reminders/"+r.ID, map[string]any{"onlyMe": true}).Want(200).JSON(&alone)
	if alone.Places == nil || len(alone.Places) != 0 {
		t.Fatalf("still posts for everyone: %+v", alone)
	}

	// Run now puts it in the inbox, unread, and only in the owner's.
	me.Post(t, "/api/v1/reminders/"+r.ID+"/run", nil).Want(200).JSON(&r)
	if r.LastStatus != "sent" {
		t.Fatalf("after a run %+v", r)
	}
	var inbox struct {
		Items []struct {
			ID     int64  `json:"id"`
			Kind   string `json:"kind"`
			Title  string `json:"title"`
			Seen   bool   `json:"seen"`
			Detail struct {
				RunID int64  `json:"runId"`
				Body  string `json:"body"`
			} `json:"detail"`
		} `json:"items"`
	}
	me.Get(t, "/api/v1/inbox/entries?unread=1").Want(200).JSON(&inbox)
	if len(inbox.Items) != 1 || inbox.Items[0].Kind != "reminder" || inbox.Items[0].Detail.Body != "Write **yesterday** down" || inbox.Items[0].Seen {
		t.Fatalf("inbox %+v", inbox.Items)
	}
	people.Admin.Post(t, "/api/v1/inbox/entries/seen", map[string]any{"ids": []int64{inbox.Items[0].ID}, "seen": true}).Want(404)
	runID := inbox.Items[0].Detail.RunID
	me.Post(t, "/api/v1/inbox/entries/seen", map[string]any{"ids": []int64{inbox.Items[0].ID}, "seen": true}).Want(204)
	me.Get(t, "/api/v1/inbox/entries?unread=1").Want(200).JSON(&inbox)
	if len(inbox.Items) != 0 {
		t.Fatalf("still unread %+v", inbox.Items)
	}
	me.Post(t, "/api/v1/inbox/entries/read-all", nil).Want(204)

	// A snoozed run leaves the inbox until its time; only its owner can snooze it.
	run := "/api/v1/reminders/runs/" + strconv.FormatInt(runID, 10)
	people.Admin.Post(t, run+"/snooze", map[string]any{"for": "1h"}).Want(404)
	me.Post(t, run+"/snooze", map[string]any{"for": "next year"}).Want(422)
	var snoozed struct {
		Until string `json:"until"`
	}
	me.Post(t, run+"/snooze", map[string]any{"for": "tomorrow"}).Want(200).JSON(&snoozed)
	if snoozed.Until == "" {
		t.Fatal("no time to come back")
	}
	me.Get(t, "/api/v1/inbox/entries").Want(200).JSON(&inbox)
	if len(inbox.Items) != 0 {
		t.Fatalf("a snoozed run shows %+v", inbox.Items)
	}

	// Deleted, it is listed apart and can be restored.
	var removed reminder
	me.Post(t, "/api/v1/reminders/"+r.ID+"/remove", nil).Want(200).JSON(&removed)
	if removed.DeletedAt == "" || removed.NextAt != "" {
		t.Fatalf("removed %+v", removed)
	}
	var active, deleted list
	me.Get(t, "/api/v1/reminders").Want(200).JSON(&active)
	me.Get(t, "/api/v1/reminders?removed=1").Want(200).JSON(&deleted)
	if len(active.Items) != 0 || len(deleted.Items) != 1 {
		t.Fatalf("active %+v, deleted %+v", active.Items, deleted.Items)
	}
	me.Post(t, "/api/v1/reminders/"+r.ID+"/run", nil).Want(422)
	var restored reminder
	me.Post(t, "/api/v1/reminders/"+r.ID+"/restore", nil).Want(200).JSON(&restored)
	if restored.DeletedAt != "" || restored.NextAt == "" {
		t.Fatalf("restored %+v", restored)
	}
	var runs struct {
		Items []struct {
			Status string `json:"status"`
		} `json:"items"`
	}
	me.Get(t, "/api/v1/reminders/"+r.ID+"/runs").Want(200).JSON(&runs)
	if len(runs.Items) != 1 {
		t.Fatalf("runs %+v", runs.Items)
	}

	// The default reminder channels: email is on for everyone until the person turns it off. The inbox has no switch.
	type channel struct {
		Key     string `json:"key"`
		Default bool   `json:"byDefault"`
	}
	var channels struct {
		Items []channel `json:"items"`
	}
	me.Get(t, "/api/v1/reminders/channels").Want(200).JSON(&channels)
	if !slices.Contains(channels.Items, channel{"email", true}) {
		t.Fatalf("channels %+v", channels.Items)
	}
	me.Do(t, "PUT", "/api/v1/notifications/places/email/reminders", map[string]any{"reminders": false}).Want(204)
	me.Do(t, "PUT", "/api/v1/notifications/places/inbox/reminders", map[string]any{"reminders": false}).Want(400)
	me.Get(t, "/api/v1/reminders/channels").Want(200).JSON(&channels)
	if !slices.Contains(channels.Items, channel{"email", false}) {
		t.Fatalf("after turning email off %+v", channels.Items)
	}
	var others struct {
		Items []channel `json:"items"`
	}
	people.Admin.Get(t, "/api/v1/reminders/channels").Want(200).JSON(&others)
	if !slices.Contains(others.Items, channel{"email", true}) {
		t.Fatalf("another person's defaults changed %+v", others.Items)
	}
}
