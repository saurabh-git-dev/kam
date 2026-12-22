package database

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"kam/internal/core/notifications/decide"
	projectsq "kam/internal/core/projects/queries"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The Go rules of the notification pipeline answer as the database's own functions do, while both exist.
func TestNotificationParity(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_PARITY_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_PARITY_DATABASE_URL to an empty test database")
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
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	zones := []string{"", "UTC", "Asia/Kolkata", "America/New_York", "Pacific/Chatham", "Australia/Lord_Howe"}
	people := make([]uuid.UUID, len(zones))
	for i, zone := range zones {
		people[i] = uuid.New()
		exec("INSERT INTO people(id,email,name,time_zone) VALUES($1,$2,$3,$4)", people[i], fmt.Sprintf("p%d@example.test", i), fmt.Sprintf("P%d", i), zone)
		exec("INSERT INTO members(person_id,role) VALUES($1,'member')", people[i])
	}
	project, err := newTestQueries(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "PAR", Name: "Parity", CreatorID: people[1]})
	if err != nil {
		t.Fatal(err)
	}
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'One',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, people[1])

	t.Run("kind", func(t *testing.T) { parityKind(t, db) })
	t.Run("continues", func(t *testing.T) { parityContinues(t, db, item) })
	t.Run("bundles", func(t *testing.T) {
		for i, zone := range zones {
			for _, minutes := range []int{15, 30, 60, 90, 420, 1440} {
				var got, now time.Time
				if err := db.QueryRow(ctx, "SELECT next_bundle($1,$2),now()", people[i], minutes).Scan(&got, &now); err != nil {
					t.Fatal(err)
				}
				if want := decide.NextBundle(now, decide.Zone(zone), minutes); !got.Equal(want) {
					t.Errorf("%q every %d minutes at %v: SQL %v, Go %v", zone, minutes, now, got, want)
				}
			}
		}
	})
	t.Run("quiet hours", func(t *testing.T) { parityQuiet(t, db, people, zones) })
	t.Run("deliveries", func(t *testing.T) { parityDeliveries(t, db, people, zones, item) })
}

func parityKind(t *testing.T, db *pgxpool.Pool) {
	person, someone := uuid.New(), uuid.New()
	fields := []string{"created", "assignee", "also assigned", "blocked", "reminder", "comment", "state", "label", "reaction", "field:size", "moved", "merge"}
	for _, field := range fields {
		for _, value := range []string{"", person.String(), someone.String(), "unblocked"} {
			for _, mentions := range [][]uuid.UUID{nil, {person}, {someone}} {
				var got string
				if err := db.QueryRow(t.Context(), "SELECT notification_kind($1,$2,coalesce($3::uuid[],'{}'),$4)", field, value, mentions, person).Scan(&got); err != nil {
					t.Fatal(err)
				}
				if want := decide.Kind(decide.Change{Field: field, New: value, Mentions: mentions}, person); got != want {
					t.Errorf("%s %q %v: SQL %q, Go %q", field, value, mentions, got, want)
				}
			}
		}
	}
}

func parityContinues(t *testing.T, db *pgxpool.Pool, item uuid.UUID) {
	row := func(c decide.Change) []byte {
		fields := map[string]any{"id": c.ID, "item_id": c.Item, "field": c.Field, "new_value": c.New}
		if c.Old != "" {
			fields["old_value"] = c.Old
		}
		out, _ := json.Marshal(fields)
		return out
	}
	values := []string{"", "p1", "p2"}
	for _, field := range []string{"state", "field:size", "comment", "assignee", "also assigned", "label"} {
		for _, other := range []string{field, "priority"} {
			for _, ao := range values {
				for _, an := range values {
					for _, bo := range values {
						for _, bn := range values {
							a := decide.Change{ID: 1, Item: item, Field: field, Old: ao, New: an}
							b := decide.Change{ID: 2, Item: item, Field: other, Old: bo, New: bn}
							var got bool
							if err := db.QueryRow(t.Context(), "SELECT coalesce(continues(jsonb_populate_record(NULL::item_activities,$1),jsonb_populate_record(NULL::item_activities,$2)),false)", row(a), row(b)).Scan(&got); err != nil {
								t.Fatal(err)
							}
							if want := decide.Continues(a, b); got != want {
								t.Errorf("%+v then %+v: SQL %v, Go %v", a, b, got, want)
							}
						}
					}
				}
			}
		}
	}
}

