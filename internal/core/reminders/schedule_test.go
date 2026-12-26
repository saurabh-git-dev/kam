package reminders

import (
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func date(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return t
}

func runs(t *testing.T, raw string, after string, zone *time.Location, n int) []string {
	t.Helper()
	s, err := ParseSchedule([]byte(raw))
	if err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	from, err := time.ParseInLocation("2006-01-02 15:04", after, zone)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, r := range s.Upcoming(from, zone, nil, n) {
		got = append(got, r.In(zone).Format("2006-01-02 15:04"))
	}
	return got
}

func expect(t *testing.T, raw, after string, want ...string) {
	t.Helper()
	if got := runs(t, raw, after, time.UTC, len(want)); !slices.Equal(got, want) {
		t.Errorf("%s after %s:\n got %v\nwant %v", raw, after, got, want)
	}
}

func TestMonthDays(t *testing.T) {
	// February: 31 is its last day, -29 is the 1st in a normal year, -31 the 1st in both.
	expect(t, `{"kind":"month","days":[31],"at":"09:00"}`, "2027-02-01 00:00", "2027-02-28 09:00", "2027-03-31 09:00", "2027-04-30 09:00")
	expect(t, `{"kind":"month","days":[-1],"at":"09:00"}`, "2028-02-01 00:00", "2028-02-29 09:00", "2028-03-31 09:00")
	expect(t, `{"kind":"month","days":[-29],"at":"09:00"}`, "2027-02-01 00:00", "2027-02-01 09:00", "2027-03-03 09:00")
	expect(t, `{"kind":"month","days":[-29],"at":"09:00"}`, "2028-02-01 00:00", "2028-02-01 09:00", "2028-03-03 09:00")
	expect(t, `{"kind":"month","days":[-31],"at":"09:00"}`, "2027-02-01 00:00", "2027-02-01 09:00", "2027-03-01 09:00", "2027-04-01 09:00")
	// 30 and -1 land on the same day in April: one run.
	expect(t, `{"kind":"month","days":[30,-1],"at":"18:00"}`, "2027-04-01 00:00", "2027-04-30 18:00", "2027-05-30 18:00", "2027-05-31 18:00")
	// -6 is five days before the end.
	expect(t, `{"kind":"month","days":[-6],"at":"09:00"}`, "2027-04-01 00:00", "2027-04-25 09:00", "2027-05-26 09:00")
	expect(t, `{"kind":"month","days":[1,15],"at":"09:00"}`, "2027-01-15 09:00", "2027-02-01 09:00", "2027-02-15 09:00")
}

func TestEvery(t *testing.T) {
	expect(t, `{"kind":"month","every":3,"days":[-6],"start":"2027-01-01","at":"09:00"}`, "2027-01-01 00:00",
		"2027-01-26 09:00", "2027-04-25 09:00", "2027-07-26 09:00", "2027-10-26 09:00", "2028-01-26 09:00")
	expect(t, `{"kind":"day","every":5,"start":"2026-12-20","at":"09:00"}`, "2026-12-28 10:00",
		"2026-12-30 09:00", "2027-01-04 09:00", "2027-01-09 09:00")
	// Weeks are counted from the Sunday of start's week: 27 Dec 2026 is a Sunday.
	expect(t, `{"kind":"week","every":2,"days":[1,5],"start":"2026-12-30","at":"09:00"}`, "2026-12-25 00:00",
		"2027-01-01 09:00", "2027-01-11 09:00", "2027-01-15 09:00", "2027-01-25 09:00")
	expect(t, `{"kind":"week","days":[1,2,3,4,5],"at":"09:00"}`, "2027-01-01 09:00", "2027-01-04 09:00")
	expect(t, `{"kind":"day","at":"09:00"}`, "2027-01-01 08:59", "2027-01-01 09:00", "2027-01-02 09:00")
}

func TestDaylightSaving(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("no time zone data")
	}
	// The clocks go forward on 28 March 2027 and back on 31 October: the run stays at 09:00 on the person's clock.
	for _, after := range []string{"2027-03-27 10:00", "2027-10-30 10:00"} {
		got := runs(t, `{"kind":"day","at":"09:00"}`, after, berlin, 2)
		if len(got) != 2 || got[0][11:] != "09:00" || got[1][11:] != "09:00" {
			t.Errorf("after %s: %v", after, got)
		}
	}
	// 02:30 never comes on 28 March: it is read at the offset before, as digests do.
	got := runs(t, `{"kind":"day","at":"02:30"}`, "2027-03-27 10:00", berlin, 1)
	if !slices.Equal(got, []string{"2027-03-28 03:30"}) {
		t.Error(got)
	}
}

