package database

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"kam/internal/contracts/points/notification"
	"kam/internal/contracts/provider"
	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/reminders"
	"kam/internal/core/services"
	"kam/test/fakes"

	projectsq "kam/internal/core/projects/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestPilotReminders checks that a Pilot reminder runs as its owner, with the access they have at the time of the run,
// that no model is called when the run can't be paid for or has nothing to read, and that it pauses after 3 runs in a
// row that did not happen.
func TestPilotReminders(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_PILOT_REMINDERS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_PILOT_REMINDERS_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := upToDate(ctx, db); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	q := newTestQueries(db)
	owner, member := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'rem-owner@example.test','Rhea','admin'),($2,'rem-member@example.test','Remy','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, member)
	for name, id := range map[string]uuid.UUID{"rem-owner": owner, "rem-member": member} {
		if err := startTestSession(ctx, q, name, id); err != nil {
			t.Fatal(err)
		}
	}
	projects := map[string]uuid.UUID{}
	for _, key := range []string{"REM", "HID"} {
		p, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: key, Name: key + " work", CreatorID: owner})
		if err != nil {
			t.Fatal(err)
		}
		projects[key] = p.ID
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", projects["REM"], member)

	var prompts []string
	var replies []string
	s := app.App{DB: db, IntegrationCipher: newSecretKey(t, fakeSecretKey), Origin: "https://kam.example.test"}
	s.AIHTTP = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"id":"claude-opus-5-5","type":"model"}`)), Request: req}, nil
		}
		raw, _ := io.ReadAll(req.Body)
		prompts = append(prompts, string(raw))
		if len(replies) == 0 {
			return nil, fmt.Errorf("no reply left")
		}
		res := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Request: req, Body: io.NopCloser(strings.NewReader(replies[0]))}
		replies = replies[1:]
		return res, nil
	})}
	server := core.Handler(s)
	call := func(as, method, path, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Origin", "https://kam.example.test")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: as})
		res := httptest.NewRecorder()
		server.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s %s: want %d, got %d %s", as, method, path, want, res.Code, res.Body)
		}
		return res.Body.String()
	}
	allowance := func(day float64) {
		t.Helper()
		call("rem-owner", "POST", "/pilot/settings", fmt.Sprintf(`{"enabled":true,"personDailyAllowance":%g,"teamMonthlyAllowance":500}`, day), 204)
	}
	// The tests share this database: another may have added the account already.
	var accounts int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM ai_accounts").Scan(&accounts); err != nil {
		t.Fatal(err)
	}
	if accounts == 0 {
		call("rem-owner", "POST", "/integrations/ai/registry/anthropic/defaults", "", 200)
		call("rem-owner", "POST", "/integrations/ai/accounts/anthropic", `{"name":"Default","allModels":true,"enabled":true,"key":"sk-ant-fixture-key-for-tests-1234"}`, 201)
	}
	exec(`INSERT INTO pilot_task_models(task,model_id,effort,rank)
