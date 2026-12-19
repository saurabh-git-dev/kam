package integration

import (
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// testCalendar checks that a calendar link shows one person's dates with their present rights, and can be ended.
func testCalendar(t *testing.T, owner, person *browser, robin uuid.UUID, exec func(string, ...any)) {
	const link = "/api/calendar-link"
	// An admin reads every project. A member reads only those they are in.
	exec(`UPDATE members SET role='member' WHERE person_id=$1`, robin)
	defer exec(`UPDATE members SET role='admin' WHERE person_id=$1`, robin)
	stranger := &browser{t: t, handler: person.handler}
	for _, key := range []string{"CAL", "HID"} {
		owner.call(201, "POST", "/api/v1/projects", map[string]any{"key": key, "name": key + " work"})
		exec(`INSERT INTO cycles(project_id,name,starts_on,ends_on) SELECT id,key||' cycle',current_date,current_date+6 FROM projects WHERE key=$1`, key)
		exec(`INSERT INTO cycles(project_id,name,starts_on,ends_on) SELECT id,key||' long ago',current_date-60,current_date-50 FROM projects WHERE key=$1`, key)
	}
	add := func(project, title, group, due string, mine, archived bool) {
		exec(`WITH w AS (INSERT INTO work_items(project_id,number,title,state_id,created_by,due_date,archived_at)
 SELECT p.id,(SELECT count(*)+1 FROM work_items x WHERE x.project_id=p.id),$2,(SELECT id FROM project_states s WHERE s.project_id=p.id AND s.state_group=$3 LIMIT 1),$5,nullif($4,'')::date,CASE WHEN $7 THEN now() END FROM projects p WHERE p.key=$1 RETURNING id)
 INSERT INTO item_assignees(item_id,person_id) SELECT id,$5 FROM w WHERE $6`, project, title, group, due, robin, mine, archived)
	}
	exec(`INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'member' FROM projects WHERE key='CAL'`, robin)
	add("CAL", "Pay, then rest", "started", "2026-12-31", true, false)
	add("CAL", "No date", "started", "", true, false)
	add("CAL", "Not mine", "started", "2026-12-31", false, false)
	add("CAL", "Finished", "completed", "2026-12-31", true, false)
	add("CAL", "Put away", "started", "2026-12-31", true, true)
	add("HID", "Hidden", "started", "2026-12-31", true, false)

	if got := person.call(200, "GET", link, nil); !strings.Contains(got, `"link":null`) {
		t.Fatal(got)
	}
	stranger.call(401, "POST", link, map[string]any{})
	make := func() string {
		t.Helper()
		made, err := url.Parse(field(t, person.call(200, "POST", link, map[string]any{}), "url"))
		if err != nil || !strings.HasSuffix(made.Path, ".ics") || len(made.Path) < 50 {
			t.Fatal(made, err)
		}
		return made.Path
	}
	first := make()
	res := stranger.send("GET", first, nil)
	text := strings.ReplaceAll(res.Body.String(), "\r\n ", "")
	if res.Code != 200 || !strings.HasPrefix(res.Header().Get("Content-Type"), "text/calendar") || strings.Count(text, "BEGIN:VEVENT") != 2 ||
		!strings.Contains(text, `SUMMARY:CAL-1 Pay\, then rest`) || !strings.Contains(text, "DTSTART;VALUE=DATE:20261231") || !strings.Contains(text, "SUMMARY:CAL: CAL cycle") {
		t.Fatalf("%d %s", res.Code, text)
	}
	if got := person.call(200, "GET", link, nil); strings.Contains(got, first) || strings.Contains(got, `"usedAt":null`) {
		t.Fatal(got)
	}

	// The link shows what the person may see now.
	exec(`DELETE FROM project_members WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='CAL')`, robin)
	if got := stranger.call(200, "GET", first, nil); strings.Contains(got, "VEVENT") {
		t.Fatal(got)
	}
	exec(`UPDATE people SET active=false WHERE id=$1`, robin)
	stranger.call(404, "GET", first, nil)
	exec(`UPDATE people SET active=true WHERE id=$1`, robin)
	stranger.call(200, "GET", first, nil)

	// A new link ends the old one, and Root can switch them off for everyone.
	second := make()
	stranger.call(404, "GET", first, nil)
	stranger.call(200, "GET", second, nil)
	owner.call(204, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true, "calendarLinks": false})
	stranger.call(404, "GET", second, nil)
	person.call(400, "POST", link, map[string]any{})
	owner.call(204, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true, "calendarLinks": true})
	stranger.call(200, "GET", second, nil)
	person.call(204, "POST", link+"/remove", map[string]any{})
	stranger.call(404, "GET", second, nil)
	stranger.call(404, "GET", "/api/calendar/.ics", nil)
}