func parityQuiet(t *testing.T, db *pgxpool.Pool, people []uuid.UUID, zones []string) {
	ctx := t.Context()
	base := time.Date(2027, 3, 13, 0, 0, 0, 0, time.UTC)
	settings := []decide.Quiet{
		{Enabled: true, Days: []int{0, 1, 2, 3, 4, 5, 6}, Start: 22 * time.Hour, End: 8 * time.Hour, UrgentThrough: true},
		{Enabled: true, Days: []int{0, 6}, Start: 9 * time.Hour, End: 17 * time.Hour},
		{Enabled: true, Days: []int{2}, Start: 2*time.Hour + 30*time.Minute, End: 2*time.Hour + 30*time.Minute},
		{Days: []int{1}, SnoozedUntil: ptrTo(base.Add(40 * time.Hour)), UrgentThrough: true},
	}
	clock := func(d time.Duration) string { return fmt.Sprintf("%02d:%02d", int(d.Hours()), int(d.Minutes())%60) }
	for i, zone := range zones {
		for _, q := range settings {
			if _, err := db.Exec(ctx, `INSERT INTO quiet_hours(person_id,enabled,days,start_time,end_time,urgent_through,snoozed_until)
 VALUES($1,$2,$3,$4::text::time,$5::text::time,$6,$7) ON CONFLICT(person_id) DO UPDATE SET enabled=excluded.enabled,days=excluded.days,
 start_time=excluded.start_time,end_time=excluded.end_time,urgent_through=excluded.urgent_through,snoozed_until=excluded.snoozed_until`,
				people[i], q.Enabled, q.Days, clock(q.Start), clock(q.End), q.UrgentThrough, q.SnoozedUntil); err != nil {
				t.Fatal(err)
			}
			for step := time.Duration(0); step < 4*24*time.Hour; step += 47 * time.Minute {
				at := base.Add(step)
				for _, priority := range []string{"none", "urgent"} {
					var got *time.Time
					if err := db.QueryRow(ctx, "SELECT quiet_until($1,$2,$3)", people[i], priority, at).Scan(&got); err != nil {
						t.Fatal(err)
					}
					want, ok := decide.QuietUntil(&q, priority, at, decide.Zone(zone))
					if (got != nil) != ok || ok && !got.Equal(want) {
						t.Errorf("%q %+v %s at %v: SQL %v, Go %v %v", zone, q, priority, at, got, want, ok)
					}
				}
			}
		}
	}
}