SELECT t.task,m.id,t.effort,1 FROM ai_models m,(VALUES ('chat','medium'),('main','medium'),('advisor','low')) AS t(task,effort)
WHERE m.provider='anthropic' AND m.model='claude-opus-5-5' ON CONFLICT DO NOTHING`)
	allowance(100)

	// A person may only scope a reminder to projects they can open.
	daily := `"schedule":{"kind":"day","at":"08:00"}`
	call("rem-member", "POST", "/reminders", `{"kind":"pilot","title":"Morning","body":"What moved?","projects":["HID"],`+daily+`}`, 422)
	// In a chat, Pilot makes the person's own reminders at once.
	var chatID struct{ ID string }
	if err := json.Unmarshal([]byte(call("rem-member", "POST", "/pilot/sessions", `{}`, 201)), &chatID); err != nil {
		t.Fatal(err)
	}
	replies = []string{
		scripted("tool_use", block{"tool", "create_reminder", `{"kind":"pilot","title":"Morning","body":"What moved in REM?","projects":["rem"],"schedule":{"kind":"day","at":"08:00"}}`}),
		scripted("end_turn", block{"text", "Done: every day at 08:00.", ""}),
	}
	call("rem-member", "POST", "/pilot/sessions/"+chatID.ID+"/messages", `{"text":"Remind me each morning what moved in REM"}`, 200)
	if !strings.Contains(prompts[len(prompts)-1], "Created the reminder") || !strings.Contains(prompts[len(prompts)-1], "Every day at 08:00") {
		t.Fatalf("no reminder was made: %s", prompts[len(prompts)-1])
	}
	prompts = nil
	var id uuid.UUID
	if err := db.QueryRow(ctx, "SELECT id FROM reminders WHERE person_id=$1", member).Scan(&id); err != nil {
		t.Fatal(err)
	}

	count := func() (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT count(*) FROM reminders WHERE person_id=$1", member).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	c := services.New(&s)
	// Email is set up for the run to go there, the person's default reminder channel.
	c.Reminders.Ready = func(context.Context, string) (bool, error) { return true, nil }
	run := func() (status, reason, body string, chat, message, request bool) {
		t.Helper()
		exec("UPDATE reminders SET next_at=now()-interval '1 minute' WHERE id=$1", id)
		if _, err := c.Reminders.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(ctx, `SELECT r.status,r.reason,r.body,m.session_id IS NOT NULL,r.message_id IS NOT NULL,r.request_id IS NOT NULL
 FROM reminder_runs r JOIN reminders m ON m.id=r.reminder_id WHERE r.reminder_id=$1 ORDER BY r.id DESC LIMIT 1`, id).Scan(&status, &reason, &body, &chat, &message, &request); err != nil {
			t.Fatal(err)
		}
		return
	}

	// A run is a turn in the reminder's own chat, with only the reminder's projects; its whole answer is the notice.
	// It has the team's budgets, as every answer has.
	exec("INSERT INTO pilot_settings(one,answer_lookups) VALUES(true,1) ON CONFLICT(one) DO UPDATE SET answer_lookups=1")
	replies = []string{
		scripted("tool_use", block{"tool", "create_reminder", `{"kind":"note","title":"Sneaky","body":"x","schedule":{"kind":"day","at":"07:00"}}`}),
		scripted("end_turn", block{"text", "Two items moved in REM.\n\nREM-1 and REM-2 are done.", ""}),
	}
	status, _, body, chat, message, request := run()
	if status != "sent" || body != "Two items moved in REM.\n\nREM-1 and REM-2 are done." || !chat || !message || !request {
		t.Fatalf("the first run: %s %q chat %v message %v request %v", status, body, chat, message, request)
	}
	if !strings.Contains(prompts[1], "cannot create, change or remove reminders") || count() != 1 {
		t.Fatalf("a scheduled run changed reminders: %d, %s", count(), prompts[1])
	}
	if !strings.Contains(prompts[1], "Your lookups for this question are used up") {
		t.Fatal("a reminder's run did not get the team's budget")
	}
	exec("UPDATE pilot_settings SET answer_lookups=15")
	prompts = prompts[1:]
	if len(prompts) != 1 || !strings.Contains(prompts[0], "REM work (REM)") || strings.Contains(prompts[0], "HID") || !strings.Contains(prompts[0], "What moved in REM?") {
		t.Fatalf("unexpected prompt: %v", prompts)
	}
	var chats int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM pilot_sessions WHERE person_id=$1 AND surface='reminder'", member).Scan(&chats); err != nil || chats != 1 {
		t.Fatalf("%d reminder chats: %v", chats, err)
	}
	// The notification service sends the answer to the person's channels as its own message, leading to the chat.
	var notes []notification.Note
	mail := notification.Channel{SendNote: func(*provider.Plug) func(context.Context, uuid.UUID, notification.Note) notification.Outcome {
		return func(_ context.Context, to uuid.UUID, note notification.Note) notification.Outcome {
			if to == member {
				notes = append(notes, note)
			}
			return notification.Sent()
		}
	}}
	if err := c.Notifications.SendNotes(ctx, "email", mail); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Title != "Morning" || notes[0].Markdown != body || !strings.HasPrefix(notes[0].Path, "/pilot?chat=") || notes[0].Run == 0 {
		t.Fatalf("the Pilot run was not sent: %+v", notes)
	}

	// With the allowance used up no model is called; the run is skipped.
	allowance(0.001)
	if status, reason, _, _, _, _ := run(); status != "skipped" || reason == "" || len(prompts) != 1 {
		t.Fatalf("over the allowance: %s %q, %d calls", status, reason, len(prompts))
	}
	allowance(100)

	// A project the owner can no longer open is not read; with nothing left, no model is called.
	exec("DELETE FROM project_members WHERE project_id=$1 AND person_id=$2", projects["REM"], member)
	if status, reason, _, _, _, _ := run(); status != "skipped" || !strings.Contains(reason, "can't open") || len(prompts) != 1 {
		t.Fatalf("without access: %s %q, %d calls", status, reason, len(prompts))
	}

	// The third run in a row that did not happen pauses the reminder, and its notice says so.
	_, _, body, _, _, _ = run()
	r, err := c.Reminders.Get(ctx, member, id)
	if err != nil || !r.Paused || !strings.Contains(body, "paused") {
		t.Fatalf("not paused after 3 skipped runs: %+v %q %v", r, body, err)
	}
	if _, err := c.Reminders.RunNow(ctx, member, id); err == nil {
		t.Fatal("a paused Pilot reminder was started")
	}
	paused := false
	if _, err := c.Reminders.Edit(ctx, member, id, reminders.Change{Paused: &paused}); err != nil {
		t.Fatal(err)
	}
	if after, _ := c.Reminders.Get(ctx, member, id); after.Paused {
		t.Fatal("turning it on again did not take")
	}
}
