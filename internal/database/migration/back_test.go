package migration

import (
	"bytes"
	"context"
	"os"
	"slices"
	"testing"

	"kam/internal/core/app"
	"kam/internal/core/notifications"
	notificationsq "kam/internal/core/notifications/queries"
	"kam/internal/integrations/all"

	"github.com/jackc/pgx/v5/pgxpool"
)

// An integration taken out of the build, dropped and added again: its tables come back, empty, and its notification
// channel is the same row shown again, with everyone's and each person's settings as they were.
func TestIntegrationBackAgain(t *testing.T) {
	url := os.Getenv("KAM_TEST_INTEGRATION_BACK_DATABASE_URL")
	if url == "" {
		t.Skip("KAM_TEST_INTEGRATION_BACK_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	every, err := owners()
	if err != nil {
		t.Fatal(err)
	}
	without := slices.DeleteFunc(slices.Clone(every), func(o Owner) bool { return o.Name == "slack" })
	if err := run(ctx, db, false, every); err != nil {
		t.Fatal(err)
	}
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	kam := app.App{DB: db}
	if err := notifications.NewService(&kam).SyncChannels(ctx); err != nil {
		t.Fatal(err)
	}
	text := func(sql string) string {
		t.Helper()
		var s string
		if err := db.QueryRow(ctx, sql).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	exec := func(sql string) {
		t.Helper()
		if _, err := db.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	// Someone with Slack settings of their own, everyone's rule changed, and a row in a table of Slack's.
	exec(`INSERT INTO people(id,email,name) VALUES ('00000000-0000-4000-8000-0000000000aa','back@example.test','Back');
INSERT INTO person_roles(person_id,role) VALUES ('00000000-0000-4000-8000-0000000000aa','member');
WITH s AS (INSERT INTO notification_channel_settings(person_id,provider) VALUES ('00000000-0000-4000-8000-0000000000aa','slack') RETURNING id)
INSERT INTO notification_rules(place_id,position,minutes,events) SELECT id,0,30,'{comment}' FROM s;
UPDATE notification_rules SET minutes=5 WHERE place_id=(SELECT id FROM notification_channel_settings WHERE person_id IS NULL AND provider='slack');
INSERT INTO slack_app_names(name) VALUES ('kept until the drop')`)
	settings := `SELECT string_agg(concat_ws(' ',s.id,coalesce(s.person_id::text,'everyone'),s.reminders,r.position,r.minutes,r.events::text),'; ' ORDER BY s.id,r.position)
 FROM notification_channel_settings s LEFT JOIN notification_rules r ON r.place_id=s.id WHERE s.provider='slack'`
	tables := `SELECT count(*)::text FROM pg_class WHERE relname LIKE 'slack\_%' AND relkind='r'`
	before, slackTables := text(settings), text(tables)
	if slackTables == "0" || text("SELECT reminders::text FROM notification_channel_settings WHERE person_id IS NULL AND provider='slack'") != "true" {
		t.Fatal("Slack's tables or its settings for everyone are missing")
	}

	// Taken out: its tables are kept and detached, and a start without it hides its channel, as SyncChannels does.
	if err := run(ctx, db, false, without); err != nil {
		t.Fatal(err)
	}
	if err := notificationsq.New(db).HideChannels(ctx, []string{"inbox", "email", "web"}); err != nil {
		t.Fatal(err)
	}
	if text("SELECT hidden::text FROM notification_channels WHERE provider='slack'") != "true" {
		t.Fatal("Slack's channel is shown without Slack")
	}
	// Dropped: its tables and history go; core's channel rows stay, hidden.
	var file bytes.Buffer
	if err := drop(ctx, db, "slack", &file, without); err != nil {
		t.Fatal(err)
	}
	if text(tables) != "0" || text("SELECT count(*)::text FROM schema_history WHERE owner='slack'") != "0" {
		t.Fatal("Slack was not dropped")
	}
	if text(settings) != before {
		t.Fatal("the drop changed Slack's channel settings")
	}

	// Added again: a fresh start of its migrations on today's core, and the next start shows its channel again.
	if err := run(ctx, db, false, every); err != nil {
		t.Fatal(err)
	}
	if err := notifications.NewService(&kam).SyncChannels(ctx); err != nil {
		t.Fatal(err)
	}
	if got := text(tables); got != slackTables {
		t.Fatalf("Slack has %s tables again, not %s", got, slackTables)
	}
	if text("SELECT count(*)::text FROM slack_app_names") != "0" {
		t.Fatal("a dropped row came back")
	}
	if text("SELECT hidden::text FROM notification_channels WHERE provider='slack'") != "false" {
		t.Fatal("Slack's channel stays hidden")
	}
	if got := text(settings); got != before {
		t.Fatalf("Slack's settings are\n%s\nnot\n%s", got, before)
	}
}