// parityDeliveries writes an inbox entry and compares when the database schedules its deliveries with what the rules
// in Go choose. Each case runs in a transaction that is rolled back.
func parityDeliveries(t *testing.T, db *pgxpool.Pool, people []uuid.UUID, zones []string, item uuid.UUID) {
	ctx := t.Context()
	var activity int64
	if err := db.QueryRow(ctx, "INSERT INTO item_activities(item_id,actor,field,old_value,new_value) VALUES($1,$2,'due date','','2027-01-01') RETURNING id", item, people[1]).Scan(&activity); err != nil {
		t.Fatal(err)
	}
	channels := map[string]decide.Channel{}
	rows, err := db.Query(ctx, "SELECT provider,enabled,hidden,keeps,needs_account,least_minutes,gather_seconds,bundle,digests FROM notification_providers")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var c decide.Channel
		var gather int
		if err := rows.Scan(&c.Kind, &c.Enabled, &c.Hidden, &c.Keeps, &c.NeedsAccount, &c.Timing.LeastMinutes, &gather, &c.Timing.Bundle, &c.Timing.Digests); err != nil {
			t.Fatal(err)
		}
		c.Timing.Gather = time.Duration(gather) * time.Second
		channels[c.Kind] = c
	}
	if rows.Err() != nil {
		t.Fatal(rows.Err())
	}
	type rule struct {
		minutes  *int
		schedule string
		day      *int
		at       string
	}
	cases := [][]rule{
		{{schedule: "every_day", at: "09:00"}},
		{{schedule: "every_week", day: ptrTo(1), at: "07:30"}},
		{{schedule: "every_month", day: ptrTo(31), at: "18:00"}},
		{{schedule: "every_minute", minutes: ptrTo(60)}},
		{{schedule: "every_minute", minutes: ptrTo(60)}, {schedule: "every_day", at: "00:05"}},
		{{schedule: "every_minute", minutes: ptrTo(30)}, {schedule: "every_minute", minutes: ptrTo(15)}},
	}
	for i, zone := range zones {
		for n, rules := range cases {
			for _, quiet := range []bool{false, true} {
				tx, err := db.Begin(ctx)
				if err != nil {
					t.Fatal(err)
				}
				run := func(sql string, args ...any) {
					t.Helper()
					if _, err := tx.Exec(ctx, sql, args...); err != nil {
						t.Fatal(err)
					}
				}
				run("DELETE FROM quiet_hours WHERE person_id=$1", people[i])
				if quiet {
					run("INSERT INTO quiet_hours(person_id,enabled,start_time,end_time) VALUES($1,true,'00:00','00:00')", people[i])
				}
				var place int64
				if err := tx.QueryRow(ctx, "INSERT INTO notification_places(person_id,provider) VALUES($1,'email') RETURNING id", people[i]).Scan(&place); err != nil {
					t.Fatal(err)
				}
				var goRules []decide.Rule
				for position, r := range rules {
					run(`INSERT INTO notification_rules(place_id,position,minutes,events,schedule,day,at) VALUES($1,$2,$3,'{"due date"}',$4,$5,nullif($6,'')::time)`,
						place, position, r.minutes, r.schedule, r.day, r.at)
					one := decide.Rule{Position: position, Enabled: true, Scope: "all", Events: []string{"due date"}, Schedule: r.schedule, Minutes: r.minutes, Day: r.day}
					if r.at != "" {
						at, _ := time.Parse("15:04", r.at)
						one.At = ptrTo(time.Duration(at.Hour())*time.Hour + time.Duration(at.Minute())*time.Minute)
					}
					goRules = append(goRules, one)
				}
				var now time.Time
				if err := tx.QueryRow(ctx, "SELECT now()").Scan(&now); err != nil {
					t.Fatal(err)
				}
				run("INSERT INTO inbox_entries(recipient,activity_id) VALUES($1,$2)", people[i], activity)
				var got time.Time
				if err := tx.QueryRow(ctx, "SELECT due_at FROM notification_deliveries WHERE person_id=$1 AND provider='email'", people[i]).Scan(&got); err != nil {
					t.Fatal(err)
				}
				z := decide.Zone(zone)
				chosen, ok := decide.Choose(channels["email"], goRules, "due date", decide.Item{Project: uuid.Nil, Priority: "none"}, nil, now, z)
				var hold *time.Time
				if quiet {
					q := decide.Quiet{Enabled: true, Days: []int{0, 1, 2, 3, 4, 5, 6}, UrgentThrough: true}
					if until, on := decide.QuietUntil(&q, "none", now, z); on {
						hold = &until
					}
				}
				want, scheduled := decide.Schedule(channels["email"], chosen, hold, nil, now, z)
				if !ok || !scheduled || !got.Equal(want.Due) {
					t.Errorf("%q case %d quiet %v at %v: SQL %v, Go %v (rule %d)", zone, n, quiet, now, got, want.Due, chosen.Position)
				}
				if err := tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
					t.Fatal(err)
				}
			}
		}
	}
}

func ptrTo[T any](v T) *T { return &v }