func TestEnds(t *testing.T) {
	s, _ := ParseSchedule([]byte(`{"kind":"day","at":"09:00"}`))
	ends := date("2027-01-02 00:00")
	if next, ok := s.Next(date("2027-01-02 10:00"), time.UTC, &ends); ok {
		t.Error("ran after its end", next)
	}
	if next, ok := s.Next(date("2027-01-02 08:00"), time.UTC, &ends); !ok || !next.Equal(date("2027-01-02 09:00")) {
		t.Error("the end day runs", next)
	}
	once, _ := ParseSchedule([]byte(`{"kind":"once","at":"2027-01-10T09:00"}`))
	if _, ok := once.Next(date("2027-01-10 09:00"), time.UTC, nil); ok {
		t.Error("a once in the past runs")
	}
	if next, ok := once.Next(date("2027-01-01 09:00"), time.UTC, nil); !ok || !next.Equal(date("2027-01-10 09:00")) {
		t.Error(next)
	}
}

func TestRejected(t *testing.T) {
	for _, raw := range []string{
		`{"kind":"day","every":0,"at":"09:00"}`,
		`{"kind":"day","every":2,"at":"09:00"}`,
		`{"kind":"month","days":[0],"at":"09:00"}`,
		`{"kind":"month","days":[32],"at":"09:00"}`,
		`{"kind":"week","days":[7],"at":"09:00"}`,
		`{"kind":"week","days":[1],"at":"9am"}`,
		`{"kind":"day","at":"25:00"}`,
		`{"kind":"year","at":"09:00"}`,
		`{"kind":"once","at":"09:00"}`,
		`{"kind":"week","at":"09:00"}`,
		`not json`,
	} {
		if _, err := ParseSchedule([]byte(raw)); err == nil {
			t.Errorf("%s was taken", raw)
		}
	}
}

func TestWords(t *testing.T) {
	for raw, want := range map[string]string{
		`{"kind":"week","days":[1,2,3,4,5],"at":"09:00"}`:                          "Weekdays at 09:00",
		`{"kind":"day","at":"09:00"}`:                                              "Every day at 09:00",
		`{"kind":"day","every":5,"start":"2027-01-01","at":"09:00"}`:               "Every 5 days at 09:00",
		`{"kind":"week","days":[1,3,5],"at":"09:00"}`:                              "Every week on Mon, Wed, Fri at 09:00",
		`{"kind":"month","days":[10,-1],"at":"18:00"}`:                             "Every month on the 10th, the last day at 18:00",
		`{"kind":"month","every":3,"days":[-6],"start":"2027-01-01","at":"09:00"}`: "Every 3 months on 5 days before the end at 09:00",
		`{"kind":"once","at":"2027-01-10T09:00"}`:                                  "Once on 10 Jan 2027 at 09:00",
	} {
		s, err := ParseSchedule([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Words(); got != want {
			t.Errorf("%s: %q, want %q", raw, got, want)
		}
	}
}

// A run's buttons work until its reminder's next run, and a week at most.
func TestNoteUntil(t *testing.T) {
	now := time.Date(2027, 1, 11, 9, 0, 0, 0, time.UTC)
	tomorrow := now.Add(24 * time.Hour)
	for _, c := range []struct {
		next pgtype.Timestamptz
		want time.Time
	}{
		{pgtype.Timestamptz{Time: tomorrow, Valid: true}, tomorrow},
		{pgtype.Timestamptz{}, now.Add(noteLife)},
		{pgtype.Timestamptz{Time: now.Add(30 * 24 * time.Hour), Valid: true}, now.Add(noteLife)},
		{pgtype.Timestamptz{Time: now.Add(-time.Hour), Valid: true}, now.Add(noteLife)},
	} {
		if got := noteUntil(c.next, now); !got.Equal(c.want) {
			t.Errorf("next %v: %v, want %v", c.next.Time, got, c.want)
		}
	}
}
